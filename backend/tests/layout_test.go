package tests

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"sorak/models"
)

func TestSeededVenueLayoutShapesAndMixedCheckout(t *testing.T) {
	client := testClient(t)

	// 1. Seeded events must carry tailored venue layout presets
	checkSlugLayout := func(slug, expectedType string, expectSeatMap bool) models.Event {
		res := client.GetJSON("/api/public/events/" + slug).AssertOK()
		var body struct {
			Event models.Event `json:"event"`
		}
		if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
			t.Fatal(err)
		}
		if body.Event.HasSeatMap != expectSeatMap {
			t.Fatalf("%s: expected has_seat_map=%v, got %v", slug, expectSeatMap, body.Event.HasSeatMap)
		}
		if !strings.Contains(body.Event.SeatMapJSON, `"layout_type":"`+expectedType+`"`) {
			t.Fatalf("%s: expected layout_type %q in %s", slug, expectedType, body.Event.SeatMapJSON)
		}
		return body.Event
	}

	_ = checkSlugLayout("gelora-senayan-music-fest-2026", "festival_blocks", false)
	harmoni := checkSlugLayout("harmoni-malam-nusantara", "stadium_tribune", true)
	_ = checkSlugLayout("nusantara-tech-product-summit", "conference_hall", false)

	// Verify Harmoni stadium layout includes both side tribune wings and front box
	if !strings.Contains(harmoni.SeatMapJSON, `"zone_shape":"tribune_left"`) ||
		!strings.Contains(harmoni.SeatMapJSON, `"zone_shape":"tribune_right"`) ||
		!strings.Contains(harmoni.SeatMapJSON, `"zone_shape":"stage_front"`) {
		t.Fatalf("expected stadium wings & front box in %s", harmoni.SeatMapJSON)
	}

	// 2. Admin can configure custom venue shapes per event and mix seated + standing boxes
	client.PostJSON("/api/auth/login", map[string]any{
		"email":    "owner@sorak.id",
		"password": "sorak2026",
	}).AssertOK()

	// Add a standing pit tier (no seat_prefix) on the seated event
	tierRes := client.PostJSON("/api/admin/events/"+stringInt(harmoni.ID)+"/tiers", map[string]any{
		"name":          "Festival Pit Kotak",
		"code":          "PIT",
		"badge_color":   "#C8F65E",
		"price":         550000,
		"quota":         50,
		"perks":         "Area berdiri di samping panggung",
		"seat_prefix":   "",
		"max_per_order": 4,
	})
	tierRes.AssertStatus(http.StatusCreated)
	var tierBody struct {
		Tier models.TicketTier `json:"tier"`
	}
	if err := json.Unmarshal([]byte(tierRes.Body), &tierBody); err != nil {
		t.Fatal(err)
	}

	customMap := `{"layout_type":"theater_arc","stage_label":"SIMFONI STAGE","sections":[{"tier_code":"VVIP","label":"Orkestra Depan","mode":"seated","zone_shape":"stage_front","rows":[["V-A4","V-A5"]]},{"tier_code":"PIT","label":"Kotak Standing Samping","mode":"zone","zone_shape":"box"}]}`
	client.PutJSON("/api/admin/events/"+stringInt(harmoni.ID), map[string]any{
		"title":         harmoni.Title,
		"category":      harmoni.Category,
		"status":        harmoni.Status,
		"venue_id":      harmoni.VenueID,
		"has_seat_map":  true,
		"seat_map_json": customMap,
	}).AssertOK()

	updated := checkSlugLayout("harmoni-malam-nusantara", "theater_arc", true)
	var vvipID int64
	for _, tr := range updated.Tiers {
		if tr.Code == "VVIP" {
			vvipID = tr.ID
		}
	}

	// Place mixed order containing both a numbered seat (VVIP V-A2) AND a standing box tier (PIT x2)
	client.PostJSON("/api/public/orders", map[string]any{
		"event_id":       updated.ID,
		"buyer_name":     "Budi Mixed",
		"buyer_email":    "budi@mixed.id",
		"buyer_phone":    "081200099988",
		"payment_method": "qris",
		"items": []map[string]any{
			{"tier_id": vvipID, "quantity": 1, "seats": []string{"V-A4"}},
			{"tier_id": tierBody.Tier.ID, "quantity": 2},
		},
	}).AssertStatus(http.StatusCreated)
}

func TestAdminMasterVenueLayoutsCRUD(t *testing.T) {
	client := testClient(t)

	client.PostJSON("/api/auth/login", map[string]any{
		"email":    "owner@sorak.id",
		"password": "sorak2026",
	}).AssertOK()

	listRes := client.GetJSON("/api/admin/layouts").AssertOK()
	if !strings.Contains(listRes.Body, "STD-TRIBUN") || !strings.Contains(listRes.Body, "FEST-KOTAK") {
		t.Fatalf("expected seeded master layouts, got %s", listRes.Body)
	}

	createRes := client.PostJSON("/api/admin/layouts", map[string]any{
		"code":          "VIP-CLUB",
		"name":          "Club Stage + Kotak Lounge",
		"layout_type":   "festival_blocks",
		"has_seat_map":  false,
		"seat_map_json": `{"layout_type":"festival_blocks","stage_label":"DJ STAGE","sections":[{"tier_code":"VIP","label":"VIP Table Kotak","mode":"zone","zone_shape":"box"}]}`,
		"description":   "Template khusus venue indoor klub & lounge",
	})
	createRes.AssertStatus(http.StatusCreated)
	var created struct {
		Layout models.VenueLayout `json:"layout"`
	}
	if err := json.Unmarshal([]byte(createRes.Body), &created); err != nil {
		t.Fatal(err)
	}

	client.PutJSON("/api/admin/layouts/"+stringInt(created.Layout.ID), map[string]any{
		"code":          "VIP-CLUB",
		"name":          "Club Stage + Kotak Lounge Updated",
		"layout_type":   "festival_blocks",
		"has_seat_map":  false,
		"seat_map_json": created.Layout.SeatMapJSON,
	}).AssertOK()

	client.Delete("/api/admin/layouts/" + stringInt(created.Layout.ID)).AssertOK()
}
