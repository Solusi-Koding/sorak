package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"

	"sorak/models"
)

type Services struct {
	Queue *WaitingRoom
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Queue: NewWaitingRoom(defaultQueueMaxActive(), 10*time.Minute, 45*time.Second),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func nextSequence(ctx context.Context, table, column, prefix string) (int, error) {
	type maxRow struct {
		MaxCode *string `db:"max_code"`
	}
	row, err := db.SelectOne[maxRow](ctx,
		fmt.Sprintf("SELECT MAX(%s) AS max_code FROM %s WHERE %s LIKE ?", column, table, column),
		prefix+"%",
	)
	if err != nil {
		return 0, err
	}
	if row.MaxCode == nil || *row.MaxCode == "" {
		return 1, nil
	}
	parts := strings.Split(*row.MaxCode, "-")
	last := parts[len(parts)-1]
	var n int
	if _, err := fmt.Sscanf(last, "%d", &n); err != nil {
		return 1, nil
	}
	return n + 1, nil
}

func GenerateDocNumber(ctx context.Context, table, column, prefix string, now time.Time) (string, error) {
	dayPrefix := fmt.Sprintf("%s-%s-", prefix, now.Format("20060102"))
	seq, err := nextSequence(ctx, table, column, dayPrefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%04d", dayPrefix, seq), nil
}

func randomHexUpper(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return strings.ToUpper(hex.EncodeToString(b))
}

type PromoCheckResult struct {
	Promo          *models.PromoCode `json:"promo"`
	DiscountAmount int64             `json:"discount_amount"`
	Message        string            `json:"message"`
}

func EvaluatePromo(ctx context.Context, code string, eventID int64, subtotal int64) (*PromoCheckResult, error) {
	clean := strings.ToUpper(strings.TrimSpace(code))
	if clean == "" {
		return nil, errors.New("kode promo tidak boleh kosong")
	}
	promo, err := db.Table("promo_codes").Where("code", "=", clean).First[models.PromoCode](ctx)
	if err != nil {
		return nil, errors.New("kode promo tidak ditemukan")
	}
	if !promo.IsActive {
		return nil, errors.New("kode promo sudah dinonaktifkan")
	}
	if promo.ValidUntil != nil && time.Now().After(*promo.ValidUntil) {
		return nil, errors.New("masa berlaku kode promo sudah habis")
	}
	if promo.EventID != nil && *promo.EventID > 0 && eventID > 0 && *promo.EventID != eventID {
		return nil, errors.New("kode promo tidak berlaku untuk event ini")
	}
	if promo.Quota > 0 && promo.UsedCount >= promo.Quota {
		return nil, errors.New("kuota penggunaan kode promo sudah habis")
	}
	if subtotal < promo.MinSubtotal {
		return nil, fmt.Errorf("minimal pembelian untuk promo ini adalah %s", formatIDRSimple(promo.MinSubtotal))
	}

	var discount int64
	if promo.DiscountType == "fixed" {
		discount = promo.DiscountValue
	} else {
		discount = (subtotal * promo.DiscountValue) / 100
		if promo.MaxDiscount > 0 && discount > promo.MaxDiscount {
			discount = promo.MaxDiscount
		}
	}
	if discount > subtotal {
		discount = subtotal
	}
	return &PromoCheckResult{
		Promo:          &promo,
		DiscountAmount: discount,
		Message:        fmt.Sprintf("Promo %s diterapkan (%s)", promo.Code, formatIDRSimple(discount)),
	}, nil
}

func formatIDRSimple(n int64) string {
	s := fmt.Sprintf("%d", n)
	var out []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, byte(c))
	}
	return "Rp " + string(out)
}

type OrderItemInput struct {
	TierID      int64    `json:"tier_id"`
	Quantity    int      `json:"quantity"`
	Seats       []string `json:"seats"`
	HolderNames []string `json:"holder_names"`
}

type CreateOrderInput struct {
	EventID       int64
	PromoCode     string
	BuyerName     string
	BuyerEmail    string
	BuyerPhone    string
	BuyerCity     string
	PaymentMethod string
	Notes         string
	Items         []OrderItemInput
	AdminVerified bool
	VerifiedBy    string
}

func GetOccupiedSeatsForEvent(ctx context.Context, eventID int64) ([]string, error) {
	type seatRow struct {
		SeatCode string `db:"seat_code"`
	}
	rows, err := db.Select[seatRow](ctx,
		`SELECT seat_code FROM tickets WHERE event_id = ? AND seat_code != '' AND status IN ('pending','active','checked_in')`,
		eventID,
	)
	if err != nil {
		return nil, err
	}
	seats := make([]string, 0, len(rows))
	for _, r := range rows {
		seats = append(seats, strings.ToUpper(strings.TrimSpace(r.SeatCode)))
	}
	return seats, nil
}

func (s *Services) CreateOrder(ctx context.Context, in CreateOrderInput) (*models.Order, error) {
	if strings.TrimSpace(in.BuyerName) == "" {
		return nil, errors.New("nama lengkap pembeli wajib diisi")
	}
	if strings.TrimSpace(in.BuyerEmail) == "" {
		return nil, errors.New("email pembeli wajib diisi untuk pengiriman e-ticket")
	}
	if strings.TrimSpace(in.BuyerPhone) == "" {
		return nil, errors.New("nomor WhatsApp/HP wajib diisi")
	}
	if len(in.Items) == 0 {
		return nil, errors.New("pilih minimal 1 kategori tiket")
	}

	payMethod := strings.ToLower(strings.TrimSpace(in.PaymentMethod))
	if payMethod == "" {
		payMethod = "transfer_bank"
	}

	now := time.Now()
	var createdOrder *models.Order

	err := db.Transaction(ctx, func(tx context.Context) error {
		ev, err := db.Table("events").Where("id", "=", in.EventID).First[models.Event](tx)
		if err != nil {
			return errors.New("event tidak ditemukan")
		}
		if ev.Status != "published" {
			return errors.New("penjualan tiket untuk event ini belum dibuka atau sudah ditutup")
		}

		setting, _ := db.Table("company_settings").First[models.CompanySetting](tx)
		orderPrefix := setting.OrderPrefix
		if orderPrefix == "" {
			orderPrefix = "SRK"
		}
		ticketPrefix := setting.TicketPrefix
		if ticketPrefix == "" {
			ticketPrefix = "TIX"
		}
		invPrefix := setting.InvoicePrefix
		if invPrefix == "" {
			invPrefix = "INV"
		}

		occupied, err := GetOccupiedSeatsForEvent(tx, ev.ID)
		if err != nil {
			return err
		}

		var subtotal int64
		totalQty := 0
		type resolvedTicket struct {
			tier       models.TicketTier
			holderName string
			seatCode   string
		}
		var ticketsToCreate []resolvedTicket
		var tierIncrements = map[int64]int{}
		seenSeats := make([]string, 0)

		for _, item := range in.Items {
			qty := item.Quantity
			if ev.HasSeatMap && len(item.Seats) > 0 {
				qty = len(item.Seats)
			}
			if qty <= 0 {
				continue
			}

			tier, err := db.Table("ticket_tiers").Where("id", "=", item.TierID).Where("event_id", "=", ev.ID).First[models.TicketTier](tx)
			if err != nil {
				return errors.New("kategori tiket tidak valid untuk event ini")
			}
			if tier.MaxPerOrder > 0 && qty > tier.MaxPerOrder {
				return fmt.Errorf("maksimal pembelian untuk %s adalah %d tiket per transaksi", tier.Name, tier.MaxPerOrder)
			}

			avail := tier.Quota - (tier.SoldCount + tierIncrements[tier.ID])
			if qty > avail {
				return fmt.Errorf("kuota kategori %s tersisa %d tiket", tier.Name, max(0, avail))
			}
			tierIncrements[tier.ID] += qty
			totalQty += qty
			subtotal += tier.Price * int64(qty)

			if ev.HasSeatMap && (strings.TrimSpace(tier.SeatPrefix) != "" || len(item.Seats) > 0) {
				if len(item.Seats) != qty {
					return fmt.Errorf("event ini menggunakan kursi bernomor; pilih %d kursi untuk kategori %s", qty, tier.Name)
				}
				for idx, rawSeat := range item.Seats {
					seat := strings.ToUpper(strings.TrimSpace(rawSeat))
					if seat == "" {
						return errors.New("kode kursi tidak boleh kosong")
					}
					if tier.SeatPrefix != "" && !strings.HasPrefix(seat, strings.ToUpper(tier.SeatPrefix)) {
						return fmt.Errorf("kursi %s tidak termasuk kategori %s", seat, tier.Name)
					}
					if slices.Contains(occupied, seat) || slices.Contains(seenSeats, seat) {
						return fmt.Errorf("kursi %s baru saja dipesan orang lain, silakan pilih kursi lain", seat)
					}
					seenSeats = append(seenSeats, seat)

					holder := strings.TrimSpace(in.BuyerName)
					if idx < len(item.HolderNames) && strings.TrimSpace(item.HolderNames[idx]) != "" {
						holder = strings.TrimSpace(item.HolderNames[idx])
					}
					ticketsToCreate = append(ticketsToCreate, resolvedTicket{
						tier:       tier,
						holderName: holder,
						seatCode:   seat,
					})
				}
			} else {
				for idx := 0; idx < qty; idx++ {
					holder := strings.TrimSpace(in.BuyerName)
					if idx < len(item.HolderNames) && strings.TrimSpace(item.HolderNames[idx]) != "" {
						holder = strings.TrimSpace(item.HolderNames[idx])
					}
					ticketsToCreate = append(ticketsToCreate, resolvedTicket{
						tier:       tier,
						holderName: holder,
					})
				}
			}
		}

		if totalQty == 0 {
			return errors.New("jumlah tiket minimal 1")
		}

		var discount int64
		appliedPromo := ""
		if strings.TrimSpace(in.PromoCode) != "" {
			res, promoErr := EvaluatePromo(tx, in.PromoCode, ev.ID, subtotal)
			if promoErr != nil {
				return promoErr
			}
			discount = res.DiscountAmount
			appliedPromo = res.Promo.Code
			if _, err := db.Table("promo_codes").Where("id", "=", res.Promo.ID).Update(tx, db.Values{
				"used_count": res.Promo.UsedCount + 1,
				"updated_at": now,
			}); err != nil {
				return err
			}
		}

		afterDiscount := max(int64(0), subtotal-discount)
		var serviceFee int64
		if afterDiscount > 0 && setting.ServiceFeePercent > 0 {
			serviceFee = (afterDiscount * int64(setting.ServiceFeePercent)) / 100
		}
		totalAmount := afterDiscount + serviceFee

		orderCode, err := GenerateDocNumber(tx, "orders", "order_code", orderPrefix, now)
		if err != nil {
			return err
		}

		orderStatus := "pending_payment"
		ticketStatus := "pending"
		var confirmedAt *time.Time
		confirmedBy := ""
		invoiceStatus := "unpaid"
		var paidAmount int64
		var paidAt *time.Time

		isFreePass := totalAmount == 0 && setting.AutoApproveFree
		if isFreePass || in.AdminVerified {
			orderStatus = "paid"
			ticketStatus = "active"
			confirmedAt = &now
			if in.VerifiedBy != "" {
				confirmedBy = in.VerifiedBy
			} else if isFreePass {
				confirmedBy = "Sistem Otomatis (Tiket Gratis)"
			}
			invoiceStatus = "paid"
			paidAmount = totalAmount
			paidAt = &now
			if isFreePass && payMethod == "transfer_bank" {
				payMethod = "free_pass"
			}
		}

		orderID, err := db.Table("orders").InsertGetID(tx, db.Values{
			"order_code":      orderCode,
			"event_id":        ev.ID,
			"promo_code":      appliedPromo,
			"buyer_name":      strings.TrimSpace(in.BuyerName),
			"buyer_email":     strings.TrimSpace(in.BuyerEmail),
			"buyer_phone":     strings.TrimSpace(in.BuyerPhone),
			"buyer_city":      strings.TrimSpace(in.BuyerCity),
			"subtotal":        subtotal,
			"discount_amount": discount,
			"service_fee":     serviceFee,
			"total_amount":    totalAmount,
			"status":          orderStatus,
			"payment_method":  payMethod,
			"confirmed_at":    confirmedAt,
			"confirmed_by":    confirmedBy,
			"notes":           strings.TrimSpace(in.Notes),
			"created_at":      now,
			"updated_at":      now,
		})
		if err != nil {
			return err
		}

		for tierID, inc := range tierIncrements {
			t, _ := db.Table("ticket_tiers").Where("id", "=", tierID).First[models.TicketTier](tx)
			if _, err := db.Table("ticket_tiers").Where("id", "=", tierID).Update(tx, db.Values{
				"sold_count": t.SoldCount + inc,
				"updated_at": now,
			}); err != nil {
				return err
			}
		}

		for idx, item := range ticketsToCreate {
			tCode := fmt.Sprintf("%s-%s-%02d-%s", ticketPrefix, strings.TrimPrefix(orderCode, orderPrefix+"-"), idx+1, randomHexUpper(2))
			qrToken := fmt.Sprintf("SRKQR-%s-%s", randomHexUpper(4), randomHexUpper(3))
			if err := db.Table("tickets").Insert(tx, db.Values{
				"order_id":     orderID,
				"event_id":     ev.ID,
				"tier_id":      item.tier.ID,
				"ticket_code":  tCode,
				"qr_token":     qrToken,
				"holder_name":  item.holderName,
				"holder_email": strings.TrimSpace(in.BuyerEmail),
				"seat_code":    item.seatCode,
				"status":       ticketStatus,
				"created_at":   now,
				"updated_at":   now,
			}); err != nil {
				return err
			}
		}

		invNum, err := GenerateDocNumber(tx, "invoices", "invoice_number", invPrefix, now)
		if err != nil {
			return err
		}
		due := now.Add(24 * time.Hour)
		if err := db.Table("invoices").Insert(tx, db.Values{
			"invoice_number": invNum,
			"order_id":       orderID,
			"event_id":       ev.ID,
			"title":          fmt.Sprintf("Pembelian %d Tiket — %s", totalQty, ev.Title),
			"total_amount":   totalAmount,
			"paid_amount":    paidAmount,
			"status":         invoiceStatus,
			"due_date":       &due,
			"paid_at":        paidAt,
			"created_at":     now,
			"updated_at":     now,
		}); err != nil {
			return err
		}

		ord, err := s.LoadOrderDetail(tx, orderID)
		if err != nil {
			return err
		}
		createdOrder = ord
		return nil
	})

	if err != nil {
		return nil, err
	}
	return createdOrder, nil
}

func (s *Services) ConfirmOrderPayment(ctx context.Context, orderID int64, adminName, note string) (*models.Order, error) {
	now := time.Now()
	var updated *models.Order

	err := db.Transaction(ctx, func(tx context.Context) error {
		ord, err := db.Table("orders").Where("id", "=", orderID).First[models.Order](tx)
		if err != nil {
			return errors.New("pesanan tidak ditemukan")
		}
		if ord.Status == "cancelled" {
			return errors.New("pesanan sudah dibatalkan dan tidak dapat dikonfirmasi")
		}

		updateVals := db.Values{
			"status":       "paid",
			"confirmed_at": now,
			"confirmed_by": adminName,
			"updated_at":   now,
		}
		if strings.TrimSpace(note) != "" {
			updateVals["payment_note"] = strings.TrimSpace(note)
		}
		if _, err := db.Table("orders").Where("id", "=", ord.ID).Update(tx, updateVals); err != nil {
			return err
		}
		if _, err := db.Table("tickets").Where("order_id", "=", ord.ID).Where("status", "=", "pending").Update(tx, db.Values{
			"status":     "active",
			"updated_at": now,
		}); err != nil {
			return err
		}
		if _, err := db.Table("invoices").Where("order_id", "=", ord.ID).Update(tx, db.Values{
			"status":      "paid",
			"paid_amount": ord.TotalAmount,
			"paid_at":     now,
			"updated_at":  now,
		}); err != nil {
			return err
		}

		loaded, err := s.LoadOrderDetail(tx, ord.ID)
		if err != nil {
			return err
		}
		updated = loaded
		return nil
	})

	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *Services) CancelOrder(ctx context.Context, orderID int64, reason string) (*models.Order, error) {
	now := time.Now()
	var updated *models.Order

	err := db.Transaction(ctx, func(tx context.Context) error {
		ord, err := db.Table("orders").Where("id", "=", orderID).First[models.Order](tx)
		if err != nil {
			return errors.New("pesanan tidak ditemukan")
		}
		if ord.Status == "cancelled" {
			return errors.New("pesanan sudah dibatalkan sebelumnya")
		}

		tickets, err := db.Table("tickets").Where("order_id", "=", ord.ID).Get[models.Ticket](tx)
		if err != nil {
			return err
		}
		for _, t := range tickets {
			if t.Status == "checked_in" {
				return errors.New("tiket dalam pesanan ini sudah melakukan check-in di gate dan tidak dapat dibatalkan")
			}
		}

		// Restore sold_count per tier
		tierCounts := map[int64]int{}
		for _, t := range tickets {
			if t.Status != "cancelled" {
				tierCounts[t.TierID]++
			}
		}
		for tierID, cnt := range tierCounts {
			tier, tierErr := db.Table("ticket_tiers").Where("id", "=", tierID).First[models.TicketTier](tx)
			if tierErr == nil {
				_, _ = db.Table("ticket_tiers").Where("id", "=", tierID).Update(tx, db.Values{
					"sold_count": max(0, tier.SoldCount-cnt),
					"updated_at": now,
				})
			}
		}

		if ord.PromoCode != "" {
			if p, pErr := db.Table("promo_codes").Where("code", "=", ord.PromoCode).First[models.PromoCode](tx); pErr == nil {
				_, _ = db.Table("promo_codes").Where("id", "=", p.ID).Update(tx, db.Values{
					"used_count": max(0, p.UsedCount-1),
					"updated_at": now,
				})
			}
		}

		vals := db.Values{"status": "cancelled", "updated_at": now}
		if strings.TrimSpace(reason) != "" {
			vals["notes"] = strings.TrimSpace(reason)
		}
		if _, err := db.Table("orders").Where("id", "=", ord.ID).Update(tx, vals); err != nil {
			return err
		}
		if _, err := db.Table("tickets").Where("order_id", "=", ord.ID).Update(tx, db.Values{
			"status":     "cancelled",
			"updated_at": now,
		}); err != nil {
			return err
		}
		_, _ = db.Table("invoices").Where("order_id", "=", ord.ID).Update(tx, db.Values{
			"status":     "void",
			"updated_at": now,
		})

		loaded, err := s.LoadOrderDetail(tx, ord.ID)
		if err != nil {
			return err
		}
		updated = loaded
		return nil
	})

	if err != nil {
		return nil, err
	}
	return updated, nil
}

type GateScanResponse struct {
	Result  string         `json:"result"` // valid | already_checked_in | unpaid | wrong_event | cancelled | invalid
	Message string         `json:"message"`
	Ticket  *models.Ticket `json:"ticket,omitempty"`
	Order   *models.Order  `json:"order,omitempty"`
	Event   *models.Event  `json:"event,omitempty"`
	ScanLog *models.GateScanLog `json:"scan_log,omitempty"`
}

// ScanTicketAtGate performs strict anti double-scan validation at the chosen physical gate.
func (s *Services) ScanTicketAtGate(ctx context.Context, rawCode, gateName string, eventFilterID int64, scannerName string) (*GateScanResponse, int) {
	code := strings.ToUpper(strings.TrimSpace(rawCode))
	gate := strings.TrimSpace(gateName)
	if gate == "" {
		gate = "Gate Utama A"
	}
	if scannerName == "" {
		scannerName = "Petugas Gate"
	}
	now := time.Now()

	if code == "" {
		return &GateScanResponse{
			Result:  "invalid",
			Message: "Kode tiket atau token QR kosong.",
		}, 400
	}

	// Support QR payloads that might contain URL or JSON or clean token
	if strings.Contains(code, "/") {
		parts := strings.Split(code, "/")
		code = strings.TrimSpace(parts[len(parts)-1])
	}

	ticket, err := db.SelectOne[models.Ticket](ctx,
		`SELECT * FROM tickets WHERE UPPER(qr_token) = ? OR UPPER(ticket_code) = ? LIMIT 1`,
		code, code,
	)
	if err != nil {
		var evPtr *int64
		if eventFilterID > 0 {
			evPtr = &eventFilterID
		}
		logID, _ := db.Table("gate_scan_logs").InsertGetID(ctx, db.Values{
			"event_id":     evPtr,
			"ticket_id":    nil,
			"scanned_code": code,
			"gate_name":    gate,
			"scanner_name": scannerName,
			"result":       "invalid",
			"message":      "Kode tiket atau token QR tidak terdaftar di sistem.",
			"scanned_at":   now,
		})
		logRow, _ := db.Table("gate_scan_logs").Where("id", "=", logID).First[models.GateScanLog](ctx)
		return &GateScanResponse{
			Result:  "invalid",
			Message: "Tiket tidak terdaftar! Pastikan QR berasal dari SorakLive.",
			ScanLog: &logRow,
		}, 404
	}

	ev, _ := db.Table("events").Where("id", "=", ticket.EventID).First[models.Event](ctx)
	ord, _ := db.Table("orders").Where("id", "=", ticket.OrderID).First[models.Order](ctx)
	tier, _ := db.Table("ticket_tiers").Where("id", "=", ticket.TierID).First[models.TicketTier](ctx)
	ticket.TierName = tier.Name
	ticket.TierCode = tier.Code
	ticket.BadgeColor = tier.BadgeColor
	ticket.OrderCode = ord.OrderCode
	ticket.OrderStatus = ord.Status
	ticket.EventTitle = ev.Title

	recordLog := func(res, msg string) *models.GateScanLog {
		evID := ticket.EventID
		tID := ticket.ID
		id, _ := db.Table("gate_scan_logs").InsertGetID(ctx, db.Values{
			"event_id":     &evID,
			"ticket_id":    &tID,
			"scanned_code": code,
			"gate_name":    gate,
			"scanner_name": scannerName,
			"result":       res,
			"message":      msg,
			"scanned_at":   now,
		})
		row, _ := db.Table("gate_scan_logs").Where("id", "=", id).First[models.GateScanLog](ctx)
		row.EventTitle = ev.Title
		row.TicketCode = ticket.TicketCode
		row.HolderName = ticket.HolderName
		row.TierName = tier.Name
		return &row
	}

	if eventFilterID > 0 && ticket.EventID != eventFilterID {
		msg := fmt.Sprintf("Salah event! Tiket ini untuk event \"%s\".", ev.Title)
		l := recordLog("wrong_event", msg)
		return &GateScanResponse{Result: "wrong_event", Message: msg, Ticket: &ticket, Order: &ord, Event: &ev, ScanLog: l}, 409
	}

	if ticket.Status == "cancelled" || ord.Status == "cancelled" {
		msg := "Tiket sudah dibatalkan / tidak berlaku lagi."
		l := recordLog("cancelled", msg)
		return &GateScanResponse{Result: "cancelled", Message: msg, Ticket: &ticket, Order: &ord, Event: &ev, ScanLog: l}, 409
	}

	if ord.Status != "paid" || ticket.Status == "pending" {
		msg := fmt.Sprintf("Pembayaran pesanan %s belum dikonfirmasi lunas (status: %s).", ord.OrderCode, ord.Status)
		l := recordLog("unpaid", msg)
		return &GateScanResponse{Result: "unpaid", Message: msg, Ticket: &ticket, Order: &ord, Event: &ev, ScanLog: l}, 402
	}

	// Atomic anti double-check-in update
	affected, updErr := db.Table("tickets").
		Where("id", "=", ticket.ID).
		Where("status", "=", "active").
		WhereNull("checked_in_at").
		Update(ctx, db.Values{
			"status":          "checked_in",
			"checked_in_at":   now,
			"checked_in_gate": gate,
			"checked_in_by":   scannerName,
			"updated_at":      now,
		})
	if updErr != nil {
		return &GateScanResponse{Result: "invalid", Message: updErr.Error()}, 500
	}

	if affected == 0 {
		fresh, _ := db.Table("tickets").Where("id", "=", ticket.ID).First[models.Ticket](ctx)
		fresh.TierName = tier.Name
		fresh.TierCode = tier.Code
		fresh.BadgeColor = tier.BadgeColor
		fresh.OrderCode = ord.OrderCode
		fresh.OrderStatus = ord.Status
		fresh.EventTitle = ev.Title
		when := "sebelumnya"
		if fresh.CheckedInAt != nil {
			when = fresh.CheckedInAt.Format("15:04:05 WIB (02 Jan)")
		}
		prevGate := fresh.CheckedInGate
		if prevGate == "" {
			prevGate = "Gate"
		}
		msg := fmt.Sprintf("TOLAK DOUBLE-SCAN! Tiket %s atas nama %s sudah masuk via %s pada %s.", fresh.TicketCode, fresh.HolderName, prevGate, when)
		l := recordLog("already_checked_in", msg)
		return &GateScanResponse{
			Result:  "already_checked_in",
			Message: msg,
			Ticket:  &fresh,
			Order:   &ord,
			Event:   &ev,
			ScanLog: l,
		}, 409
	}

	fresh, _ := db.Table("tickets").Where("id", "=", ticket.ID).First[models.Ticket](ctx)
	fresh.TierName = tier.Name
	fresh.TierCode = tier.Code
	fresh.BadgeColor = tier.BadgeColor
	fresh.OrderCode = ord.OrderCode
	fresh.OrderStatus = ord.Status
	fresh.EventTitle = ev.Title

	msg := fmt.Sprintf("VALID — Selamat datang %s (%s) di %s!", fresh.HolderName, tier.Name, gate)
	l := recordLog("valid", msg)
	return &GateScanResponse{
		Result:  "valid",
		Message: msg,
		Ticket:  &fresh,
		Order:   &ord,
		Event:   &ev,
		ScanLog: l,
	}, 200
}

func (s *Services) EnrichEvents(ctx context.Context, events []models.Event, includeOccupied bool) ([]models.Event, error) {
	if len(events) == 0 {
		return events, nil
	}
	venues, _ := db.Table("venues").Get[models.Venue](ctx)
	venueMap := make(map[int64]models.Venue, len(venues))
	for _, v := range venues {
		venueMap[v.ID] = v
	}

	tiers, _ := db.Table("ticket_tiers").OrderBy("sort_order").OrderBy("id").Get[models.TicketTier](ctx)
	tiersByEvent := make(map[int64][]models.TicketTier)
	for _, t := range tiers {
		t.Remaining = max(0, t.Quota-t.SoldCount)
		tiersByEvent[t.EventID] = append(tiersByEvent[t.EventID], t)
	}

	type checkCountRow struct {
		EventID int64 `db:"event_id"`
		Total   int   `db:"total"`
	}
	checkedRows, _ := db.Select[checkCountRow](ctx,
		`SELECT event_id, COUNT(*) AS total FROM tickets WHERE status = 'checked_in' GROUP BY event_id`,
	)
	checkedMap := make(map[int64]int)
	for _, r := range checkedRows {
		checkedMap[r.EventID] = r.Total
	}

	for i := range events {
		if v, ok := venueMap[events[i].VenueID]; ok {
			vCopy := v
			events[i].Venue = &vCopy
			events[i].VenueName = v.Name
			events[i].VenueCity = v.City
			events[i].VenueAddress = v.Address
		}
		evTiers := tiersByEvent[events[i].ID]
		events[i].Tiers = evTiers
		var minPrice int64
		for idx, t := range evTiers {
			events[i].TotalQuota += t.Quota
			events[i].TotalSold += t.SoldCount
			if idx == 0 || t.Price < minPrice {
				minPrice = t.Price
			}
		}
		events[i].MinPrice = minPrice
		events[i].CheckedIn = checkedMap[events[i].ID]
		if s != nil && s.Queue != nil {
			demoEnabled := strings.EqualFold(strings.TrimSpace(os.Getenv("DEMO_RESET")), "true")
			qi := s.Queue.Info(events[i].ID, events[i].IsFeatured, demoEnabled)
			events[i].QueueInfo = &qi
		}
		if includeOccupied && events[i].HasSeatMap {
			occ, _ := GetOccupiedSeatsForEvent(ctx, events[i].ID)
			events[i].OccupiedSeats = occ
		}
	}
	return events, nil
}

func (s *Services) LoadOrderDetail(ctx context.Context, orderID int64) (*models.Order, error) {
	ord, err := db.Table("orders").Where("id", "=", orderID).First[models.Order](ctx)
	if err != nil {
		return nil, err
	}
	return s.hydrateOrder(ctx, ord)
}

func (s *Services) LoadOrderByCode(ctx context.Context, code string) (*models.Order, error) {
	clean := strings.ToUpper(strings.TrimSpace(code))
	ord, err := db.Table("orders").Where("order_code", "=", clean).First[models.Order](ctx)
	if err != nil {
		return nil, err
	}
	return s.hydrateOrder(ctx, ord)
}

func (s *Services) hydrateOrder(ctx context.Context, ord models.Order) (*models.Order, error) {
	ev, evErr := db.Table("events").Where("id", "=", ord.EventID).First[models.Event](ctx)
	if evErr == nil {
		ord.EventTitle = ev.Title
		ord.EventSlug = ev.Slug
		ord.EventStartAt = &ev.StartAt
		if v, vErr := db.Table("venues").Where("id", "=", ev.VenueID).First[models.Venue](ctx); vErr == nil {
			ord.VenueName = v.Name + ", " + v.City
		}
	}
	tiers, _ := db.Table("ticket_tiers").Where("event_id", "=", ord.EventID).Get[models.TicketTier](ctx)
	tierMap := make(map[int64]models.TicketTier, len(tiers))
	for _, t := range tiers {
		tierMap[t.ID] = t
	}
	tickets, _ := db.Table("tickets").Where("order_id", "=", ord.ID).OrderBy("id").Get[models.Ticket](ctx)
	for i := range tickets {
		if t, ok := tierMap[tickets[i].TierID]; ok {
			tickets[i].TierName = t.Name
			tickets[i].TierCode = t.Code
			tickets[i].BadgeColor = t.BadgeColor
			tickets[i].TierPrice = t.Price
		}
		tickets[i].OrderCode = ord.OrderCode
		tickets[i].OrderStatus = ord.Status
		tickets[i].EventTitle = ord.EventTitle
	}
	ord.Tickets = tickets
	ord.TicketCount = len(tickets)

	if inv, invErr := db.Table("invoices").Where("order_id", "=", ord.ID).First[models.Invoice](ctx); invErr == nil {
		ord.Invoice = &inv
	}
	return &ord, nil
}
