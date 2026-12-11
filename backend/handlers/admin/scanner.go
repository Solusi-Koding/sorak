package admin

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"sorak/models"
	"sorak/services"
)

type GateScanForm struct {
	Code     string `json:"code"`
	GateName string `json:"gate_name"`
	EventID  int64  `json:"event_id"`
}

func ScanTicket(r *web.Request) *web.Response {
	form, err := r.Bind[GateScanForm]()
	if err != nil {
		return web.Invalid("code", "Kode tiket / QR wajib diisi.")
	}
	u := models.CurrentUser(r)
	scannerName := "Petugas Gate"
	if u != nil {
		scannerName = u.Name
	}
	res, status := services.From(r.Context()).ScanTicketAtGate(
		r.Context(),
		form.Code,
		form.GateName,
		form.EventID,
		scannerName,
	)
	return web.JSON(res).WithStatus(status)
}

func listEnrichedScanLogs(ctx context.Context, eventID int64, result, gate string, limit int) ([]models.GateScanLog, error) {
	q := db.Table("gate_scan_logs").OrderByDesc("id")
	if eventID > 0 {
		q = q.Where("event_id", "=", eventID)
	}
	if result != "" && result != "all" {
		q = q.Where("result", "=", result)
	}
	if gate != "" && gate != "all" {
		q = q.Where("gate_name", "=", gate)
	}
	if limit > 0 {
		q = q.Limit(limit)
	}
	logs, err := q.Get[models.GateScanLog](ctx)
	if err != nil {
		return nil, err
	}

	events, _ := db.Table("events").Get[models.Event](ctx)
	evMap := map[int64]string{}
	for _, e := range events {
		evMap[e.ID] = e.Title
	}
	tickets, _ := db.Table("tickets").Get[models.Ticket](ctx)
	tMap := map[int64]models.Ticket{}
	for _, t := range tickets {
		tMap[t.ID] = t
	}
	tiers, _ := db.Table("ticket_tiers").Get[models.TicketTier](ctx)
	tierMap := map[int64]string{}
	for _, tr := range tiers {
		tierMap[tr.ID] = tr.Name
	}

	for i := range logs {
		if logs[i].EventID != nil {
			logs[i].EventTitle = evMap[*logs[i].EventID]
		}
		if logs[i].TicketID != nil {
			if t, ok := tMap[*logs[i].TicketID]; ok {
				logs[i].TicketCode = t.TicketCode
				logs[i].HolderName = t.HolderName
				logs[i].TierName = tierMap[t.TierID]
			}
		}
	}
	return logs, nil
}

func ListScanLogs(r *web.Request) *web.Response {
	eventID, _ := strconv.ParseInt(r.URL.Query().Get("event_id"), 10, 64)
	result := strings.TrimSpace(r.URL.Query().Get("result"))
	gate := strings.TrimSpace(r.URL.Query().Get("gate"))
	logs, err := listEnrichedScanLogs(r.Context(), eventID, result, gate, 80)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"logs": logs})
}

func ListEventTickets(r *web.Request) *web.Response {
	ctx := r.Context()
	eventID, _ := strconv.ParseInt(r.URL.Query().Get("event_id"), 10, 64)
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("search")))

	q := db.Table("tickets").OrderByDesc("id")
	if eventID > 0 {
		q = q.Where("event_id", "=", eventID)
	}
	if status != "" && status != "all" {
		q = q.Where("status", "=", status)
	}
	rows, err := q.Get[models.Ticket](ctx)
	if err != nil {
		return web.Fail(err)
	}

	events, _ := db.Table("events").Get[models.Event](ctx)
	evMap := map[int64]string{}
	for _, e := range events {
		evMap[e.ID] = e.Title
	}
	tiers, _ := db.Table("ticket_tiers").Get[models.TicketTier](ctx)
	tierMap := map[int64]models.TicketTier{}
	for _, t := range tiers {
		tierMap[t.ID] = t
	}
	orders, _ := db.Table("orders").Get[models.Order](ctx)
	ordMap := map[int64]models.Order{}
	for _, o := range orders {
		ordMap[o.ID] = o
	}

	out := make([]models.Ticket, 0, len(rows))
	for i := range rows {
		t := rows[i]
		t.EventTitle = evMap[t.EventID]
		if tr, ok := tierMap[t.TierID]; ok {
			t.TierName = tr.Name
			t.TierCode = tr.Code
			t.BadgeColor = tr.BadgeColor
			t.TierPrice = tr.Price
		}
		if o, ok := ordMap[t.OrderID]; ok {
			t.OrderCode = o.OrderCode
			t.OrderStatus = o.Status
		}
		if search != "" {
			hay := strings.ToLower(t.TicketCode + " " + t.QRToken + " " + t.HolderName + " " + t.HolderEmail + " " + t.SeatCode + " " + t.OrderCode)
			if !strings.Contains(hay, search) {
				continue
			}
		}
		out = append(out, t)
	}

	return web.JSON(map[string]any{"tickets": out})
}

func EventManifestPDF(r *web.Request) *web.Response {
	ctx := r.Context()
	eventID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	ev, err := db.Table("events").Where("id", "=", eventID).First[models.Event](ctx)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	evList, _ := services.From(ctx).EnrichEvents(ctx, []models.Event{ev}, false)
	if len(evList) > 0 {
		ev = evList[0]
	}

	tickets, _ := db.Table("tickets").Where("event_id", "=", eventID).OrderBy("id").Get[models.Ticket](ctx)
	tiers, _ := db.Table("ticket_tiers").Where("event_id", "=", eventID).Get[models.TicketTier](ctx)
	tierMap := map[int64]models.TicketTier{}
	for _, t := range tiers {
		tierMap[t.ID] = t
	}
	orders, _ := db.Table("orders").Where("event_id", "=", eventID).Get[models.Order](ctx)
	ordMap := map[int64]models.Order{}
	for _, o := range orders {
		ordMap[o.ID] = o
	}
	for i := range tickets {
		if tr, ok := tierMap[tickets[i].TierID]; ok {
			tickets[i].TierName = tr.Name
			tickets[i].TierCode = tr.Code
		}
		if o, ok := ordMap[tickets[i].OrderID]; ok {
			tickets[i].OrderCode = o.OrderCode
			tickets[i].OrderStatus = o.Status
		}
	}

	company, _ := db.Table("company_settings").First[models.CompanySetting](ctx)
	pdfBytes, err := services.BuildEventManifestPDF(company, ev, tickets)
	if err != nil {
		return web.Fail(err)
	}
	filename := fmt.Sprintf("Manifest-%s.pdf", ev.Slug)
	return web.Stream(func(w io.Writer) error {
		_, writeErr := w.Write(pdfBytes)
		return writeErr
	}).
		WithHeader("Content-Type", "application/pdf").
		WithHeader("Content-Disposition", fmt.Sprintf("inline; filename=%q", filename))
}
