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

type VenueLayoutForm struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	LayoutType  string `json:"layout_type"`
	HasSeatMap  bool   `json:"has_seat_map"`
	SeatMapJSON string `json:"seat_map_json"`
	Description string `json:"description"`
}

func (f *VenueLayoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Min(2)),
		rule.Field(&f.Name, rule.Required, rule.Min(2)),
	)
}

// ListLayouts returns all master venue & ticket layout templates.
func ListLayouts(r *web.Request) *web.Response {
	rows, err := db.Table("venue_layouts").OrderBy("id").Get[models.VenueLayout](r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"layouts": rows})
}

// CreateLayout creates a reusable master venue/tribun/kotak layout template.
func CreateLayout(r *web.Request) *web.Response {
	form, err := r.Validate[VenueLayoutForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	layoutType := strings.TrimSpace(form.LayoutType)
	if layoutType == "" {
		layoutType = "stadium_tribune"
	}
	seatMap := strings.TrimSpace(form.SeatMapJSON)
	if seatMap == "" {
		seatMap = "{}"
	}
	id, err := db.Table("venue_layouts").InsertGetID(r.Context(), db.Values{
		"code":          strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":          strings.TrimSpace(form.Name),
		"layout_type":   layoutType,
		"has_seat_map":  form.HasSeatMap,
		"seat_map_json": seatMap,
		"description":   strings.TrimSpace(form.Description),
		"created_at":    now,
		"updated_at":    now,
	})
	if err != nil {
		return web.Invalid("code", "Kode master denah sudah digunakan atau data tidak valid.")
	}
	row, _ := db.Table("venue_layouts").Where("id", "=", id).First[models.VenueLayout](r.Context())
	return web.JSON(map[string]any{"layout": row}).WithStatus(http.StatusCreated)
}

// UpdateLayout updates an existing master venue layout template.
func UpdateLayout(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if _, err := db.Table("venue_layouts").Where("id", "=", id).First[models.VenueLayout](r.Context()); err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[VenueLayoutForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	layoutType := strings.TrimSpace(form.LayoutType)
	if layoutType == "" {
		layoutType = "stadium_tribune"
	}
	seatMap := strings.TrimSpace(form.SeatMapJSON)
	if seatMap == "" {
		seatMap = "{}"
	}
	if _, err := db.Table("venue_layouts").Where("id", "=", id).Update(r.Context(), db.Values{
		"code":          strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":          strings.TrimSpace(form.Name),
		"layout_type":   layoutType,
		"has_seat_map":  form.HasSeatMap,
		"seat_map_json": seatMap,
		"description":   strings.TrimSpace(form.Description),
		"updated_at":    now,
	}); err != nil {
		return web.Invalid("code", "Gagal memperbarui master denah: "+err.Error())
	}
	row, _ := db.Table("venue_layouts").Where("id", "=", id).First[models.VenueLayout](r.Context())
	return web.JSON(map[string]any{"layout": row})
}

// DeleteLayout removes a master venue layout template.
func DeleteLayout(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if _, err := db.Table("venue_layouts").Where("id", "=", id).Delete(r.Context()); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"ok": true})
}
