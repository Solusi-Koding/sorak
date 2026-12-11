package admin

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"sorak/models"
)

func ListPromos(r *web.Request) *web.Response {
	rows, err := db.Table("promo_codes").OrderByDesc("id").Get[models.PromoCode](r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"promos": rows})
}

type PromoForm struct {
	Code          string `json:"code"`
	Description   string `json:"description"`
	DiscountType  string `json:"discount_type"`
	DiscountValue int64  `json:"discount_value"`
	MinSubtotal   int64  `json:"min_subtotal"`
	MaxDiscount   int64  `json:"max_discount"`
	Quota         int    `json:"quota"`
	EventID       *int64 `json:"event_id"`
	ValidUntil    string `json:"valid_until"`
	IsActive      bool   `json:"is_active"`
}

func (f *PromoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Min(3)),
		rule.Field(&f.DiscountType, rule.Required, rule.In("percent", "fixed")),
	)
}

func CreatePromo(r *web.Request) *web.Response {
	form, err := r.Validate[PromoForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	var validUntil *time.Time
	if strings.TrimSpace(form.ValidUntil) != "" {
		t := parseFlexTime(form.ValidUntil, now.AddDate(0, 1, 0))
		validUntil = &t
	}
	id, err := db.Table("promo_codes").InsertGetID(r.Context(), db.Values{
		"code":           strings.ToUpper(strings.TrimSpace(form.Code)),
		"description":    strings.TrimSpace(form.Description),
		"discount_type":  form.DiscountType,
		"discount_value": max(int64(0), form.DiscountValue),
		"min_subtotal":   max(int64(0), form.MinSubtotal),
		"max_discount":   max(int64(0), form.MaxDiscount),
		"quota":          max(0, form.Quota),
		"used_count":     0,
		"event_id":       form.EventID,
		"valid_until":    validUntil,
		"is_active":      form.IsActive,
		"created_at":     now,
		"updated_at":     now,
	})
	if err != nil {
		return web.Invalid("code", "Kode promo sudah terdaftar atau tidak valid.")
	}
	p, _ := db.Table("promo_codes").Where("id", "=", id).First[models.PromoCode](r.Context())
	return web.JSON(map[string]any{"promo": p}).WithStatus(http.StatusCreated)
}

func UpdatePromo(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	form, err := r.Validate[PromoForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	var validUntil *time.Time
	if strings.TrimSpace(form.ValidUntil) != "" {
		t := parseFlexTime(form.ValidUntil, now.AddDate(0, 1, 0))
		validUntil = &t
	}
	if _, err := db.Table("promo_codes").Where("id", "=", id).Update(r.Context(), db.Values{
		"code":           strings.ToUpper(strings.TrimSpace(form.Code)),
		"description":    strings.TrimSpace(form.Description),
		"discount_type":  form.DiscountType,
		"discount_value": max(int64(0), form.DiscountValue),
		"min_subtotal":   max(int64(0), form.MinSubtotal),
		"max_discount":   max(int64(0), form.MaxDiscount),
		"quota":          max(0, form.Quota),
		"event_id":       form.EventID,
		"valid_until":    validUntil,
		"is_active":      form.IsActive,
		"updated_at":     now,
	}); err != nil {
		return web.Fail(err)
	}
	p, _ := db.Table("promo_codes").Where("id", "=", id).First[models.PromoCode](r.Context())
	return web.JSON(map[string]any{"promo": p})
}

func DeletePromo(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	_, _ = db.Table("promo_codes").Where("id", "=", id).Delete(r.Context())
	return web.NoContent()
}
