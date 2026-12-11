package services

import (
	"errors"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"sorak/models"
)

var (
	ErrQueueWaiting = errors.New("Anda masih berada di ruang tunggu antrian. Mohon tunggu giliran masuk checkout.")
	ErrQueueExpired = errors.New("Sesi antrian checkout Anda telah berakhir. Silakan masuk antrian kembali.")
)

// QueueStatus represents the live waiting room state returned to a shopper.
type QueueStatus struct {
	EventID          int64  `json:"event_id"`
	Token            string `json:"token"`
	Status           string `json:"status"` // "admitted" | "waiting" | "expired"
	TicketNumber     int    `json:"ticket_number"`
	Position         int    `json:"position"`
	InitialPosition  int    `json:"initial_position"`
	Ahead            int    `json:"ahead"`
	WaitingCount     int    `json:"waiting_count"`
	ActiveCount      int    `json:"active_count"`
	MaxActive        int    `json:"max_active"`
	ETASeconds       int    `json:"eta_seconds"`
	ExpiresInSeconds int    `json:"expires_in_seconds"`
	QueueEnforced    bool   `json:"queue_enforced"`
	SimulatedRush    bool   `json:"simulated_rush"`
}

type queueSlot struct {
	token     string
	ticketNum int
	admitted  time.Time
	expiresAt time.Time
	lastSeen  time.Time
	isBot     bool
}

type queueWaiter struct {
	token           string
	ticketNum       int
	initialPosition int
	joinedAt        time.Time
	lastSeen        time.Time
	isBot           bool
}

type eventQueue struct {
	nextTicket int
	active     map[string]queueSlot
	waiting    []queueWaiter
	lastDrain  time.Time
}

// WaitingRoom manages per-event virtual waiting rooms (Queue-it / tiket.com style)
// completely in memory so traffic spikes do not lock SQLite before checkout admission.
type WaitingRoom struct {
	mu           sync.Mutex
	maxActive    int
	admissionTTL time.Duration
	heartbeatTTL time.Duration
	drainEvery   time.Duration
	drainBatch   int
	events       map[int64]*eventQueue
	nowFn        func() time.Time
}

func NewWaitingRoom(maxActive int, admissionTTL, heartbeatTTL time.Duration) *WaitingRoom {
	if maxActive <= 0 {
		maxActive = 25
	}
	if admissionTTL <= 0 {
		admissionTTL = 10 * time.Minute
	}
	if heartbeatTTL <= 0 {
		heartbeatTTL = 45 * time.Second
	}
	return &WaitingRoom{
		maxActive:    maxActive,
		admissionTTL: admissionTTL,
		heartbeatTTL: heartbeatTTL,
		drainEvery:   1 * time.Second,
		drainBatch:   2,
		events:       make(map[int64]*eventQueue),
		nowFn:        time.Now,
	}
}

func defaultQueueMaxActive() int {
	if raw := strings.TrimSpace(os.Getenv("QUEUE_MAX_ACTIVE")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			return n
		}
	}
	return 25
}

func (w *WaitingRoom) getOrCreateLocked(eventID int64) *eventQueue {
	q, ok := w.events[eventID]
	if !ok {
		q = &eventQueue{
			active: make(map[string]queueSlot),
		}
		w.events[eventID] = q
	}
	return q
}

func (w *WaitingRoom) hasRealWaitingLocked(q *eventQueue) bool {
	for _, wt := range q.waiting {
		if !wt.isBot {
			return true
		}
	}
	return false
}

func (w *WaitingRoom) realActiveCountLocked(q *eventQueue) int {
	n := 0
	for _, s := range q.active {
		if !s.isBot {
			n++
		}
	}
	return n
}

func (w *WaitingRoom) hasBotsLocked(q *eventQueue) bool {
	for _, s := range q.active {
		if s.isBot {
			return true
		}
	}
	for _, wt := range q.waiting {
		if wt.isBot {
			return true
		}
	}
	return false
}

func (w *WaitingRoom) evictAllBotsLocked(q *eventQueue) {
	for tok, s := range q.active {
		if s.isBot {
			delete(q.active, tok)
		}
	}
	filtered := q.waiting[:0]
	for _, wt := range q.waiting {
		if !wt.isBot {
			filtered = append(filtered, wt)
		}
	}
	q.waiting = filtered
}

func (w *WaitingRoom) pruneAndPromoteLocked(q *eventQueue, now time.Time) {
	// 1. Expire finished or abandoned checkout slots
	for tok, s := range q.active {
		if !s.isBot && (!s.expiresAt.After(now) || now.Sub(s.lastSeen) > w.heartbeatTTL) {
			delete(q.active, tok)
		}
	}

	// 2. If real traffic saturates capacity, real users take full priority over demo bots
	if w.realActiveCountLocked(q) >= w.maxActive {
		w.evictAllBotsLocked(q)
	}

	// 3. Advance simulated demo bots smoothly on elapsed wall-clock ticks
	if w.hasBotsLocked(q) && !q.lastDrain.IsZero() && now.Sub(q.lastDrain) >= w.drainEvery {
		ticks := int(now.Sub(q.lastDrain) / w.drainEvery)
		toDrain := ticks * w.drainBatch
		q.lastDrain = q.lastDrain.Add(time.Duration(ticks) * w.drainEvery)

		// Drain from waiting bots first so real shoppers visibly move forward each second;
		// once waiting bots are gone, drain active bot slots so the real shopper is admitted.
		for toDrain > 0 {
			removed := false
			for i, wt := range q.waiting {
				if wt.isBot {
					q.waiting = append(q.waiting[:i], q.waiting[i+1:]...)
					removed = true
					toDrain--
					break
				}
			}
			if removed {
				continue
			}
			for tok, s := range q.active {
				if s.isBot {
					delete(q.active, tok)
					removed = true
					toDrain--
					break
				}
			}
			if !removed {
				break
			}
		}
	}

	// 4. Prune abandoned real waiters
	kept := q.waiting[:0]
	for _, wt := range q.waiting {
		if wt.isBot || now.Sub(wt.lastSeen) <= w.heartbeatTTL {
			kept = append(kept, wt)
		}
	}
	q.waiting = kept

	// 5. Promote FIFO from waiting into free active slots
	for len(q.active) < w.maxActive && len(q.waiting) > 0 {
		next := q.waiting[0]
		q.waiting = q.waiting[1:]
		q.active[next.token] = queueSlot{
			token:     next.token,
			ticketNum: next.ticketNum,
			admitted:  now,
			expiresAt: now.Add(w.admissionTTL),
			lastSeen:  now,
			isBot:     next.isBot,
		}
	}
}

func (w *WaitingRoom) seedDemoBotsLocked(q *eventQueue, now time.Time, waitersCount int) {
	w.evictAllBotsLocked(q)
	if waitersCount <= 0 {
		waitersCount = 12
	}
	// Fill remaining active slots with simulated shoppers so incoming real shopper enters waiting room
	for len(q.active) < w.maxActive {
		q.nextTicket++
		tok := "BOT-ACT-" + randomHexUpper(4)
		q.active[tok] = queueSlot{
			token:     tok,
			ticketNum: q.nextTicket,
			admitted:  now,
			expiresAt: now.Add(w.admissionTTL),
			lastSeen:  now,
			isBot:     true,
		}
	}
	for i := 0; i < waitersCount; i++ {
		q.nextTicket++
		tok := "BOT-WAIT-" + randomHexUpper(4)
		q.waiting = append(q.waiting, queueWaiter{
			token:           tok,
			ticketNum:       q.nextTicket,
			initialPosition: i + 1,
			joinedAt:        now,
			lastSeen:        now,
			isBot:           true,
		})
	}
	q.lastDrain = now
}

func (w *WaitingRoom) buildStatusLocked(eventID int64, q *eventQueue, token string, now time.Time) QueueStatus {
	hasBots := w.hasBotsLocked(q)
	enforced := len(q.waiting) > 0 || len(q.active) >= w.maxActive

	if slot, ok := q.active[token]; ok {
		rem := int(time.Until(slot.expiresAt).Seconds())
		if !slot.expiresAt.After(now) {
			rem = 0
		} else {
			rem = max(1, int(slot.expiresAt.Sub(now).Seconds()))
		}
		return QueueStatus{
			EventID:          eventID,
			Token:            token,
			Status:           "admitted",
			TicketNumber:     slot.ticketNum,
			Position:         0,
			Ahead:            0,
			WaitingCount:     len(q.waiting),
			ActiveCount:      len(q.active),
			MaxActive:        w.maxActive,
			ETASeconds:       0,
			ExpiresInSeconds: rem,
			QueueEnforced:    enforced,
			SimulatedRush:    hasBots,
		}
	}

	for idx, wt := range q.waiting {
		if wt.token == token {
			pos := idx + 1
			eta := max(2, ((pos + w.drainBatch - 1) / w.drainBatch))
			if !hasBots {
				eta = max(5, pos*4)
			}
			return QueueStatus{
				EventID:         eventID,
				Token:           token,
				Status:          "waiting",
				TicketNumber:    wt.ticketNum,
				Position:        pos,
				InitialPosition: max(pos, wt.initialPosition),
				Ahead:           idx,
				WaitingCount:    len(q.waiting),
				ActiveCount:     len(q.active),
				MaxActive:       w.maxActive,
				ETASeconds:      eta,
				QueueEnforced:   true,
				SimulatedRush:   hasBots,
			}
		}
	}

	return QueueStatus{
		EventID:       eventID,
		Token:         token,
		Status:        "expired",
		WaitingCount:  len(q.waiting),
		ActiveCount:   len(q.active),
		MaxActive:     w.maxActive,
		QueueEnforced: enforced,
		SimulatedRush: hasBots,
	}
}

// Join enters or resumes a shopper in an event's waiting room.
// When simulateDemoRush is true and no real waiting line is active, it seeds a realistic burst
// of virtual shoppers so the demo user feels the waiting room experience.
func (w *WaitingRoom) Join(eventID int64, existingToken string, simulateDemoRush bool, rushWaiters int) QueueStatus {
	w.mu.Lock()
	defer w.mu.Unlock()

	now := w.nowFn()
	q := w.getOrCreateLocked(eventID)
	w.pruneAndPromoteLocked(q, now)

	tok := strings.TrimSpace(existingToken)
	if tok != "" && !simulateDemoRush {
		if slot, ok := q.active[tok]; ok {
			slot.lastSeen = now
			q.active[tok] = slot
			return w.buildStatusLocked(eventID, q, tok, now)
		}
		for i := range q.waiting {
			if q.waiting[i].token == tok {
				q.waiting[i].lastSeen = now
				return w.buildStatusLocked(eventID, q, tok, now)
			}
		}
	}

	if simulateDemoRush && w.realActiveCountLocked(q) < w.maxActive && !w.hasRealWaitingLocked(q) {
		if tok != "" {
			delete(q.active, tok)
			q.waiting = slices.DeleteFunc(q.waiting, func(wt queueWaiter) bool { return wt.token == tok })
		}
		w.seedDemoBotsLocked(q, now, rushWaiters)
	}

	newToken := "SRKQ-" + randomHexUpper(8)
	q.nextTicket++
	ticketNum := q.nextTicket

	if len(q.active) < w.maxActive && len(q.waiting) == 0 {
		q.active[newToken] = queueSlot{
			token:     newToken,
			ticketNum: ticketNum,
			admitted:  now,
			expiresAt: now.Add(w.admissionTTL),
			lastSeen:  now,
		}
	} else {
		initPos := len(q.waiting) + 1
		q.waiting = append(q.waiting, queueWaiter{
			token:           newToken,
			ticketNum:       ticketNum,
			initialPosition: initPos,
			joinedAt:        now,
			lastSeen:        now,
		})
	}

	return w.buildStatusLocked(eventID, q, newToken, now)
}

// Poll refreshes heartbeat and returns updated waiting room position or admission.
func (w *WaitingRoom) Poll(eventID int64, token string) QueueStatus {
	w.mu.Lock()
	defer w.mu.Unlock()

	now := w.nowFn()
	q := w.getOrCreateLocked(eventID)
	w.pruneAndPromoteLocked(q, now)

	tok := strings.TrimSpace(token)
	if tok != "" {
		if slot, ok := q.active[tok]; ok {
			slot.lastSeen = now
			q.active[tok] = slot
		} else {
			for i := range q.waiting {
				if q.waiting[i].token == tok {
					q.waiting[i].lastSeen = now
					break
				}
			}
		}
	}

	return w.buildStatusLocked(eventID, q, tok, now)
}

// FastTrackDemo admits a waiting shopper immediately (intended strictly for Demo Mode skip button).
func (w *WaitingRoom) FastTrackDemo(eventID int64, token string) QueueStatus {
	w.mu.Lock()
	defer w.mu.Unlock()

	now := w.nowFn()
	q := w.getOrCreateLocked(eventID)
	w.evictAllBotsLocked(q)

	tok := strings.TrimSpace(token)
	ticketNum := 0
	for i, wt := range q.waiting {
		if wt.token == tok {
			ticketNum = wt.ticketNum
			q.waiting = append(q.waiting[:i], q.waiting[i+1:]...)
			break
		}
	}
	if tok == "" {
		tok = "SRKQ-" + randomHexUpper(8)
	}
	if ticketNum == 0 {
		q.nextTicket++
		ticketNum = q.nextTicket
	}
	q.active[tok] = queueSlot{
		token:     tok,
		ticketNum: ticketNum,
		admitted:  now,
		expiresAt: now.Add(w.admissionTTL),
		lastSeen:  now,
	}
	return w.buildStatusLocked(eventID, q, tok, now)
}

// Leave removes a shopper's token from waiting or active checkout and promotes the next waiter.
func (w *WaitingRoom) Leave(eventID int64, token string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	now := w.nowFn()
	q := w.getOrCreateLocked(eventID)
	tok := strings.TrimSpace(token)
	delete(q.active, tok)
	q.waiting = slices.DeleteFunc(q.waiting, func(wt queueWaiter) bool { return wt.token == tok })
	w.pruneAndPromoteLocked(q, now)
}

// VerifyCheckout enforces waiting-room admission when the event queue is saturated or active.
func (w *WaitingRoom) VerifyCheckout(eventID int64, token string) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	now := w.nowFn()
	q := w.getOrCreateLocked(eventID)
	w.pruneAndPromoteLocked(q, now)

	enforced := len(q.waiting) > 0 || len(q.active) >= w.maxActive
	tok := strings.TrimSpace(token)
	if !enforced {
		// Even when traffic is below maxActive, reject a token that is explicitly still waiting.
		for _, wt := range q.waiting {
			if wt.token == tok {
				return ErrQueueWaiting
			}
		}
		return nil
	}

	if tok == "" {
		return ErrQueueWaiting
	}
	slot, ok := q.active[tok]
	if !ok {
		for _, wt := range q.waiting {
			if wt.token == tok {
				return ErrQueueWaiting
			}
		}
		return ErrQueueExpired
	}
	if !slot.expiresAt.After(now) {
		delete(q.active, tok)
		w.pruneAndPromoteLocked(q, now)
		return ErrQueueExpired
	}
	return nil
}

// Consume releases an admitted slot after an order succeeds and advances the queue.
func (w *WaitingRoom) Consume(eventID int64, token string) {
	w.Leave(eventID, token)
}

// Info returns a lightweight snapshot of an event's queue pressure.
func (w *WaitingRoom) Info(eventID int64, isFeatured bool, demoEnabled bool) models.QueueInfo {
	w.mu.Lock()
	defer w.mu.Unlock()

	now := w.nowFn()
	q := w.getOrCreateLocked(eventID)
	w.pruneAndPromoteLocked(q, now)

	activeCount := len(q.active)
	waitingCount := len(q.waiting)
	isBusy := waitingCount > 0 || activeCount >= w.maxActive
	return models.QueueInfo{
		MaxActive:    w.maxActive,
		ActiveCount:  activeCount,
		WaitingCount: waitingCount,
		IsBusy:       isBusy,
		HighDemand:   isBusy || (demoEnabled && isFeatured),
	}
}
