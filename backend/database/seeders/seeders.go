package seeders

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"

	"sorak/webdist"
)

var All = []laravel.Seeder{
	{Name: "database", Run: runDemoSeeder, WithoutEvents: true},
}

func stageSeatMapJSON() string {
	payload := map[string]any{
		"layout_type": "stadium_tribune",
		"stage_label": "MAIN STAGE — ARENA TENNIS INDOOR",
		"sections": []map[string]any{
			{
				"tier_code":  "VVIP",
				"label":      "Front Row VVIP Box",
				"mode":       "seated",
				"zone_shape": "stage_front",
				"subtitle":   "Kotak baris depan tepat di muka panggung",
				"rows": [][]string{
					{"V-A1", "V-A2", "V-A3", "", "V-A4", "V-A5", "V-A6"},
					{"V-B1", "V-B2", "V-B3", "", "V-B4", "V-B5", "V-B6"},
				},
			},
			{
				"tier_code":  "TRIBUNE",
				"label":      "Tribun Barat",
				"mode":       "seated",
				"zone_shape": "tribune_left",
				"subtitle":   "Tribun elevasi sisi kiri",
				"rows": [][]string{
					{"TR-A1", "TR-A2"},
					{"TR-A3", "TR-A4"},
				},
			},
			{
				"tier_code":  "CAT1",
				"label":      "Arena Tengah CAT-1",
				"mode":       "seated",
				"zone_shape": "grid",
				"subtitle":   "Zona tengah akustik simfoni",
				"rows": [][]string{
					{"C1-A1", "C1-A2", "C1-A3", "C1-A4", "", "C1-A5", "C1-A6", "C1-A7", "C1-A8"},
					{"C1-B1", "C1-B2", "C1-B3", "C1-B4", "", "C1-B5", "C1-B6", "C1-B7", "C1-B8"},
				},
			},
			{
				"tier_code":  "TRIBUNE",
				"label":      "Tribun Timur",
				"mode":       "seated",
				"zone_shape": "tribune_right",
				"subtitle":   "Tribun elevasi sisi kanan",
				"rows": [][]string{
					{"TR-A5", "TR-A6"},
					{"TR-A7", "TR-A8"},
				},
			},
		},
	}
	b, _ := json.Marshal(payload)
	return string(b)
}

func festivalBlocksJSON() string {
	payload := map[string]any{
		"layout_type":     "festival_blocks",
		"stage_label":     "PANGGUNG GELORA A",
		"sub_stage_label": "INDIE STAGE B",
		"sections": []map[string]any{
			{
				"tier_code":  "EB-FEST",
				"label":      "Early Bird Front Pit",
				"mode":       "zone",
				"zone_shape": "stage_front",
				"subtitle":   "Area depan panggung utama · Standing bebas",
			},
			{
				"tier_code":  "VIP-PASS",
				"label":      "VIP Backstage & Lounge Deck",
				"mode":       "zone",
				"zone_shape": "tribune_right",
				"subtitle":   "Dek pandang tinggi + jalur gate VIP",
			},
			{
				"tier_code":  "REG-FEST",
				"label":      "Regular Festival Arena",
				"mode":       "zone",
				"zone_shape": "box",
				"subtitle":   "Akses 2 panggung + zona kuliner & art market",
			},
		},
	}
	b, _ := json.Marshal(payload)
	return string(b)
}

func theaterArcJSON() string {
	payload := map[string]any{
		"layout_type": "theater_arc",
		"stage_label": "PROSCENIUM SYMPHONY STAGE",
		"sections": []map[string]any{
			{
				"tier_code":  "VVIP",
				"label":      "Orchestra Front VVIP",
				"mode":       "seated",
				"zone_shape": "stage_front",
				"rows": [][]string{
					{"V-A1", "V-A2", "V-A3", "", "V-A4", "V-A5", "V-A6"},
				},
			},
			{
				"tier_code":  "CAT1",
				"label":      "Dress Circle CAT-1",
				"mode":       "seated",
				"zone_shape": "grid",
				"rows": [][]string{
					{"C1-A1", "C1-A2", "C1-A3", "C1-A4", "", "C1-A5", "C1-A6", "C1-A7", "C1-A8"},
				},
			},
			{
				"tier_code":  "TRIBUNE",
				"label":      "Tribun Balkon Atas",
				"mode":       "seated",
				"zone_shape": "tribune_arc",
				"rows": [][]string{
					{"TR-A1", "TR-A2", "TR-A3", "TR-A4", "", "TR-A5", "TR-A6", "TR-A7", "TR-A8"},
				},
			},
		},
	}
	b, _ := json.Marshal(payload)
	return string(b)
}

func conferenceHallJSON() string {
	payload := map[string]any{
		"layout_type": "conference_hall",
		"stage_label": "KEYNOTE STAGE — CONVENTION HALL",
		"sections": []map[string]any{
			{
				"tier_code":  "PRO-CONF",
				"label":      "Main Hall & Workshop Seats",
				"mode":       "zone",
				"zone_shape": "box",
				"subtitle":   "Akses 2 track konferensi, makan siang & rekaman",
			},
			{
				"tier_code":  "COMM-FREE",
				"label":      "Startup Expo Pavilion (Gratis)",
				"mode":       "zone",
				"zone_shape": "tribune_arc",
				"subtitle":   "Booth expo komunitas & sesi panel terbuka",
			},
		},
	}
	b, _ := json.Marshal(payload)
	return string(b)
}

func runDemoSeeder(ctx context.Context) error {
	now := time.Now()

	// Copy embedded seed media so covers & gallery work offline immediately
	_ = copySeedMedia()

	// 1. Company Settings
	existingSettings, _ := db.Table("company_settings").Count(ctx)
	if existingSettings == 0 {
		if err := db.Table("company_settings").Insert(ctx, db.Values{
			"company_name":        "SorakLive",
			"tagline":             "Platform Tiket Konser, Festival & Arena Modern",
			"description":         "Solusi manajemen event, penjualan tiket multi-tier, pemetaan kursi arena, dan check-in QR gate berkecepatan tinggi untuk promotor Indonesia.",
			"address":             "Jl. Jend. Sudirman Kav. 52-53, SCBD Lot 14",
			"city":                "Jakarta Selatan",
			"phone":               "+62 21 5088 9400",
			"whatsapp":            "+62 811 9876 5400",
			"email":               "halo@sorak.id",
			"website":             "https://sorak.id",
			"npwp":                "03.981.442.1-012.000",
			"bank_name":           "Bank Mandiri",
			"bank_account_number": "122-00-9881726-4",
			"bank_account_holder": "PT Sorak Kreasi Nusantara",
			"qris_label":          "QRIS SorakLive Official",
			"logo_url":            "",
			"logo_in_docs":        true,
			"order_prefix":        "SRK",
			"ticket_prefix":       "TIX",
			"invoice_prefix":      "INV",
			"service_fee_percent": 3,
			"auto_approve_free":   true,
			"created_at":          now,
			"updated_at":          now,
		}); err != nil {
			return err
		}
	}

	// 2. Users (Owner, Admin Event, Petugas Gate, Kasir)
	usersCount, _ := db.Table("users").Count(ctx)
	if usersCount == 0 {
		pwOwner, _ := hash.Make(ctx, "sorak2026")
		pwAdmin, _ := hash.Make(ctx, "sorak2026")
		pwGate, _ := hash.Make(ctx, "sorak2026")
		pwKasir, _ := hash.Make(ctx, "sorak2026")

		for _, u := range []db.Values{
			{
				"name":            "Raka Pratama (Promotor Owner)",
				"email":           "owner@sorak.id",
				"role":            "owner",
				"gate_assignment": "Semua Gate",
				"password":        pwOwner,
				"created_at":      now,
				"updated_at":      now,
			},
			{
				"name":            "Nadia Kusuma (Admin Event)",
				"email":           "admin@sorak.id",
				"role":            "admin_event",
				"gate_assignment": "VIP Hospitality Lounge",
				"password":        pwAdmin,
				"created_at":      now,
				"updated_at":      now,
			},
			{
				"name":            "Dimas Wijaya (Koordinator Gate A)",
				"email":           "gate@sorak.id",
				"role":            "petugas_gate",
				"gate_assignment": "Gate Utama A",
				"password":        pwGate,
				"created_at":      now,
				"updated_at":      now,
			},
			{
				"name":            "Sari Wulandari (Kasir & Verifikasi)",
				"email":           "kasir@sorak.id",
				"role":            "kasir",
				"gate_assignment": "Loket & Konfirmasi Transfer",
				"password":        pwKasir,
				"created_at":      now,
				"updated_at":      now,
			},
		} {
			if err := db.Table("users").Insert(ctx, u); err != nil {
				return err
			}
		}
	} else {
		// Ensure demo kasir exists even on already-seeded dev databases
		kasirExists, _ := db.Table("users").Where("email", "=", "kasir@sorak.id").Count(ctx)
		if kasirExists == 0 {
			pwKasir, _ := hash.Make(ctx, "sorak2026")
			_ = db.Table("users").Insert(ctx, db.Values{
				"name":            "Sari Wulandari (Kasir & Verifikasi)",
				"email":           "kasir@sorak.id",
				"role":            "kasir",
				"gate_assignment": "Loket & Konfirmasi Transfer",
				"password":        pwKasir,
				"created_at":      now,
				"updated_at":      now,
			})
		}
	}

	// 3. Venues
	venuesCount, _ := db.Table("venues").Count(ctx)
	var vGBK, vTennis, vBandung, vSurabaya, vJogja int64
	if venuesCount == 0 {
		vGBK, _ = db.Table("venues").InsertGetID(ctx, db.Values{
			"code":            "JKT-GBK",
			"name":            "Stadion Madya Gelora Bung Karno",
			"city":            "Jakarta Pusat",
			"address":         "Jl. Pintu Satu Senayan, Gelora, Tanah Abang",
			"venue_type":      "Open-Air Stadium",
			"capacity":        12000,
			"latitude":        -6.2179,
			"longitude":       106.7988,
			"facilities_json": `["3 Gate Masuk QR","Food Court Plaza","Musholla & Klinik","VIP Lounge"]`,
			"created_at":      now,
			"updated_at":      now,
		})
		vTennis, _ = db.Table("venues").InsertGetID(ctx, db.Values{
			"code":            "JKT-TIN",
			"name":            "Tennis Indoor Senayan",
			"city":            "Jakarta Selatan",
			"address":         "Kawasan Olahraga Senayan, Jl. Pintu Satu",
			"venue_type":      "Indoor Concert Arena",
			"capacity":        4200,
			"latitude":        -6.2206,
			"longitude":       106.8035,
			"facilities_json": `["AC Sentral","Tribun Bernomor","Sound System Line Array","Gate VVIP Terpisah"]`,
			"created_at":      now,
			"updated_at":      now,
		})
		vBandung, _ = db.Table("venues").InsertGetID(ctx, db.Values{
			"code":            "BDG-BCH",
			"name":            "Bandung Creative Convention Hall",
			"city":            "Bandung",
			"address":         "Jl. Asia Afrika No. 112, Sumur Bandung",
			"venue_type":      "Convention & Conference",
			"capacity":        2400,
			"latitude":        -6.9214,
			"longitude":       107.6109,
			"facilities_json": `["Breakout Rooms","Fiber Wi-Fi 10Gbps","Exhibition Booths","Self Check-In Kiosk"]`,
			"created_at":      now,
			"updated_at":      now,
		})
		vSurabaya, _ = db.Table("venues").InsertGetID(ctx, db.Values{
			"code":            "SBY-PKS",
			"name":            "Kenjeran Waterfront Park",
			"city":            "Surabaya",
			"address":         "Jl. Pantai Kenjeran Timur, Bulak",
			"venue_type":      "Waterfront Park & Track",
			"capacity":        6000,
			"latitude":        -7.2484,
			"longitude":       112.7966,
			"facilities_json": `["Start/Finish Arch","Hydration Station","Bag Drop QR","Afterparty Stage"]`,
			"created_at":      now,
			"updated_at":      now,
		})
		vJogja, _ = db.Table("venues").InsertGetID(ctx, db.Values{
			"code":            "YOG-JNM",
			"name":            "Jogja National Museum Bloc",
			"city":            "Yogyakarta",
			"address":         "Jl. Prof. DR. Ki Amri Yahya No.1, Pakuncen",
			"venue_type":      "Art Gallery & Courtyard",
			"capacity":        1500,
			"latitude":        -7.7995,
			"longitude":       110.3522,
			"facilities_json": `["Galeri Audio-Visual","Ruang Kuratorial","Art Market","Kopi & Studio"]`,
			"created_at":      now,
			"updated_at":      now,
		})
	} else {
		venues, _ := db.Table("venues").OrderBy("id").Get[struct {
			ID int64 `db:"id"`
		}](ctx)
		if len(venues) >= 5 {
			vGBK, vTennis, vBandung, vSurabaya, vJogja = venues[0].ID, venues[1].ID, venues[2].ID, venues[3].ID, venues[4].ID
		}
	}

	// 4. Events & Tiers
	eventsCount, _ := db.Table("events").Count(ctx)
	if eventsCount == 0 {
		// Event 1: Music Festival (No Seat Map)
		ev1ID, err := db.Table("events").InsertGetID(ctx, db.Values{
			"title":           "Gelora Senayan Music Fest 2026",
			"slug":            "gelora-senayan-music-fest-2026",
			"category":        "musik",
			"status":          "published",
			"venue_id":        vGBK,
			"organizer_name":  "Sorak Live Production",
			"tagline":         "18 Penampil Lintas Generasi, 2 Panggung Spektakuler, 1 Malam Tak Terlupakan.",
			"description":     "Festival musik akbar tahunan di jantung kota Jakarta dengan tata cahaya laser 360 derajat, dua panggung utama (Panggung Gelora & Panggung Indie), serta zona kuliner dan instalasi interaktif.",
			"cover_image_url": "/api/public/media/gallery/seed-festival-stage.jpg",
			"start_at":        now.AddDate(0, 1, 14).Truncate(time.Hour).Add(15 * time.Hour),
			"end_at":          now.AddDate(0, 1, 14).Truncate(time.Hour).Add(23 * time.Hour),
			"gates_json":      `["Gate Utama A","Gate Timur B","VIP Hospitality Lounge"]`,
			"lineup_json":     `[{"name":"Hindia x Feast","role":"Headliner Stage A","time":"21:30 WIB"},{"name":"Nadin Amizah","role":"Sunset Acoustic","time":"18:45 WIB"},{"name":"Tulus","role":"Main Stage Closing","time":"22:45 WIB"},{"name":"Reality Club","role":"Indie Stage Headliner","time":"20:15 WIB"}]`,
			"has_seat_map":    false,
			"seat_map_json":   festivalBlocksJSON(),
			"is_featured":     true,
			"created_at":      now,
			"updated_at":      now,
		})
		if err != nil {
			return err
		}

		tEv1Early, _ := db.Table("ticket_tiers").InsertGetID(ctx, db.Values{
			"event_id": ev1ID, "name": "Early Bird Festival", "code": "EB-FEST", "badge_color": "#C8F65E",
			"price": 285000, "quota": 500, "sold_count": 3, "perks": "Akses semua panggung standing + e-wristband QR cepat",
			"seat_prefix": "", "max_per_order": 6, "sort_order": 1, "created_at": now, "updated_at": now,
		})
		tEv1VIP, _ := db.Table("ticket_tiers").InsertGetID(ctx, db.Values{
			"event_id": ev1ID, "name": "VIP Backstage & Lounge", "code": "VIP-PASS", "badge_color": "#FF4D2D",
			"price": 950000, "quota": 150, "sold_count": 2, "perks": "Jalur gate VIP khusus, dek pandang tinggi, minuman & lounge AC",
			"seat_prefix": "", "max_per_order": 4, "sort_order": 2, "created_at": now, "updated_at": now,
		})
		_ = db.Table("ticket_tiers").Insert(ctx, db.Values{
			"event_id": ev1ID, "name": "Regular Festival", "code": "REG-FEST", "badge_color": "#0F1115",
			"price": 425000, "quota": 1200, "sold_count": 0, "perks": "Akses penuh 2 panggung utama + area kuliner & art market",
			"seat_prefix": "", "max_per_order": 8, "sort_order": 3, "created_at": now, "updated_at": now,
		})

		// Event 2: Seated Concert (WITH Interactive Seat Map!)
		ev2ID, err := db.Table("events").InsertGetID(ctx, db.Values{
			"title":           "Konser Intim: Harmoni Malam Nusantara",
			"slug":            "harmoni-malam-nusantara",
			"category":        "musik",
			"status":          "published",
			"venue_id":        vTennis,
			"organizer_name":  "Svara Orkestra & SorakLive",
			"tagline":         "Pertunjukan orkestra modern 45 musisi dengan pilihan kursi tribun bernomor.",
			"description":     "Konser akustik megah berformat seated indoor dengan kualitas tata suara simfoni. Penonton dapat memilih langsung nomor kursi VVIP, CAT-1, atau Tribun Atas pada denah arena interaktif.",
			"cover_image_url": "/api/public/media/gallery/seed-arena-night.jpg",
			"start_at":        now.AddDate(0, 0, 22).Truncate(time.Hour).Add(19 * time.Hour),
			"end_at":          now.AddDate(0, 0, 22).Truncate(time.Hour).Add(22 * time.Hour),
			"gates_json":      `["Gate VVIP Barat","Gate Tribun Timur","Gate Utama A"]`,
			"lineup_json":     `[{"name":"Erwin Gutawa Orchestra","role":"Full 45-Piece Ensemble","time":"19:30 WIB"},{"name":"Yura Yunita","role":"Guest Soloist","time":"20:45 WIB"},{"name":"Isyana Sarasvati","role":"Aria & Piano Concerto","time":"21:15 WIB"}]`,
			"has_seat_map":    true,
			"seat_map_json":   stageSeatMapJSON(),
			"is_featured":     true,
			"created_at":      now,
			"updated_at":      now,
		})
		if err != nil {
			return err
		}

		tEv2VVIP, _ := db.Table("ticket_tiers").InsertGetID(ctx, db.Values{
			"event_id": ev2ID, "name": "Front Row VVIP", "code": "VVIP", "badge_color": "#FF4D2D",
			"price": 1450000, "quota": 12, "sold_count": 2, "perks": "Kursi baris depan V-A/V-B, meet & greet pass, program book eksklusif",
			"seat_prefix": "V-", "max_per_order": 4, "sort_order": 1, "created_at": now, "updated_at": now,
		})
		tEv2CAT1, _ := db.Table("ticket_tiers").InsertGetID(ctx, db.Values{
			"event_id": ev2ID, "name": "Arena Tengah CAT-1", "code": "CAT1", "badge_color": "#0F1115",
			"price": 780000, "quota": 16, "sold_count": 2, "perks": "Kursi tengah simfoni C1-A/C1-B dengan sudut akustik optimal",
			"seat_prefix": "C1-", "max_per_order": 6, "sort_order": 2, "created_at": now, "updated_at": now,
		})
		_ = db.Table("ticket_tiers").Insert(ctx, db.Values{
			"event_id": ev2ID, "name": "Tribun Atas Festival View", "code": "TRIBUNE", "badge_color": "#C8F65E",
			"price": 420000, "quota": 8, "sold_count": 0, "perks": "Kursi tribun TR-A dengan pemandangan panggung menyeluruh",
			"seat_prefix": "TR-", "max_per_order": 6, "sort_order": 3, "created_at": now, "updated_at": now,
		})

		// Event 3: Tech Conference (includes Free Tier & Paid Tier)
		ev3ID, err := db.Table("events").InsertGetID(ctx, db.Values{
			"title":           "Nusantara Tech & Product Summit",
			"slug":            "nusantara-tech-product-summit",
			"category":        "konferensi",
			"status":          "published",
			"venue_id":        vBandung,
			"organizer_name":  "Bandung Product Collective",
			"tagline":         "2 Hari, 24 Pembicara Engineering, AI Systems & Design Leadership.",
			"description":     "Konferensi praktisi teknologi terdepan membahas arsitektur backend skala tinggi, AI product craft, dan skalabilitas tim engineering di Asia Tenggara.",
			"cover_image_url": "/api/public/media/gallery/seed-tech-summit.jpg",
			"start_at":        now.AddDate(0, 1, 2).Truncate(time.Hour).Add(9 * time.Hour),
			"end_at":          now.AddDate(0, 1, 2).Truncate(time.Hour).Add(18 * time.Hour),
			"gates_json":      `["Main Hall Registration","Workshop Room A","VIP Speaker Lounge"]`,
			"lineup_json":     `[{"name":"Arief Budiman","role":"Principal Systems Architect","time":"09:30 WIB"},{"name":"Sinta Permata","role":"VP of AI Product","time":"11:00 WIB"},{"name":"Dimas Hartono","role":"Staff Infrastructure Lead","time":"14:15 WIB"}]`,
			"has_seat_map":    false,
			"seat_map_json":   conferenceHallJSON(),
			"is_featured":     true,
			"created_at":      now,
			"updated_at":      now,
		})
		if err != nil {
			return err
		}

		_ = db.Table("ticket_tiers").Insert(ctx, db.Values{
			"event_id": ev3ID, "name": "Komunitas Expo Free Pass", "code": "COMM-FREE", "badge_color": "#C8F65E",
			"price": 0, "quota": 300, "sold_count": 0, "perks": "Akses Main Hall & Booth Expo Startup (QR terbit otomatis)",
			"seat_prefix": "", "max_per_order": 2, "sort_order": 1, "created_at": now, "updated_at": now,
		})
		_ = db.Table("ticket_tiers").Insert(ctx, db.Values{
			"event_id": ev3ID, "name": "Pro Conference Pass", "code": "PRO-CONF", "badge_color": "#FF4D2D",
			"price": 350000, "quota": 250, "sold_count": 0, "perks": "Full access 2 track conference, makan siang, e-certificate & rekaman",
			"seat_prefix": "", "max_per_order": 5, "sort_order": 2, "created_at": now, "updated_at": now,
		})

		// Event 4: Sport Night Run
		ev4ID, err := db.Table("events").InsertGetID(ctx, db.Values{
			"title":           "Sorak Night Run 10K & Afterparty",
			"slug":            "sorak-night-run-10k",
			"category":        "olahraga",
			"status":          "published",
			"venue_id":        vSurabaya,
			"organizer_name":  "Surabaya Endurance Club",
			"tagline":         "Lari malam tepi laut berhiaskan instalasi neon + panggung DJ finish line.",
			"description":     "Kompetisi lari jalan raya malam hari rute 5K & 10K bersertifikat dengan timing chip, medali finisher metalik, dan konser afterparty di garis finis.",
			"cover_image_url": "/api/public/media/gallery/seed-night-crowd.jpg",
			"start_at":        now.AddDate(0, 1, 28).Truncate(time.Hour).Add(18 * time.Hour),
			"end_at":          now.AddDate(0, 1, 28).Truncate(time.Hour).Add(22 * time.Hour),
			"gates_json":      `["Start Corral Gate A","Race Pack Verification","VIP Lounge"]`,
			"lineup_json":     `[{"name":"5K Fun Run Wave","role":"Open Category","time":"19:00 WIB"},{"name":"10K Timed Race","role":"Championship Wave","time":"19:15 WIB"},{"name":"Midnight Neon DJ Set","role":"Afterparty Stage","time":"20:45 WIB"}]`,
			"has_seat_map":    false,
			"seat_map_json":   "{}",
			"is_featured":     false,
			"created_at":      now,
			"updated_at":      now,
		})
		if err != nil {
			return err
		}
		_ = db.Table("ticket_tiers").Insert(ctx, db.Values{
			"event_id": ev4ID, "name": "5K Fun Run + Medali", "code": "RUN-5K", "badge_color": "#C8F65E",
			"price": 225000, "quota": 600, "sold_count": 0, "perks": "BIB QR + Jersey Teknis + Medali Finisher + Afterparty",
			"seat_prefix": "", "max_per_order": 5, "sort_order": 1, "created_at": now, "updated_at": now,
		})
		_ = db.Table("ticket_tiers").Insert(ctx, db.Values{
			"event_id": ev4ID, "name": "10K Championship Pack", "code": "RUN-10K", "badge_color": "#FF4D2D",
			"price": 325000, "quota": 400, "sold_count": 0, "perks": "BIB Chip Timing + Singlet Pro + Bag Drop QR + VIP Finish Zone",
			"seat_prefix": "", "max_per_order": 5, "sort_order": 2, "created_at": now, "updated_at": now,
		})

		// Event 5: Art & Design Exhibition
		ev5ID, err := db.Table("events").InsertGetID(ctx, db.Values{
			"title":           "Pameran Seni & Desain: Cahaya Urban",
			"slug":            "pameran-seni-cahaya-urban",
			"category":        "seni",
			"status":          "published",
			"venue_id":        vJogja,
			"organizer_name":  "Kolektif Ruang Yogya",
			"tagline":         "Instalasi cahaya imersif, tipografi eksperimental, dan pasar karya lokal.",
			"description":     "Pameran seni media baru dan instalasi cahaya interaktif dari 30 seniman kontemporer Yogyakarta, lengkap dengan tur kuratorial sore hari.",
			"cover_image_url": "/api/public/media/gallery/seed-art-light.jpg",
			"start_at":        now.AddDate(0, 0, 10).Truncate(time.Hour).Add(10 * time.Hour),
			"end_at":          now.AddDate(0, 0, 10).Truncate(time.Hour).Add(21 * time.Hour),
			"gates_json":      `["Main Gallery Gate","Kurator Lounge"]`,
			"lineup_json":     `[{"name":"Studio Cahaya Jogja","role":"Laser Pavilion Room 1","time":"10:00 WIB"},{"name":"Tur Kuratorial Sesi Sore","role":"Bersama Kurator Tamu","time":"16:00 WIB"}]`,
			"has_seat_map":    false,
			"seat_map_json":   "{}",
			"is_featured":     false,
			"created_at":      now,
			"updated_at":      now,
		})
		if err != nil {
			return err
		}
		_ = db.Table("ticket_tiers").Insert(ctx, db.Values{
			"event_id": ev5ID, "name": "Exhibition Day Pass", "code": "ART-DAY", "badge_color": "#0F1115",
			"price": 95000, "quota": 350, "sold_count": 0, "perks": "Akses 6 ruang pameran instalasi + booklet digital",
			"seat_prefix": "", "max_per_order": 6, "sort_order": 1, "created_at": now, "updated_at": now,
		})
		_ = db.Table("ticket_tiers").Insert(ctx, db.Values{
			"event_id": ev5ID, "name": "Kurator Tour & Print Edition", "code": "ART-KUR", "badge_color": "#FF4D2D",
			"price": 240000, "quota": 80, "sold_count": 0, "perks": "Tur dipandu kurator + poster edisi terbatas A3 bertanda tangan",
			"seat_prefix": "", "max_per_order": 4, "sort_order": 2, "created_at": now, "updated_at": now,
		})

		// 5. Promo Codes
		validUntil := now.AddDate(0, 2, 0)
		for _, p := range []db.Values{
			{
				"code": "SORAK20", "description": "Diskon 20% maksimal Rp 150.000 untuk semua event",
				"discount_type": "percent", "discount_value": 20, "min_subtotal": 200000, "max_discount": 150000,
				"quota": 200, "used_count": 2, "event_id": nil, "valid_until": validUntil, "is_active": true,
				"created_at": now, "updated_at": now,
			},
			{
				"code": "VIP150K", "description": "Potongan langsung Rp 150.000 untuk transaksi minimal Rp 750.000",
				"discount_type": "fixed", "discount_value": 150000, "min_subtotal": 750000, "max_discount": 150000,
				"quota": 80, "used_count": 1, "event_id": nil, "valid_until": validUntil, "is_active": true,
				"created_at": now, "updated_at": now,
			},
		} {
			if err := db.Table("promo_codes").Insert(ctx, p); err != nil {
				return err
			}
		}

		// 6. Seed Demo Orders, Tickets, Gate Scans, Invoices & Expenses
		// Order 1: Paid order on Event 1 (with 1 already checked-in ticket + 1 active ready-to-scan ticket!)
		paidAt := now.Add(-18 * time.Hour)
		checkedAt := now.Add(-2 * time.Hour)
		ord1ID, _ := db.Table("orders").InsertGetID(ctx, db.Values{
			"order_code": "SRK-260101", "event_id": ev1ID, "promo_code": "SORAK20",
			"buyer_name": "Bagas Adi Nugroho", "buyer_email": "bagas.nugroho@example.id", "buyer_phone": "081234567890", "buyer_city": "Jakarta Selatan",
			"subtotal": 570000, "discount_amount": 114000, "service_fee": 13680, "total_amount": 469680,
			"status": "paid", "payment_method": "transfer_bank", "payment_note": "Transfer Mandiri m-Banking Ref #88912",
			"payment_uploaded_at": paidAt, "confirmed_at": paidAt, "confirmed_by": "Nadia Kusuma",
			"notes": "Demo paid order siap scan di gate", "created_at": paidAt, "updated_at": paidAt,
		})
		t1ID, _ := db.Table("tickets").InsertGetID(ctx, db.Values{
			"order_id": ord1ID, "event_id": ev1ID, "tier_id": tEv1Early,
			"ticket_code": "TIX-260101A", "qr_token": "SRKQR-FEST-8812A-VALID",
			"holder_name": "Bagas Adi Nugroho", "holder_email": "bagas.nugroho@example.id", "seat_code": "",
			"status": "checked_in", "checked_in_at": checkedAt, "checked_in_gate": "Gate Utama A", "checked_in_by": "Dimas Wijaya",
			"created_at": paidAt, "updated_at": checkedAt,
		})
		_ = db.Table("tickets").Insert(ctx, db.Values{
			"order_id": ord1ID, "event_id": ev1ID, "tier_id": tEv1Early,
			"ticket_code": "TIX-260101B", "qr_token": "SRKQR-FEST-8812B-READY",
			"holder_name": "Citra Lestari", "holder_email": "citra@example.id", "seat_code": "",
			"status": "active", "checked_in_at": nil, "checked_in_gate": "", "checked_in_by": "",
			"created_at": paidAt, "updated_at": paidAt,
		})
		_ = db.Table("invoices").Insert(ctx, db.Values{
			"invoice_number": "INV-260101", "order_id": ord1ID, "event_id": ev1ID,
			"title": "Pembelian 2x Early Bird Festival — Gelora Senayan Music Fest",
			"total_amount": 469680, "paid_amount": 469680, "status": "paid",
			"due_date": paidAt.Add(24 * time.Hour), "paid_at": paidAt, "created_at": paidAt, "updated_at": paidAt,
		})
		_ = db.Table("gate_scan_logs").Insert(ctx, db.Values{
			"event_id": ev1ID, "ticket_id": t1ID, "scanned_code": "SRKQR-FEST-8812A-VALID",
			"gate_name": "Gate Utama A", "scanner_name": "Dimas Wijaya",
			"result": "valid", "message": "Check-in berhasil via Gate Utama A", "scanned_at": checkedAt,
		})

		// Order 2: Paid Seated Concert Order (reserves seats V-A1, V-A2)
		ord2ID, _ := db.Table("orders").InsertGetID(ctx, db.Values{
			"order_code": "SRK-260102", "event_id": ev2ID, "promo_code": "VIP150K",
			"buyer_name": "Dewi Kartika", "buyer_email": "dewi.kartika@example.id", "buyer_phone": "081398765432", "buyer_city": "Bandung",
			"subtotal": 2900000, "discount_amount": 150000, "service_fee": 82500, "total_amount": 2832500,
			"status": "paid", "payment_method": "transfer_bank", "payment_note": "Transfer BCA Prioritas",
			"payment_uploaded_at": paidAt, "confirmed_at": paidAt, "confirmed_by": "Raka Pratama",
			"notes": "VVIP Seated Pair V-A1 & V-A2", "created_at": paidAt, "updated_at": paidAt,
		})
		for i, seat := range []string{"V-A1", "V-A2"} {
			code := "TIX-260102A"
			tok := "SRKQR-VVIP-VA1-READY"
			holder := "Dewi Kartika"
			if i == 1 {
				code = "TIX-260102B"
				tok = "SRKQR-VVIP-VA2-READY"
				holder = "Hendra Wijaya"
			}
			_ = db.Table("tickets").Insert(ctx, db.Values{
				"order_id": ord2ID, "event_id": ev2ID, "tier_id": tEv2VVIP,
				"ticket_code": code, "qr_token": tok,
				"holder_name": holder, "holder_email": "dewi.kartika@example.id", "seat_code": seat,
				"status": "active", "created_at": paidAt, "updated_at": paidAt,
			})
		}
		_ = db.Table("invoices").Insert(ctx, db.Values{
			"invoice_number": "INV-260102", "order_id": ord2ID, "event_id": ev2ID,
			"title": "Pembelian 2x Front Row VVIP (V-A1, V-A2)",
			"total_amount": 2832500, "paid_amount": 2832500, "status": "paid",
			"due_date": paidAt.Add(24 * time.Hour), "paid_at": paidAt, "created_at": paidAt, "updated_at": paidAt,
		})

		// Order 3: Awaiting Verification (Uploaded proof, ready for Admin confirmation!)
		ord3ID, _ := db.Table("orders").InsertGetID(ctx, db.Values{
			"order_code": "SRK-260103", "event_id": ev2ID, "promo_code": "",
			"buyer_name": "Fajar Ramadhan", "buyer_email": "fajar.r@example.id", "buyer_phone": "085611223344", "buyer_city": "Tangerang",
			"subtotal": 1560000, "discount_amount": 0, "service_fee": 46800, "total_amount": 1606800,
			"status": "awaiting_verification", "payment_method": "transfer_bank",
			"payment_proof_url": "/api/public/media/gallery/seed-festival-stage.jpg",
			"payment_note":      "Transfer Mandiri An. Fajar Ramadhan tgl hari ini Rp 1.606.800",
			"payment_uploaded_at": now.Add(-35 * time.Minute),
			"notes":               "Menunggu konfirmasi kasir/admin", "created_at": now.Add(-45 * time.Minute), "updated_at": now.Add(-35 * time.Minute),
		})
		for i, seat := range []string{"C1-A3", "C1-A4"} {
			code := "TIX-260103A"
			tok := "SRKQR-CAT1-A3-PEND"
			if i == 1 {
				code = "TIX-260103B"
				tok = "SRKQR-CAT1-A4-PEND"
			}
			_ = db.Table("tickets").Insert(ctx, db.Values{
				"order_id": ord3ID, "event_id": ev2ID, "tier_id": tEv2CAT1,
				"ticket_code": code, "qr_token": tok,
				"holder_name": "Fajar Ramadhan", "holder_email": "fajar.r@example.id", "seat_code": seat,
				"status": "pending", "created_at": now.Add(-45 * time.Minute), "updated_at": now.Add(-45 * time.Minute),
			})
		}
		_ = db.Table("invoices").Insert(ctx, db.Values{
			"invoice_number": "INV-260103", "order_id": ord3ID, "event_id": ev2ID,
			"title": "Pembelian 2x Arena Tengah CAT-1 (C1-A3, C1-A4)",
			"total_amount": 1606800, "paid_amount": 0, "status": "unpaid",
			"due_date": now.Add(23 * time.Hour), "created_at": now.Add(-45 * time.Minute), "updated_at": now.Add(-45 * time.Minute),
		})

		// Order 4: VIP Paid Order on Event 1 (for extra revenue & VIP scan demo)
		ord4ID, _ := db.Table("orders").InsertGetID(ctx, db.Values{
			"order_code": "SRK-260104", "event_id": ev1ID, "promo_code": "",
			"buyer_name": "Tasya Kamila Putri", "buyer_email": "tasya@example.id", "buyer_phone": "081900112233", "buyer_city": "Surabaya",
			"subtotal": 1900000, "discount_amount": 0, "service_fee": 57000, "total_amount": 1957000,
			"status": "paid", "payment_method": "qris", "payment_note": "QRIS Verified Instant",
			"payment_uploaded_at": paidAt, "confirmed_at": paidAt, "confirmed_by": "Raka Pratama",
			"created_at": paidAt, "updated_at": paidAt,
		})
		for i, pair := range [][]string{{"TIX-260104A", "SRKQR-VIP-9901A-READY", "Tasya Kamila Putri"}, {"TIX-260104B", "SRKQR-VIP-9901B-READY", "Rizky Alamsyah"}} {
			_ = db.Table("tickets").Insert(ctx, db.Values{
				"order_id": ord4ID, "event_id": ev1ID, "tier_id": tEv1VIP,
				"ticket_code": pair[0], "qr_token": pair[1],
				"holder_name": pair[2], "holder_email": "tasya@example.id",
				"status": "active", "created_at": paidAt, "updated_at": paidAt,
			})
			_ = i
		}
		_ = db.Table("invoices").Insert(ctx, db.Values{
			"invoice_number": "INV-260104", "order_id": ord4ID, "event_id": ev1ID,
			"title": "Pembelian 2x VIP Backstage & Lounge",
			"total_amount": 1957000, "paid_amount": 1957000, "status": "paid",
			"due_date": paidAt.Add(24 * time.Hour), "paid_at": paidAt, "created_at": paidAt, "updated_at": paidAt,
		})

		// Order 5: Pending payment (1x Early Bird Fest)
		ord5ID, _ := db.Table("orders").InsertGetID(ctx, db.Values{
			"order_code": "SRK-260105", "event_id": ev1ID, "promo_code": "",
			"buyer_name": "Kevin Sanjaya", "buyer_email": "kevin@example.id", "buyer_phone": "08177665544", "buyer_city": "Bekasi",
			"subtotal": 285000, "discount_amount": 0, "service_fee": 8550, "total_amount": 293550,
			"status": "pending_payment", "payment_method": "transfer_bank",
			"created_at": now.Add(-15 * time.Minute), "updated_at": now.Add(-15 * time.Minute),
		})
		_ = db.Table("tickets").Insert(ctx, db.Values{
			"order_id": ord5ID, "event_id": ev1ID, "tier_id": tEv1Early,
			"ticket_code": "TIX-260105A", "qr_token": "SRKQR-FEST-5510A-PEND",
			"holder_name": "Kevin Sanjaya", "holder_email": "kevin@example.id",
			"status": "pending", "created_at": now.Add(-15 * time.Minute), "updated_at": now.Add(-15 * time.Minute),
		})
		_ = db.Table("invoices").Insert(ctx, db.Values{
			"invoice_number": "INV-260105", "order_id": ord5ID, "event_id": ev1ID,
			"title": "Pembelian 1x Early Bird Festival",
			"total_amount": 293550, "paid_amount": 0, "status": "unpaid",
			"due_date": now.Add(23 * time.Hour), "created_at": now.Add(-15 * time.Minute), "updated_at": now.Add(-15 * time.Minute),
		})

		// 7. Expenses
		for _, ex := range []db.Values{
			{
				"event_id": ev1ID, "category": "produksi", "title": "Sewa Rigging Panggung & Line Array Sound",
				"vendor": "PT Gema Audio Pro", "amount": 1850000, "expense_date": now.Add(-48 * time.Hour),
				"notes": "DP termin 1 sound system & lighting", "created_at": now, "updated_at": now,
			},
			{
				"event_id": ev2ID, "category": "venue", "title": "Booking Slot & Keamanan Tennis Indoor Senayan",
				"vendor": "PPK GBK", "amount": 1200000, "expense_date": now.Add(-24 * time.Hour),
				"notes": "Biaya administrasi sewa arena", "created_at": now, "updated_at": now,
			},
		} {
			if err := db.Table("expenses").Insert(ctx, ex); err != nil {
				return err
			}
		}
	}

	// 8. Gallery Albums & Photos
	albumsCount, _ := db.Table("gallery_albums").Count(ctx)
	if albumsCount == 0 {
		al1, _ := db.Table("gallery_albums").InsertGetID(ctx, db.Values{
			"title": "Sorak Fest Jakarta 2025 — Aftermovie Stills", "slug": "sorak-fest-jakarta-2025",
			"event_name": "Sorak Fest Jakarta", "album_date": "November 2025",
			"description": "Energi ribuan penonton, tata cahaya panggung utama, dan kemeriahan zona festival sepanjang malam.",
			"cover_url": "/api/public/media/gallery/seed-festival-stage.jpg", "is_published": true, "sort_order": 1,
			"created_at": now, "updated_at": now,
		})
		for i, ph := range []struct{ title, cap, img string }{
			{"Ledakan Kembang Api & Laser Utama", "Momen encore di depan 12.000 penonton.", "/api/public/media/gallery/seed-festival-stage.jpg"},
			{"Gelombang Cahaya Penonton Stadion", "Antrean tertib gate QR dengan proses check-in 2 detik per orang.", "/api/public/media/gallery/seed-night-crowd.jpg"},
		} {
			_ = db.Table("gallery_photos").Insert(ctx, db.Values{
				"album_id": al1, "title": ph.title, "caption": ph.cap, "image_url": ph.img, "sort_order": i + 1, "created_at": now, "updated_at": now,
			})
		}

		al2, _ := db.Table("gallery_albums").InsertGetID(ctx, db.Values{
			"title": "Nusantara Tech Summit & Arena Orkestra", "slug": "tech-summit-and-orchestra",
			"event_name": "Nusantara Tech & Harmoni", "album_date": "Desember 2025",
			"description": "Dokumentasi konferensi teknologi skala nasional dan konser simfoni indoor bertiket tribun.",
			"cover_url": "/api/public/media/gallery/seed-tech-summit.jpg", "is_published": true, "sort_order": 2,
			"created_at": now, "updated_at": now,
		})
		for i, ph := range []struct{ title, cap, img string }{
			{"Keynote Stage & 2.000 Developer", "Registrasi barcode peserta berjalan tanpa antrean panjang.", "/api/public/media/gallery/seed-tech-summit.jpg"},
			{"Panggung Akustik Arena Indoor", "Penataan tribun VVIP & CAT-1 bernomor yang rapi.", "/api/public/media/gallery/seed-arena-night.jpg"},
			{"Instalasi Cahaya Ruang Pameran", "Pameran media baru di Jogja National Museum.", "/api/public/media/gallery/seed-art-light.jpg"},
		} {
			_ = db.Table("gallery_photos").Insert(ctx, db.Values{
				"album_id": al2, "title": ph.title, "caption": ph.cap, "image_url": ph.img, "sort_order": i + 1, "created_at": now, "updated_at": now,
			})
		}
	}

	// 9. Master Venue Layouts (Reusable Tribun / Kotak / Teater / Expo Presets)
	layoutsCount, _ := db.Table("venue_layouts").Count(ctx)
	if layoutsCount == 0 {
		presets := []db.Values{
			{
				"code":          "STD-TRIBUN",
				"name":          "Stadion & Tribun 3 Sisi + Kotak Front",
				"layout_type":   "stadium_tribune",
				"has_seat_map":  true,
				"seat_map_json": stageSeatMapJSON(),
				"description":   "Panggung utama, kotak VVIP depan panggung, Arena CAT-1, plus sayap Tribun Barat & Timur bernomor.",
				"created_at":    now,
				"updated_at":    now,
			},
			{
				"code":          "FEST-KOTAK",
				"name":          "Festival Outdoor Multi-Stage (Zona Kotak)",
				"layout_type":   "festival_blocks",
				"has_seat_map":  false,
				"seat_map_json": festivalBlocksJSON(),
				"description":   "2 Panggung festival dengan blok kotak Front Pit, VIP Lounge Deck, dan Festival Arena standing.",
				"created_at":    now,
				"updated_at":    now,
			},
			{
				"code":          "THT-ORKESTRA",
				"name":          "Teater & Orkestra Melengkung",
				"layout_type":   "theater_arc",
				"has_seat_map":  true,
				"seat_map_json": theaterArcJSON(),
				"description":   "Baris kursi orkestra bertingkat hingga tribun balkon melengkung menghadap panggung proscenium.",
				"created_at":    now,
				"updated_at":    now,
			},
			{
				"code":          "CONF-EXPO",
				"name":          "Conference Hall & Expo Pavilion",
				"layout_type":   "conference_hall",
				"has_seat_map":  false,
				"seat_map_json": conferenceHallJSON(),
				"description":   "Denah ruang keynote utama dan kotak pavilion pameran/komunitas.",
				"created_at":    now,
				"updated_at":    now,
			},
		}
		for _, p := range presets {
			_ = db.Table("venue_layouts").Insert(ctx, p)
		}
	}

	return nil
}

func copySeedMedia() error {
	destDir := filepath.Join("storage", "uploads", "gallery")
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	entries, err := fs.ReadDir(webdist.SeedMedia, "seedmedia")
	if err != nil {
		return nil
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		target := filepath.Join(destDir, entry.Name())
		if _, statErr := os.Stat(target); statErr == nil {
			continue
		}
		data, readErr := fs.ReadFile(webdist.SeedMedia, "seedmedia/"+entry.Name())
		if readErr != nil {
			continue
		}
		_ = os.WriteFile(target, data, 0o644)
	}
	return nil
}
