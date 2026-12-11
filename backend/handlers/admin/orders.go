package admin

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"sorak/models"
	"sorak/services"
)

func ListOrders(r *web.Request) *web.Response {
	ctx := r.Context()
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	eventID, _ := strconv.ParseInt(r.URL.Query().Get("event_id"), 10, 64)
	search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("search")))

	q := db.Table("orders").OrderByDesc("id")
	if status != "" && status != "all" {
		q = q.Where("status", "=", status)
	}
	if eventID > 0 {
		q = q.Where("event_id", "=", eventID)
	}
	rows, err := q.Get[models.Order](ctx)
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(ctx)
	out := make([]*models.Order, 0, len(rows))
	for _, row := range rows {
		loaded, lErr := svc.LoadOrderDetail(ctx, row.ID)
		if lErr != nil {
			continue
		}
		if search != "" {
			hay := strings.ToLower(loaded.OrderCode + " " + loaded.BuyerName + " " + loaded.BuyerEmail + " " + loaded.BuyerPhone + " " + loaded.EventTitle)
			if !strings.Contains(hay, search) {
				continue
			}
		}
		out = append(out, loaded)
	}

	return web.JSON(map[string]any{"orders": out})
}

func GetOrder(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	ord, err := services.From(r.Context()).LoadOrderDetail(r.Context(), id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return web.JSON(map[string]any{"order": ord})
}

type AdminOrderCreateForm struct {
	EventID       int64                     `json:"event_id"`
	PromoCode     string                    `json:"promo_code"`
	BuyerName     string                    `json:"buyer_name"`
	BuyerEmail    string                    `json:"buyer_email"`
	BuyerPhone    string                    `json:"buyer_phone"`
	BuyerCity     string                    `json:"buyer_city"`
	PaymentMethod string                    `json:"payment_method"`
	Notes         string                    `json:"notes"`
	MarkPaid      bool                      `json:"mark_paid"`
	Items         []services.OrderItemInput `json:"items"`
}

func CreateOrder(r *web.Request) *web.Response {
	form, err := r.Bind[AdminOrderCreateForm]()
	if err != nil {
		return web.Invalid("event_id", "Format order tidak valid.")
	}
	u := models.CurrentUser(r)
	staffName := "Admin Box Office"
	if u != nil {
		staffName = u.Name
	}
	ord, err := services.From(r.Context()).CreateOrder(r.Context(), services.CreateOrderInput{
		EventID:       form.EventID,
		PromoCode:     form.PromoCode,
		BuyerName:     form.BuyerName,
		BuyerEmail:    form.BuyerEmail,
		BuyerPhone:    form.BuyerPhone,
		BuyerCity:     form.BuyerCity,
		PaymentMethod: form.PaymentMethod,
		Notes:         form.Notes,
		Items:         form.Items,
		AdminVerified: form.MarkPaid,
		VerifiedBy:    staffName,
	})
	if err != nil {
		return web.Invalid("order", err.Error())
	}
	return web.JSON(map[string]any{"order": ord}).WithStatus(http.StatusCreated)
}

type ConfirmOrderForm struct {
	Note string `json:"note"`
}

func ConfirmOrderPayment(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	form, bindErr := r.Bind[ConfirmOrderForm]()
	note := ""
	if bindErr == nil {
		note = form.Note
	}
	u := models.CurrentUser(r)
	adminName := "Admin SorakLive"
	if u != nil {
		adminName = u.Name
	}
	ord, err := services.From(r.Context()).ConfirmOrderPayment(r.Context(), id, adminName, note)
	if err != nil {
		return web.Invalid("order", err.Error())
	}
	return web.JSON(map[string]any{"order": ord})
}

type CancelOrderForm struct {
	Reason string `json:"reason"`
}

func CancelOrder(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	form, bindErr := r.Bind[CancelOrderForm]()
	reason := "Dibatalkan oleh admin"
	if bindErr == nil && strings.TrimSpace(form.Reason) != "" {
		reason = form.Reason
	}
	ord, err := services.From(r.Context()).CancelOrder(r.Context(), id, reason)
	if err != nil {
		return web.Invalid("order", err.Error())
	}
	return web.JSON(map[string]any{"order": ord})
}
