package tests

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"sorak/bootstrap"
	"sorak/models"
	"sorak/services"
)

func decodeQueueResponse(t *testing.T, body string) services.QueueStatus {
	t.Helper()
	var payload struct {
		Queue services.QueueStatus `json:"queue"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("failed to decode queue response: %v (body=%s)", err, body)
	}
	return payload.Queue
}

func TestWaitingRoomSaturationAndFIFOPromotion(t *testing.T) {
	t.Setenv("QUEUE_MAX_ACTIVE", "2")
	client := testClient(t)

	// Load general admission event ("gelora-senayan-music-fest-2026")
	detRes := client.GetJSON("/api/public/events/gelora-senayan-music-fest-2026")
	detRes.AssertOK()
	var detBody struct {
		Event models.Event `json:"event"`
	}
	if err := json.Unmarshal([]byte(detRes.Body), &detBody); err != nil {
		t.Fatal(err)
	}
	if len(detBody.Event.Tiers) == 0 {
		t.Fatal("expected tiers for gelora-senayan-music-fest-2026")
	}
	tierID := detBody.Event.Tiers[0].ID

	// Buyer 1 & Buyer 2 enter and fill active checkout slots (max_active = 2)
	q1 := decodeQueueResponse(t, client.PostJSON("/api/public/events/gelora-senayan-music-fest-2026/queue/join", map[string]any{}).AssertOK().Body)
	q2 := decodeQueueResponse(t, client.PostJSON("/api/public/events/gelora-senayan-music-fest-2026/queue/join", map[string]any{}).AssertOK().Body)
	if q1.Status != "admitted" || q2.Status != "admitted" {
		t.Fatalf("expected buyer 1 & 2 admitted, got %q and %q", q1.Status, q2.Status)
	}

	// Buyer 3 must enter waiting room at position #1
	q3 := decodeQueueResponse(t, client.PostJSON("/api/public/events/gelora-senayan-music-fest-2026/queue/join", map[string]any{}).AssertOK().Body)
	if q3.Status != "waiting" || q3.Position != 1 || q3.WaitingCount != 1 {
		t.Fatalf("expected buyer 3 waiting pos 1, got %+v", q3)
	}

	// Buyer 3 attempting direct checkout while waiting -> 429 Too Many Requests
	client.PostJSON("/api/public/orders", map[string]any{
		"event_id":       detBody.Event.ID,
		"queue_token":    q3.Token,
		"buyer_name":     "Waiting Shopper",
		"buyer_email":    "waiter@example.id",
		"buyer_phone":    "081211112222",
		"payment_method": "transfer_bank",
		"items":          []map[string]any{{"tier_id": tierID, "quantity": 1}},
	}).AssertStatus(http.StatusTooManyRequests)

	// Unauthenticated shopper without queue token while queue saturated -> 429 Too Many Requests
	client.PostJSON("/api/public/orders", map[string]any{
		"event_id":       detBody.Event.ID,
		"buyer_name":     "Bypass Attempt",
		"buyer_email":    "bypass@example.id",
		"buyer_phone":    "081233334444",
		"payment_method": "transfer_bank",
		"items":          []map[string]any{{"tier_id": tierID, "quantity": 1}},
	}).AssertStatus(http.StatusTooManyRequests)

	// Buyer 1 finishes checkout -> consumes slot & promotes Buyer 3 automatically
	client.PostJSON("/api/public/orders", map[string]any{
		"event_id":       detBody.Event.ID,
		"queue_token":    q1.Token,
		"buyer_name":     "First Shopper",
		"buyer_email":    "first@example.id",
		"buyer_phone":    "081255556666",
		"payment_method": "transfer_bank",
		"items":          []map[string]any{{"tier_id": tierID, "quantity": 1}},
	}).AssertStatus(http.StatusCreated)

	// Buyer 3 polls status -> now admitted
	q3Next := decodeQueueResponse(t, client.GetJSON("/api/public/events/gelora-senayan-music-fest-2026/queue/status?token="+q3.Token).AssertOK().Body)
	if q3Next.Status != "admitted" || q3Next.Position != 0 {
		t.Fatalf("expected buyer 3 promoted to admitted, got %+v", q3Next)
	}

	// Buyer 3 can now place order cleanly
	client.PostJSON("/api/public/orders", map[string]any{
		"event_id":       detBody.Event.ID,
		"queue_token":    q3.Token,
		"buyer_name":     "Promoted Shopper",
		"buyer_email":    "promoted@example.id",
		"buyer_phone":    "081277778888",
		"payment_method": "transfer_bank",
		"items":          []map[string]any{{"tier_id": tierID, "quantity": 1}},
	}).AssertStatus(http.StatusCreated)
}

func TestWaitingRoomDemoGuardsAndFastTrack(t *testing.T) {
	// Non-demo environment must reject simulated queue rush and fast-track bypass
	clientNonDemo := testClient(t)
	clientNonDemo.PostJSON("/api/public/events/gelora-senayan-music-fest-2026/queue/join", map[string]any{
		"simulate": true,
	}).AssertStatus(http.StatusForbidden)
	clientNonDemo.PostJSON("/api/public/events/gelora-senayan-music-fest-2026/queue/fast-track", map[string]any{}).
		AssertStatus(http.StatusForbidden)

	// Demo environment enables simulated waiting room, high_demand badge, and fast-track skip
	t.Setenv("DEMO_RESET", "true")
	clientDemo := laraveltest.New(t, bootstrap.Options(),
		laraveltest.Env(map[string]string{
			"APP_KEY":        "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			"DATABASE_URL":   "sqlite::memory:",
			"SESSION_DRIVER": "memory",
			"CACHE_STORE":    "memory",
			"DEMO_RESET":     "true",
		}),
		laraveltest.RefreshDatabase,
		laraveltest.SeedOnce("database"),
	)

	evList := clientDemo.GetJSON("/api/public/events").AssertOK()
	var evBody struct {
		Events []models.Event `json:"events"`
	}
	if err := json.Unmarshal([]byte(evList.Body), &evBody); err != nil {
		t.Fatal(err)
	}
	foundFeaturedHighDemand := false
	for _, ev := range evBody.Events {
		if ev.IsFeatured && ev.QueueInfo != nil && ev.QueueInfo.HighDemand {
			foundFeaturedHighDemand = true
			break
		}
	}
	if !foundFeaturedHighDemand {
		t.Fatal("expected featured events in demo mode to advertise queue_info.high_demand")
	}

	sim := decodeQueueResponse(t, clientDemo.PostJSON("/api/public/events/gelora-senayan-music-fest-2026/queue/join", map[string]any{
		"simulate": true,
		"waiters":  6,
	}).AssertOK().Body)
	if sim.Status != "waiting" || !sim.SimulatedRush || sim.Position != 7 {
		t.Fatalf("expected simulated demo waiting room at pos 7, got %+v", sim)
	}

	fast := decodeQueueResponse(t, clientDemo.PostJSON("/api/public/events/gelora-senayan-music-fest-2026/queue/fast-track", map[string]any{
		"token": sim.Token,
	}).AssertOK().Body)
	if fast.Status != "admitted" || fast.Token != sim.Token {
		t.Fatalf("expected fast-track admission for token %s, got %+v", sim.Token, fast)
	}
}

func TestWaitingRoomHeartbeatExpiryPromotesWaiter(t *testing.T) {
	wr := services.NewWaitingRoom(1, 5*time.Minute, 80*time.Millisecond)
	s1 := wr.Join(99, "", false, 0)
	s2 := wr.Join(99, "", false, 0)
	if s1.Status != "admitted" || s2.Status != "waiting" {
		t.Fatalf("unexpected initial states: s1=%+v s2=%+v", s1, s2)
	}

	// Keep s2 alive before s1 expires
	time.Sleep(50 * time.Millisecond)
	s2Mid := wr.Poll(99, s2.Token)
	if s2Mid.Status != "waiting" {
		t.Fatalf("expected s2 still waiting while s1 within heartbeat TTL, got %+v", s2Mid)
	}

	// Let s1 miss heartbeat TTL (>80ms from creation without poll)
	time.Sleep(50 * time.Millisecond)
	s2After := wr.Poll(99, s2.Token)
	if s2After.Status != "admitted" {
		t.Fatalf("expected abandoned s1 slot to promote s2 to admitted, got %+v", s2After)
	}
}
