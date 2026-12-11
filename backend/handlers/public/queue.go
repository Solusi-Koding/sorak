package public

import (
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"sorak/commands"
	"sorak/models"
	"sorak/services"
)

type QueueJoinForm struct {
	Token    string `json:"token"`
	Simulate bool   `json:"simulate"`
	Waiters  int    `json:"waiters"`
}

type QueueTokenForm struct {
	Token string `json:"token"`
}

func resolvePublicEvent(r *web.Request) (models.Event, *web.Response) {
	slug := strings.TrimSpace(r.PathValue("slug"))
	if slug == "" {
		return models.Event{}, web.Abort(http.StatusNotFound)
	}
	ev, err := db.Table("events").Where("slug", "=", slug).First[models.Event](r.Context())
	if err != nil {
		return models.Event{}, web.JSON(map[string]any{"message": "Event tidak ditemukan."}).WithStatus(http.StatusNotFound)
	}
	return ev, nil
}

func resolveQueueToken(r *web.Request, bodyToken string) string {
	if tok := strings.TrimSpace(bodyToken); tok != "" {
		return tok
	}
	if tok := strings.TrimSpace(r.URL.Query().Get("token")); tok != "" {
		return tok
	}
	return strings.TrimSpace(r.Header.Get("X-Queue-Token"))
}

// JoinEventQueue registers or resumes a shopper inside an event's virtual waiting room.
func JoinEventQueue(r *web.Request) *web.Response {
	ev, errResp := resolvePublicEvent(r)
	if errResp != nil {
		return errResp
	}

	var form QueueJoinForm
	if r.Body != nil {
		if parsed, err := r.Bind[QueueJoinForm](); err == nil {
			form = parsed
		}
	}

	demoEnabled := commands.IsDemoEnabled()
	if form.Simulate && !demoEnabled {
		return web.JSON(map[string]any{"message": "Simulasi antrian hanya tersedia pada mode demo."}).WithStatus(http.StatusForbidden)
	}

	waiters := form.Waiters
	if waiters < 0 {
		waiters = 0
	} else if waiters > 30 {
		waiters = 30
	}

	svc := services.From(r.Context())
	status := svc.Queue.Join(ev.ID, resolveQueueToken(r, form.Token), form.Simulate && demoEnabled, waiters)
	return web.JSON(map[string]any{
		"queue": status,
		"demo":  demoEnabled,
	})
}

// EventQueueStatus refreshes heartbeat and returns live waiting position or checkout admission.
func EventQueueStatus(r *web.Request) *web.Response {
	ev, errResp := resolvePublicEvent(r)
	if errResp != nil {
		return errResp
	}
	tok := resolveQueueToken(r, "")
	if tok == "" {
		return web.Invalid("token", "Token antrian diperlukan.")
	}
	svc := services.From(r.Context())
	status := svc.Queue.Poll(ev.ID, tok)
	return web.JSON(map[string]any{
		"queue": status,
		"demo":  commands.IsDemoEnabled(),
	})
}

// LeaveEventQueue releases an active or waiting slot immediately and promotes the next buyer.
func LeaveEventQueue(r *web.Request) *web.Response {
	ev, errResp := resolvePublicEvent(r)
	if errResp != nil {
		return errResp
	}
	var form QueueTokenForm
	if r.Body != nil {
		if parsed, err := r.Bind[QueueTokenForm](); err == nil {
			form = parsed
		}
	}
	tok := resolveQueueToken(r, form.Token)
	if tok != "" {
		svc := services.From(r.Context())
		svc.Queue.Leave(ev.ID, tok)
	}
	return web.JSON(map[string]any{"ok": true})
}

// FastTrackEventQueue lets demo visitors bypass the simulated waiting queue on demand.
func FastTrackEventQueue(r *web.Request) *web.Response {
	if !commands.IsDemoEnabled() {
		return web.JSON(map[string]any{"message": "Fast-track antrian hanya tersedia pada mode demo."}).WithStatus(http.StatusForbidden)
	}
	ev, errResp := resolvePublicEvent(r)
	if errResp != nil {
		return errResp
	}
	var form QueueTokenForm
	if r.Body != nil {
		if parsed, err := r.Bind[QueueTokenForm](); err == nil {
			form = parsed
		}
	}
	tok := resolveQueueToken(r, form.Token)
	svc := services.From(r.Context())
	status := svc.Queue.FastTrackDemo(ev.ID, tok)
	return web.JSON(map[string]any{
		"queue": status,
		"demo":  true,
	})
}
