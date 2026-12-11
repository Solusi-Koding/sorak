package tests

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"sorak/bootstrap"
	"sorak/models"
)

func testClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, bootstrap.Options(),
		laraveltest.Env(map[string]string{
			"APP_KEY":        "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			"DATABASE_URL":   "sqlite::memory:",
			"SESSION_DRIVER": "memory",
			"CACHE_STORE":    "memory",
		}),
		laraveltest.RefreshDatabase,
		laraveltest.SeedOnce("database"),
	)
}

func makeTestLogoPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{R: 255, G: 77, B: 45, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestSorakTicketingSeatReservationPaymentAndAntiDoubleScan(t *testing.T) {
	client := testClient(t)

	// Embedded SPA routes
	client.Get("/").AssertOK()
	client.Get("/cek-tiket").AssertOK()
	client.Get("/galeri").AssertOK()
	client.GetJSON("/api/does-not-exist").AssertStatus(http.StatusNotFound)

	// List public events
	evRes := client.GetJSON("/api/public/events")
	evRes.AssertOK()
	var evBody struct {
		Events []models.Event `json:"events"`
	}
	if err := json.Unmarshal([]byte(evRes.Body), &evBody); err != nil {
		t.Fatal(err)
	}
	if len(evBody.Events) < 3 {
		t.Fatalf("expected seeded events, got %d", len(evBody.Events))
	}

	// Fetch seated event detail ("harmoni-malam-nusantara")
	detRes := client.GetJSON("/api/public/events/harmoni-malam-nusantara")
	detRes.AssertOK()
	var detBody struct {
		Event models.Event `json:"event"`
	}
	if err := json.Unmarshal([]byte(detRes.Body), &detBody); err != nil {
		t.Fatal(err)
	}
	if !detBody.Event.HasSeatMap || len(detBody.Event.Tiers) == 0 {
		t.Fatal("expected seated event with tiers")
	}

	// Find VVIP tier
	var vvipTier models.TicketTier
	for _, tr := range detBody.Event.Tiers {
		if tr.Code == "VVIP" {
			vvipTier = tr
			break
		}
	}
	if vvipTier.ID == 0 {
		t.Fatal("missing VVIP tier")
	}

	// Attempting to book an already occupied seat V-A1 must fail
	client.PostJSON("/api/public/orders", map[string]any{
		"event_id":    detBody.Event.ID,
		"buyer_name":  "Tester Conflict",
		"buyer_email": "conflict@example.id",
		"buyer_phone": "081200011122",
		"items": []map[string]any{
			{"tier_id": vvipTier.ID, "quantity": 1, "seats": []string{"V-A1"}},
		},
	}).AssertStatus(http.StatusUnprocessableEntity)

	// Valid promo check SORAK20
	client.PostJSON("/api/public/promo/check", map[string]any{
		"code":     "SORAK20",
		"event_id": detBody.Event.ID,
		"subtotal": vvipTier.Price,
	}).AssertOK()

	// Create valid order for available seat V-B4 -> starts as pending_payment
	ordRes := client.PostJSON("/api/public/orders", map[string]any{
		"event_id":       detBody.Event.ID,
		"promo_code":     "SORAK20",
		"buyer_name":     "Andi Wijaya",
		"buyer_email":    "andi@example.id",
		"buyer_phone":    "081299988877",
		"buyer_city":     "Jakarta",
		"payment_method": "transfer_bank",
		"items": []map[string]any{
			{"tier_id": vvipTier.ID, "quantity": 1, "seats": []string{"V-B4"}},
		},
	})
	ordRes.AssertStatus(http.StatusCreated)
	var ordBody struct {
		Order models.Order `json:"order"`
	}
	if err := json.Unmarshal([]byte(ordRes.Body), &ordBody); err != nil {
		t.Fatal(err)
	}
	ord := ordBody.Order
	if ord.Status != "pending_payment" {
		t.Fatalf("expected pending_payment, got %s", ord.Status)
	}
	if ord.DiscountAmount <= 0 {
		t.Fatal("expected promo discount to be applied")
	}
	if len(ord.Tickets) != 1 || ord.Tickets[0].SeatCode != "V-B4" {
		t.Fatalf("expected 1 ticket with seat V-B4, got %+v", ord.Tickets)
	}
	qrToken := ord.Tickets[0].QRToken

	// E-Ticket PDF MUST be blocked while unpaid
	client.Get("/api/public/orders/" + ord.OrderCode + "/eticket.pdf").AssertStatus(http.StatusForbidden)

	// Invoice PDF works immediately
	invPDF := client.Get("/api/public/orders/" + ord.OrderCode + "/invoice.pdf")
	invPDF.AssertOK()
	if !strings.HasPrefix(invPDF.Body, "%PDF-") {
		t.Fatal("expected valid invoice PDF bytes")
	}

	// Upload payment proof
	pngBytes := makeTestLogoPNG(t)
	proofRes := client.Upload("/api/public/orders/"+ord.OrderCode+"/payment",
		url.Values{"payment_note": {"Mandiri Ref 12345"}},
		webtest.File{Field: "file", Name: "struk.png", Content: pngBytes},
	)
	proofRes.AssertOK()

	// Admin login (Gate officer cannot delete logo, owner can confirm payment & check-in)
	client.PostJSON("/api/auth/login", map[string]any{
		"email":    "owner@sorak.id",
		"password": "sorak2026",
	}).AssertOK()

	// Scanning unpaid ticket at gate MUST be rejected with 402
	client.PostJSON("/api/admin/scanner/scan", map[string]any{
		"code":      qrToken,
		"gate_name": "Gate VVIP Barat",
		"event_id":  detBody.Event.ID,
	}).AssertStatus(http.StatusPaymentRequired)

	// Admin confirms payment -> ticket becomes active
	confRes := client.PostJSON("/api/admin/orders/"+stringInt(ord.ID)+"/confirm-payment", map[string]any{
		"note": "Transfer verified",
	})
	confRes.AssertOK()

	// E-Ticket PDF now succeeds
	tixPDF := client.Get("/api/public/orders/" + ord.OrderCode + "/eticket.pdf")
	tixPDF.AssertOK()
	if !strings.HasPrefix(tixPDF.Body, "%PDF-") {
		t.Fatal("expected valid E-Ticket PDF bytes")
	}

	// First Gate Scan succeeds (200 valid)
	scan1 := client.PostJSON("/api/admin/scanner/scan", map[string]any{
		"code":      qrToken,
		"gate_name": "Gate VVIP Barat",
		"event_id":  detBody.Event.ID,
	})
	scan1.AssertOK()
	if !strings.Contains(scan1.Body, `"result":"valid"`) {
		t.Fatalf("expected valid scan, got %s", scan1.Body)
	}

	// Second Gate Scan at Gate Utama A MUST be strictly rejected as double-scan (409)
	scan2 := client.PostJSON("/api/admin/scanner/scan", map[string]any{
		"code":      qrToken,
		"gate_name": "Gate Utama A",
		"event_id":  detBody.Event.ID,
	})
	scan2.AssertStatus(http.StatusConflict)
	if !strings.Contains(scan2.Body, `"result":"already_checked_in"`) {
		t.Fatalf("expected already_checked_in, got %s", scan2.Body)
	}

	// Manifest PDF & Finance Report PDF render cleanly
	manPDF := client.Get("/api/admin/events/" + stringInt(detBody.Event.ID) + "/manifest.pdf")
	manPDF.AssertOK()
	if !strings.HasPrefix(manPDF.Body, "%PDF-") {
		t.Fatal("expected valid manifest PDF")
	}
	finPDF := client.Get("/api/admin/reports/finance/pdf")
	finPDF.AssertOK()
	if !strings.HasPrefix(finPDF.Body, "%PDF-") {
		t.Fatal("expected valid finance report PDF")
	}
}

func TestSorakFreePassAndBrandLogoUploadToggle(t *testing.T) {
	client := testClient(t)

	// Fetch Tech Summit which has Komunitas Expo Free Pass (price = 0)
	detRes := client.GetJSON("/api/public/events/nusantara-tech-product-summit")
	detRes.AssertOK()
	var detBody struct {
		Event models.Event `json:"event"`
	}
	if err := json.Unmarshal([]byte(detRes.Body), &detBody); err != nil {
		t.Fatal(err)
	}

	var freeTier models.TicketTier
	for _, tr := range detBody.Event.Tiers {
		if tr.Price == 0 {
			freeTier = tr
			break
		}
	}
	if freeTier.ID == 0 {
		t.Fatal("expected free tier on tech summit")
	}

	ordRes := client.PostJSON("/api/public/orders", map[string]any{
		"event_id":    detBody.Event.ID,
		"buyer_name":  "Rina Dev",
		"buyer_email": "rina@dev.id",
		"buyer_phone": "081311223344",
		"items": []map[string]any{
			{"tier_id": freeTier.ID, "quantity": 1},
		},
	})
	ordRes.AssertStatus(http.StatusCreated)
	var ordBody struct {
		Order models.Order `json:"order"`
	}
	_ = json.Unmarshal([]byte(ordRes.Body), &ordBody)
	if ordBody.Order.Status != "paid" {
		t.Fatalf("expected free order to auto-approve to paid, got %s", ordBody.Order.Status)
	}

	// Login owner & test brand logo upload + logo_in_docs toggle + restore default
	client.PostJSON("/api/auth/login", map[string]any{
		"email":    "owner@sorak.id",
		"password": "sorak2026",
	}).AssertOK()

	upRes := client.Upload("/api/admin/settings/logo", nil,
		webtest.File{Field: "file", Name: "brand.png", Content: makeTestLogoPNG(t)},
	)
	upRes.AssertStatus(http.StatusCreated)
	if !strings.Contains(upRes.Body, "/api/public/media/brand/logo-") {
		t.Fatalf("expected uploaded logo URL, got %s", upRes.Body)
	}

	// Disable logo_in_docs
	client.PutJSON("/api/admin/settings", map[string]any{
		"company_name":        "SorakLive",
		"tagline":             "Event Ticketing",
		"logo_in_docs":        false,
		"order_prefix":        "SRK",
		"ticket_prefix":       "TIX",
		"invoice_prefix":      "INV",
		"service_fee_percent": 3,
		"auto_approve_free":   true,
	}).AssertOK()

	// E-ticket PDF renders cleanly with logo_in_docs=false
	tixPDF := client.Get("/api/public/orders/" + ordBody.Order.OrderCode + "/eticket.pdf")
	tixPDF.AssertOK()
	if !strings.HasPrefix(tixPDF.Body, "%PDF-") {
		t.Fatal("expected valid E-Ticket PDF")
	}

	// Restore default logo
	delRes := client.DeleteJSON("/api/admin/settings/logo", nil)
	delRes.AssertOK()
	if !strings.Contains(delRes.Body, `"logo_url":""`) {
		t.Fatalf("expected empty logo_url after restore, got %s", delRes.Body)
	}
}

func TestSorakRoleAuthorizationAndSeatCancellation(t *testing.T) {
	client := testClient(t)

	// 1. Public books seated ticket V-B6 -> reserves seat
	detRes := client.GetJSON("/api/public/events/harmoni-malam-nusantara")
	detRes.AssertOK()
	var detBody struct {
		Event models.Event `json:"event"`
	}
	_ = json.Unmarshal([]byte(detRes.Body), &detBody)
	var vvipID int64
	for _, tr := range detBody.Event.Tiers {
		if tr.Code == "VVIP" {
			vvipID = tr.ID
			break
		}
	}

	ordRes := client.PostJSON("/api/public/orders", map[string]any{
		"event_id":    detBody.Event.ID,
		"buyer_name":  "Batal Test",
		"buyer_email": "batal@example.id",
		"buyer_phone": "081233445566",
		"items":       []map[string]any{{"tier_id": vvipID, "quantity": 1, "seats": []string{"V-B6"}}},
	})
	ordRes.AssertStatus(http.StatusCreated)
	var ordWrap struct {
		Order models.Order `json:"order"`
	}
	_ = json.Unmarshal([]byte(ordRes.Body), &ordWrap)

	// Seat V-B6 must now show up in occupied_seats
	checkOcc := client.GetJSON("/api/public/events/harmoni-malam-nusantara")
	if !strings.Contains(checkOcc.Body, "V-B6") {
		t.Fatalf("expected V-B6 in occupied seats, got %s", checkOcc.Body)
	}

	// 2. Role: petugas_gate
	client.PostJSON("/api/auth/login", map[string]any{
		"email":    "gate@sorak.id",
		"password": "sorak2026",
	}).AssertOK()
	client.GetJSON("/api/admin/dashboard").AssertOK()
	client.GetJSON("/api/admin/scanner/logs").AssertOK()
	client.PostJSON("/api/admin/orders/"+stringInt(ordWrap.Order.ID)+"/confirm-payment", nil).AssertStatus(http.StatusForbidden)
	client.PostJSON("/api/admin/promos", map[string]any{
		"code": "ILLEGAL", "discount_type": "percent", "discount_value": 10,
	}).AssertStatus(http.StatusForbidden)
	client.PutJSON("/api/admin/settings", map[string]any{"company_name": "Hacked"}).AssertStatus(http.StatusForbidden)
	client.PostJSON("/api/auth/logout", nil).AssertStatus(http.StatusNoContent)

	// 3. Role: kasir
	client.PostJSON("/api/auth/login", map[string]any{
		"email":    "kasir@sorak.id",
		"password": "sorak2026",
	}).AssertOK()
	client.GetJSON("/api/admin/invoices").AssertOK()
	client.PostJSON("/api/admin/scanner/scan", map[string]any{
		"code": "SRKQR-FEST-8812B-READY", "gate_name": "Gate Utama A",
	}).AssertStatus(http.StatusForbidden)
	client.PutJSON("/api/admin/settings", map[string]any{"company_name": "Hacked"}).AssertStatus(http.StatusForbidden)
	client.PostJSON("/api/admin/orders/"+stringInt(ordWrap.Order.ID)+"/cancel", map[string]any{
		"reason": "Expired test cancel",
	}).AssertOK()
	client.PostJSON("/api/auth/logout", nil).AssertStatus(http.StatusNoContent)

	// Verify V-B6 was released cleanly
	afterCancel := client.GetJSON("/api/public/events/harmoni-malam-nusantara")
	var afterDet struct {
		Event models.Event `json:"event"`
	}
	_ = json.Unmarshal([]byte(afterCancel.Body), &afterDet)
	for _, s := range afterDet.Event.OccupiedSeats {
		if s == "V-B6" {
			t.Fatalf("expected V-B6 seat to be released after cancel, still in %v", afterDet.Event.OccupiedSeats)
		}
	}

	// 4. Role: admin_event
	client.PostJSON("/api/auth/login", map[string]any{
		"email":    "admin@sorak.id",
		"password": "sorak2026",
	}).AssertOK()
	client.PostJSON("/api/admin/promos", map[string]any{
		"code": "ADMTEST", "description": "Admin promo", "discount_type": "fixed", "discount_value": 25000, "quota": 10, "is_active": true,
	}).AssertStatus(http.StatusCreated)
	client.PutJSON("/api/admin/settings", map[string]any{"company_name": "Blocked"}).AssertStatus(http.StatusForbidden)
	client.GetJSON("/api/admin/users").AssertStatus(http.StatusForbidden)
}

func stringInt(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
