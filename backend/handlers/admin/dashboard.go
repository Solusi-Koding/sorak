package admin

import (
	"go.laravel.com/db"
	"go.laravel.com/web"

	"sorak/models"
	"sorak/services"
)

func Dashboard(r *web.Request) *web.Response {
	ctx := r.Context()

	type aggInt struct {
		Total int `db:"total"`
	}
	type aggInt64 struct {
		Total int64 `db:"total"`
	}

	evCount, _ := db.SelectOne[aggInt](ctx, `SELECT COUNT(*) AS total FROM events WHERE status = 'published'`)
	soldCount, _ := db.SelectOne[aggInt](ctx, `SELECT COUNT(*) AS total FROM tickets WHERE status IN ('active','checked_in')`)
	checkedCount, _ := db.SelectOne[aggInt](ctx, `SELECT COUNT(*) AS total FROM tickets WHERE status = 'checked_in'`)
	awaitingCount, _ := db.SelectOne[aggInt](ctx, `SELECT COUNT(*) AS total FROM orders WHERE status = 'awaiting_verification'`)
	pendingCount, _ := db.SelectOne[aggInt](ctx, `SELECT COUNT(*) AS total FROM orders WHERE status = 'pending_payment'`)
	revTotal, _ := db.SelectOne[aggInt64](ctx, `SELECT COALESCE(SUM(total_amount),0) AS total FROM orders WHERE status = 'paid'`)
	expTotal, _ := db.SelectOne[aggInt64](ctx, `SELECT COALESCE(SUM(amount),0) AS total FROM expenses`)

	eventsRaw, _ := db.Table("events").OrderByDesc("is_featured").OrderBy("start_at").Get[models.Event](ctx)
	svc := services.From(ctx)
	events, _ := svc.EnrichEvents(ctx, eventsRaw, false)

	recentOrdersRaw, _ := db.Table("orders").OrderByDesc("id").Limit(8).Get[models.Order](ctx)
	recentOrders := make([]*models.Order, 0, len(recentOrdersRaw))
	for _, o := range recentOrdersRaw {
		if d, err := svc.LoadOrderDetail(ctx, o.ID); err == nil {
			recentOrders = append(recentOrders, d)
		}
	}

	recentScans, _ := listEnrichedScanLogs(ctx, 0, "", "", 12)

	return web.JSON(map[string]any{
		"stats": map[string]any{
			"published_events":      evCount.Total,
			"tickets_active":        soldCount.Total,
			"tickets_checked_in":    checkedCount.Total,
			"orders_awaiting_verif": awaitingCount.Total,
			"orders_pending_pay":    pendingCount.Total,
			"revenue_paid":          revTotal.Total,
			"expenses_total":        expTotal.Total,
			"net_balance":           revTotal.Total - expTotal.Total,
		},
		"events":        events,
		"recent_orders": recentOrders,
		"recent_scans":  recentScans,
	})
}
