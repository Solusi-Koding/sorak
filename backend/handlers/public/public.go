package public

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"sorak/commands"
	"sorak/models"
	"sorak/services"
)

type DemoSample struct {
	Code   string `json:"code"`
	Status string `json:"status"`
}

func Profile(r *web.Request) *web.Response {
	ctx := r.Context()
	setting, _ := db.Table("company_settings").First[models.CompanySetting](ctx)
	demo := commands.IsDemoEnabled()
	var sampleCodes []DemoSample
	if demo {
		sampleCodes, _ = db.Select[DemoSample](ctx, `SELECT order_code AS code, status FROM orders ORDER BY id ASC LIMIT 3`)
	}
	return web.JSON(map[string]any{
		"profile":      setting,
		"demo":         demo,
		"sample_codes": sampleCodes,
	})
}

func Venues(r *web.Request) *web.Response {
	venues, err := db.Table("venues").OrderBy("id").Get[models.Venue](r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"venues": venues})
}

func Events(r *web.Request) *web.Response {
	ctx := r.Context()
	cat := strings.TrimSpace(r.URL.Query().Get("category"))
	search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("search")))

	q := db.Table("events").Where("status", "=", "published").OrderByDesc("is_featured").OrderBy("start_at")
	if cat != "" && cat != "semua" {
		q = q.Where("category", "=", cat)
	}
	rows, err := q.Get[models.Event](ctx)
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(ctx)
	enriched, err := svc.EnrichEvents(ctx, rows, false)
	if err != nil {
		return web.Fail(err)
	}

	if search != "" {
		filtered := make([]models.Event, 0, len(enriched))
		for _, ev := range enriched {
			hay := strings.ToLower(ev.Title + " " + ev.Tagline + " " + ev.VenueName + " " + ev.VenueCity + " " + ev.Category)
			if strings.Contains(hay, search) {
				filtered = append(filtered, ev)
			}
		}
		enriched = filtered
	}

	return web.JSON(map[string]any{
		"events": enriched,
	})
}

func EventDetail(r *web.Request) *web.Response {
	ctx := r.Context()
	slug := strings.TrimSpace(r.PathValue("slug"))
	if slug == "" {
		return web.Abort(http.StatusNotFound)
	}
	ev, err := db.Table("events").Where("slug", "=", slug).First[models.Event](ctx)
	if err != nil {
		return web.JSON(map[string]any{"message": "Event tidak ditemukan."}).WithStatus(http.StatusNotFound)
	}
	svc := services.From(ctx)
	list, err := svc.EnrichEvents(ctx, []models.Event{ev}, true)
	if err != nil || len(list) == 0 {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"event": list[0],
		"demo":  commands.IsDemoEnabled(),
	})
}

type PromoCheckForm struct {
	Code     string `json:"code"`
	EventID  int64  `json:"event_id"`
	Subtotal int64  `json:"subtotal"`
}

func CheckPromo(r *web.Request) *web.Response {
	form, err := r.Bind[PromoCheckForm]()
	if err != nil {
		return web.Invalid("code", "Permintaan kode promo tidak valid.")
	}
	res, err := services.EvaluatePromo(r.Context(), form.Code, form.EventID, form.Subtotal)
	if err != nil {
		return web.Invalid("code", err.Error())
	}
	return web.JSON(res)
}

type PublicOrderForm struct {
	EventID       int64                     `json:"event_id"`
	QueueToken    string                    `json:"queue_token"`
	PromoCode     string                    `json:"promo_code"`
	BuyerName     string                    `json:"buyer_name"`
	BuyerEmail    string                    `json:"buyer_email"`
	BuyerPhone    string                    `json:"buyer_phone"`
	BuyerCity     string                    `json:"buyer_city"`
	PaymentMethod string                    `json:"payment_method"`
	Notes         string                    `json:"notes"`
	Items         []services.OrderItemInput `json:"items"`
}

func CreateOrder(r *web.Request) *web.Response {
	form, err := r.Bind[PublicOrderForm]()
	if err != nil {
		return web.Invalid("event_id", "Data pemesanan tiket tidak valid.")
	}
	svc := services.From(r.Context())
	queueToken := strings.TrimSpace(form.QueueToken)
	if queueToken == "" {
		queueToken = strings.TrimSpace(r.Header.Get("X-Queue-Token"))
	}
	if svc.Queue != nil {
		if qErr := svc.Queue.VerifyCheckout(form.EventID, queueToken); qErr != nil {
			if errors.Is(qErr, services.ErrQueueWaiting) || errors.Is(qErr, services.ErrQueueExpired) {
				return web.JSON(map[string]any{
					"message":     qErr.Error(),
					"queue_error": true,
				}).WithStatus(http.StatusTooManyRequests)
			}
		}
	}
	ord, err := svc.CreateOrder(r.Context(), services.CreateOrderInput{
		EventID:       form.EventID,
		PromoCode:     form.PromoCode,
		BuyerName:     form.BuyerName,
		BuyerEmail:    form.BuyerEmail,
		BuyerPhone:    form.BuyerPhone,
		BuyerCity:     form.BuyerCity,
		PaymentMethod: form.PaymentMethod,
		Notes:         form.Notes,
		Items:         form.Items,
	})
	if err != nil {
		return web.Invalid("order", err.Error())
	}
	if svc.Queue != nil && queueToken != "" {
		svc.Queue.Consume(form.EventID, queueToken)
	}
	setting, _ := db.Table("company_settings").First[models.CompanySetting](r.Context())
	return web.JSON(map[string]any{
		"order":   ord,
		"payment": setting,
	}).WithStatus(http.StatusCreated)
}

func LookupOrders(r *web.Request) *web.Response {
	ctx := r.Context()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		return web.Invalid("q", "Masukkan kode booking, email, atau nomor HP.")
	}
	upper := strings.ToUpper(q)
	rows, err := db.Select[models.Order](ctx,
		`SELECT * FROM orders
		 WHERE UPPER(order_code) = ?
		    OR LOWER(buyer_email) = ?
		    OR buyer_phone LIKE ?
		    OR EXISTS (SELECT 1 FROM tickets t WHERE t.order_id = orders.id AND UPPER(t.ticket_code) = ?)
		 ORDER BY id DESC LIMIT 10`,
		upper, strings.ToLower(q), "%"+q+"%", upper,
	)
	if err != nil {
		return web.Fail(err)
	}
	svc := services.From(ctx)
	orders := make([]*models.Order, 0, len(rows))
	for _, row := range rows {
		if loaded, lErr := svc.LoadOrderDetail(ctx, row.ID); lErr == nil {
			orders = append(orders, loaded)
		}
	}
	if len(orders) == 0 {
		return web.JSON(map[string]any{"message": "Pesanan tiket tidak ditemukan."}).WithStatus(http.StatusNotFound)
	}
	return web.JSON(map[string]any{"orders": orders})
}

func GetOrder(r *web.Request) *web.Response {
	ctx := r.Context()
	code := strings.TrimSpace(r.PathValue("code"))
	svc := services.From(ctx)
	ord, err := svc.LoadOrderByCode(ctx, code)
	if err != nil {
		return web.JSON(map[string]any{"message": "Kode pesanan tidak ditemukan."}).WithStatus(http.StatusNotFound)
	}
	setting, _ := db.Table("company_settings").First[models.CompanySetting](ctx)
	return web.JSON(map[string]any{
		"order":   ord,
		"payment": setting,
	})
}

type PaymentUploadForm struct {
	File        *web.Upload `json:"file"`
	PaymentNote string      `json:"payment_note"`
}

func UploadPaymentProof(r *web.Request) *web.Response {
	r.SetLimits(web.Limits{Body: 10 << 20, Uploads: 10 << 20, Fields: 20, Files: 2})
	ctx := r.Context()
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))

	ord, err := db.Table("orders").Where("order_code", "=", code).First[models.Order](ctx)
	if err != nil {
		return web.JSON(map[string]any{"message": "Kode pesanan tidak ditemukan."}).WithStatus(http.StatusNotFound)
	}
	if ord.Status == "paid" {
		return web.Invalid("status", "Pesanan ini sudah lunas dan e-ticket telah aktif.")
	}
	if ord.Status == "cancelled" {
		return web.Invalid("status", "Pesanan ini sudah dibatalkan.")
	}

	form, bindErr := r.Bind[PaymentUploadForm]()
	proofURL := ord.PaymentProofURL
	note := ""
	if bindErr == nil {
		note = strings.TrimSpace(form.PaymentNote)
		if form.File != nil {
			f, openErr := form.File.Open()
			if openErr != nil {
				return web.Invalid("file", "Gagal membuka bukti transfer.")
			}
			defer f.Close()
			ext := strings.ToLower(filepath.Ext(form.File.Name))
			switch ext {
			case ".jpg", ".jpeg", ".png", ".webp":
			default:
				return web.Invalid("file", "Bukti transfer harus berformat JPG, PNG, atau WEBP.")
			}
			dir := filepath.Join("storage", "uploads", "payments")
			_ = os.MkdirAll(dir, 0o755)
			var rnd [4]byte
			_, _ = rand.Read(rnd[:])
			fname := fmt.Sprintf("pay-%d-%s%s", time.Now().Unix(), hex.EncodeToString(rnd[:]), ext)
			dst, createErr := os.Create(filepath.Join(dir, fname))
			if createErr != nil {
				return web.Fail(createErr)
			}
			_, copyErr := io.Copy(dst, io.LimitReader(f, 5<<20))
			_ = dst.Close()
			if copyErr != nil {
				return web.Fail(copyErr)
			}
			proofURL = "/api/public/media/payments/" + fname
		}
	}

	if proofURL == "" && note == "" {
		return web.Invalid("file", "Unggah bukti transfer atau isi catatan referensi pembayaran.")
	}
	now := time.Now()
	if _, err := db.Table("orders").Where("id", "=", ord.ID).Update(ctx, db.Values{
		"status":              "awaiting_verification",
		"payment_proof_url":   proofURL,
		"payment_note":        note,
		"payment_uploaded_at": now,
		"updated_at":          now,
	}); err != nil {
		return web.Fail(err)
	}

	loaded, _ := services.From(ctx).LoadOrderDetail(ctx, ord.ID)
	return web.JSON(map[string]any{
		"order":   loaded,
		"message": "Bukti pembayaran diterima. Tim verifikasi akan mengaktifkan E-Ticket QR Anda segera.",
	})
}

func Gallery(r *web.Request) *web.Response {
	ctx := r.Context()
	albums, err := db.Table("gallery_albums").Where("is_published", "=", true).OrderBy("sort_order").OrderByDesc("id").Get[models.GalleryAlbum](ctx)
	if err != nil {
		return web.Fail(err)
	}
	photos, _ := db.Table("gallery_photos").OrderBy("sort_order").OrderBy("id").Get[models.GalleryPhoto](ctx)
	photoMap := make(map[int64][]models.GalleryPhoto)
	for _, p := range photos {
		photoMap[p.AlbumID] = append(photoMap[p.AlbumID], p)
	}
	for i := range albums {
		albums[i].Photos = photoMap[albums[i].ID]
		albums[i].PhotoCount = len(albums[i].Photos)
		if albums[i].CoverURL == "" && len(albums[i].Photos) > 0 {
			albums[i].CoverURL = albums[i].Photos[0].ImageURL
		}
	}
	return web.JSON(map[string]any{"albums": albums})
}
