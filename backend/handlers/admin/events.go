package admin

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"sorak/models"
	"sorak/services"
)

func ListVenues(r *web.Request) *web.Response {
	venues, err := db.Table("venues").OrderBy("id").Get[models.Venue](r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"venues": venues})
}

type VenueForm struct {
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	City           string  `json:"city"`
	Address        string  `json:"address"`
	VenueType      string  `json:"venue_type"`
	Capacity       int     `json:"capacity"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	FacilitiesJSON string  `json:"facilities_json"`
}

func (f *VenueForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Min(2)),
		rule.Field(&f.Name, rule.Required, rule.Min(2)),
		rule.Field(&f.City, rule.Required),
	)
}

func CreateVenue(r *web.Request) *web.Response {
	form, err := r.Validate[VenueForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	fac := strings.TrimSpace(form.FacilitiesJSON)
	if fac == "" {
		fac = "[]"
	}
	lat, lng := form.Latitude, form.Longitude
	if lat == 0 && lng == 0 {
		lat, lng = -6.2088, 106.8456
	}
	id, err := db.Table("venues").InsertGetID(r.Context(), db.Values{
		"code":            strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":            strings.TrimSpace(form.Name),
		"city":            strings.TrimSpace(form.City),
		"address":         strings.TrimSpace(form.Address),
		"venue_type":      strings.TrimSpace(form.VenueType),
		"capacity":        max(1, form.Capacity),
		"latitude":        lat,
		"longitude":       lng,
		"facilities_json": fac,
		"created_at":      now,
		"updated_at":      now,
	})
	if err != nil {
		return web.Invalid("code", "Kode venue sudah digunakan atau data tidak valid.")
	}
	v, _ := db.Table("venues").Where("id", "=", id).First[models.Venue](r.Context())
	return web.JSON(map[string]any{"venue": v}).WithStatus(http.StatusCreated)
}

func UpdateVenue(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	form, err := r.Validate[VenueForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	fac := strings.TrimSpace(form.FacilitiesJSON)
	if fac == "" {
		fac = "[]"
	}
	if _, err := db.Table("venues").Where("id", "=", id).Update(r.Context(), db.Values{
		"code":            strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":            strings.TrimSpace(form.Name),
		"city":            strings.TrimSpace(form.City),
		"address":         strings.TrimSpace(form.Address),
		"venue_type":      strings.TrimSpace(form.VenueType),
		"capacity":        max(1, form.Capacity),
		"latitude":        form.Latitude,
		"longitude":       form.Longitude,
		"facilities_json": fac,
		"updated_at":      now,
	}); err != nil {
		return web.Fail(err)
	}
	v, _ := db.Table("venues").Where("id", "=", id).First[models.Venue](r.Context())
	return web.JSON(map[string]any{"venue": v})
}

func ListEvents(r *web.Request) *web.Response {
	ctx := r.Context()
	rows, err := db.Table("events").OrderByDesc("id").Get[models.Event](ctx)
	if err != nil {
		return web.Fail(err)
	}
	enriched, err := services.From(ctx).EnrichEvents(ctx, rows, true)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"events": enriched})
}

type EventForm struct {
	Title         string `json:"title"`
	Slug          string `json:"slug"`
	Category      string `json:"category"`
	Status        string `json:"status"`
	VenueID       int64  `json:"venue_id"`
	OrganizerName string `json:"organizer_name"`
	Tagline       string `json:"tagline"`
	Description   string `json:"description"`
	CoverImageURL string `json:"cover_image_url"`
	StartAt       string `json:"start_at"`
	EndAt         string `json:"end_at"`
	GatesJSON     string `json:"gates_json"`
	LineupJSON    string `json:"lineup_json"`
	HasSeatMap    bool   `json:"has_seat_map"`
	SeatMapJSON   string `json:"seat_map_json"`
	IsFeatured    bool   `json:"is_featured"`
}

func (f *EventForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(3)),
		rule.Field(&f.VenueID, rule.Required),
	)
}

func parseFlexTime(raw string, fallback time.Time) time.Time {
	s := strings.TrimSpace(raw)
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t
		}
	}
	return fallback
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func CreateEvent(r *web.Request) *web.Response {
	form, err := r.Validate[EventForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	slug := strings.TrimSpace(form.Slug)
	if slug == "" {
		slug = slugify(form.Title) + "-" + fmt.Sprintf("%d", now.Unix()%10000)
	}
	cat := strings.ToLower(strings.TrimSpace(form.Category))
	if cat == "" {
		cat = "musik"
	}
	st := strings.ToLower(strings.TrimSpace(form.Status))
	if st == "" {
		st = "published"
	}
	gates := strings.TrimSpace(form.GatesJSON)
	if gates == "" {
		gates = `["Gate Utama A","Gate VIP Barat"]`
	}
	lineup := strings.TrimSpace(form.LineupJSON)
	if lineup == "" {
		lineup = `[]`
	}
	seatMap := strings.TrimSpace(form.SeatMapJSON)
	if seatMap == "" {
		seatMap = `{}`
	}
	cover := strings.TrimSpace(form.CoverImageURL)
	if cover == "" {
		cover = "/api/public/media/gallery/seed-festival-stage.jpg"
	}

	startAt := parseFlexTime(form.StartAt, now.AddDate(0, 0, 14))
	endAt := parseFlexTime(form.EndAt, startAt.Add(5*time.Hour))

	id, err := db.Table("events").InsertGetID(r.Context(), db.Values{
		"title":           strings.TrimSpace(form.Title),
		"slug":            slug,
		"category":        cat,
		"status":          st,
		"venue_id":        form.VenueID,
		"organizer_name":  strings.TrimSpace(form.OrganizerName),
		"tagline":         strings.TrimSpace(form.Tagline),
		"description":     strings.TrimSpace(form.Description),
		"cover_image_url": cover,
		"start_at":        startAt,
		"end_at":          endAt,
		"gates_json":      gates,
		"lineup_json":     lineup,
		"has_seat_map":    form.HasSeatMap,
		"seat_map_json":   seatMap,
		"is_featured":     form.IsFeatured,
		"created_at":      now,
		"updated_at":      now,
	})
	if err != nil {
		return web.Invalid("slug", "Slug event sudah dipakai atau data tidak valid: "+err.Error())
	}

	ev, _ := db.Table("events").Where("id", "=", id).First[models.Event](r.Context())
	list, _ := services.From(r.Context()).EnrichEvents(r.Context(), []models.Event{ev}, true)
	if len(list) > 0 {
		return web.JSON(map[string]any{"event": list[0]}).WithStatus(http.StatusCreated)
	}
	return web.JSON(map[string]any{"event": ev}).WithStatus(http.StatusCreated)
}

func UpdateEvent(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	cur, err := db.Table("events").Where("id", "=", id).First[models.Event](r.Context())
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[EventForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	slug := strings.TrimSpace(form.Slug)
	if slug == "" {
		slug = cur.Slug
	}
	gates := strings.TrimSpace(form.GatesJSON)
	if gates == "" {
		gates = cur.GatesJSON
	}
	lineup := strings.TrimSpace(form.LineupJSON)
	if lineup == "" {
		lineup = cur.LineupJSON
	}
	seatMap := strings.TrimSpace(form.SeatMapJSON)
	if seatMap == "" {
		seatMap = cur.SeatMapJSON
	}
	cover := strings.TrimSpace(form.CoverImageURL)
	if cover == "" {
		cover = cur.CoverImageURL
	}

	if _, err := db.Table("events").Where("id", "=", id).Update(r.Context(), db.Values{
		"title":           strings.TrimSpace(form.Title),
		"slug":            slug,
		"category":        strings.ToLower(strings.TrimSpace(form.Category)),
		"status":          strings.ToLower(strings.TrimSpace(form.Status)),
		"venue_id":        form.VenueID,
		"organizer_name":  strings.TrimSpace(form.OrganizerName),
		"tagline":         strings.TrimSpace(form.Tagline),
		"description":     strings.TrimSpace(form.Description),
		"cover_image_url": cover,
		"start_at":        parseFlexTime(form.StartAt, cur.StartAt),
		"end_at":          parseFlexTime(form.EndAt, cur.EndAt),
		"gates_json":      gates,
		"lineup_json":     lineup,
		"has_seat_map":    form.HasSeatMap,
		"seat_map_json":   seatMap,
		"is_featured":     form.IsFeatured,
		"updated_at":      now,
	}); err != nil {
		return web.Fail(err)
	}
	ev, _ := db.Table("events").Where("id", "=", id).First[models.Event](r.Context())
	list, _ := services.From(r.Context()).EnrichEvents(r.Context(), []models.Event{ev}, true)
	if len(list) > 0 {
		return web.JSON(map[string]any{"event": list[0]})
	}
	return web.JSON(map[string]any{"event": ev})
}

type TierForm struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	BadgeColor  string `json:"badge_color"`
	Price       int64  `json:"price"`
	Quota       int    `json:"quota"`
	Perks       string `json:"perks"`
	SeatPrefix  string `json:"seat_prefix"`
	MaxPerOrder int    `json:"max_per_order"`
	SortOrder   int    `json:"sort_order"`
}

func (f *TierForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2)),
		rule.Field(&f.Code, rule.Required),
	)
}

func CreateEventTier(r *web.Request) *web.Response {
	eventID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if _, err := db.Table("events").Where("id", "=", eventID).First[models.Event](r.Context()); err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[TierForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	color := strings.TrimSpace(form.BadgeColor)
	if color == "" {
		color = "#FF4D2D"
	}
	maxOrd := form.MaxPerOrder
	if maxOrd <= 0 {
		maxOrd = 6
	}
	id, err := db.Table("ticket_tiers").InsertGetID(r.Context(), db.Values{
		"event_id":      eventID,
		"name":          strings.TrimSpace(form.Name),
		"code":          strings.ToUpper(strings.TrimSpace(form.Code)),
		"badge_color":   color,
		"price":         max(int64(0), form.Price),
		"quota":         max(1, form.Quota),
		"sold_count":    0,
		"perks":         strings.TrimSpace(form.Perks),
		"seat_prefix":   strings.ToUpper(strings.TrimSpace(form.SeatPrefix)),
		"max_per_order": maxOrd,
		"sort_order":    form.SortOrder,
		"created_at":    now,
		"updated_at":    now,
	})
	if err != nil {
		return web.Fail(err)
	}
	t, _ := db.Table("ticket_tiers").Where("id", "=", id).First[models.TicketTier](r.Context())
	t.Remaining = max(0, t.Quota-t.SoldCount)
	return web.JSON(map[string]any{"tier": t}).WithStatus(http.StatusCreated)
}

func UpdateTier(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	cur, err := db.Table("ticket_tiers").Where("id", "=", id).First[models.TicketTier](r.Context())
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[TierForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	color := strings.TrimSpace(form.BadgeColor)
	if color == "" {
		color = cur.BadgeColor
	}
	maxOrd := form.MaxPerOrder
	if maxOrd <= 0 {
		maxOrd = cur.MaxPerOrder
	}
	quota := max(cur.SoldCount, form.Quota)
	if _, err := db.Table("ticket_tiers").Where("id", "=", id).Update(r.Context(), db.Values{
		"name":          strings.TrimSpace(form.Name),
		"code":          strings.ToUpper(strings.TrimSpace(form.Code)),
		"badge_color":   color,
		"price":         max(int64(0), form.Price),
		"quota":         quota,
		"perks":         strings.TrimSpace(form.Perks),
		"seat_prefix":   strings.ToUpper(strings.TrimSpace(form.SeatPrefix)),
		"max_per_order": maxOrd,
		"sort_order":    form.SortOrder,
		"updated_at":    now,
	}); err != nil {
		return web.Fail(err)
	}
	t, _ := db.Table("ticket_tiers").Where("id", "=", id).First[models.TicketTier](r.Context())
	t.Remaining = max(0, t.Quota-t.SoldCount)
	return web.JSON(map[string]any{"tier": t})
}

type CoverUploadForm struct {
	File *web.Upload `json:"file"`
}

func UploadEventImage(r *web.Request) *web.Response {
	r.SetLimits(web.Limits{Body: 10 << 20, Uploads: 10 << 20, Fields: 20, Files: 2})
	form, err := r.Bind[CoverUploadForm]()
	if err != nil || form.File == nil {
		return web.Invalid("file", "Gambar banner gagal dibaca.")
	}
	f, err := form.File.Open()
	if err != nil {
		return web.Invalid("file", "Gagal membuka gambar.")
	}
	defer f.Close()

	ext := strings.ToLower(filepath.Ext(form.File.Name))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
	default:
		return web.Invalid("file", "Format gambar harus JPG, PNG, atau WEBP.")
	}

	dir := filepath.Join("storage", "uploads", "gallery")
	_ = os.MkdirAll(dir, 0o755)
	var rnd [4]byte
	_, _ = rand.Read(rnd[:])
	fname := fmt.Sprintf("event-%d-%s%s", time.Now().Unix(), hex.EncodeToString(rnd[:]), ext)
	dst, err := os.Create(filepath.Join(dir, fname))
	if err != nil {
		return web.Fail(err)
	}
	defer dst.Close()
	if _, err := io.Copy(dst, io.LimitReader(f, 5<<20)); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"url": "/api/public/media/gallery/" + fname}).WithStatus(http.StatusCreated)
}
