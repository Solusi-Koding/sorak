package services

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/boombuler/barcode/qr"
	"github.com/go-pdf/fpdf"
	"github.com/go-pdf/fpdf/contrib/barcode"

	"sorak/models"
)

func formatIDRPDF(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	var out []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, byte(c))
	}
	if neg {
		return "-Rp " + string(out)
	}
	return "Rp " + string(out)
}

func sanitizePDFText(s string) string {
	replacer := strings.NewReplacer(
		"\u2013", "-",
		"\u2014", "-",
		"\u2192", "->",
		"\u00d7", "x",
		"\u2022", "|",
		"\u2018", "'",
		"\u2019", "'",
		"\u201c", "\"",
		"\u201d", "\"",
		"\u00a0", " ",
		"\u2605", "*",
	)
	replaced := replacer.Replace(strings.TrimSpace(s))
	var b strings.Builder
	b.Grow(len(replaced))
	for _, r := range replaced {
		if r >= 32 && r <= 126 {
			b.WriteRune(r)
		} else if r == '\n' || r == '\r' || r == '\t' {
			b.WriteRune(' ')
		}
	}
	return strings.TrimSpace(b.String())
}

func safeStr(s, fallback string) string {
	s = sanitizePDFText(s)
	if s == "" {
		return sanitizePDFText(fallback)
	}
	return s
}

func truncateRunes(s string, maxLen int) string {
	r := []rune(sanitizePDFText(s))
	if len(r) <= maxLen {
		return string(r)
	}
	if maxLen <= 3 {
		return string(r[:maxLen])
	}
	return string(r[:maxLen-3]) + "..."
}

func pdfBytes(pdf *fpdf.Fpdf) ([]byte, error) {
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// drawBrandLogoPDF renders custom raster logo or SorakLive geometric vector ticket+soundwave emblem when LogoInDocs is enabled.
func drawBrandLogoPDF(pdf *fpdf.Fpdf, company models.CompanySetting, x, y, size float64) float64 {
	if !company.LogoInDocs {
		return 0
	}
	if strings.TrimSpace(company.LogoURL) != "" {
		filename := filepath.Base(company.LogoURL)
		if filename != "" && filename != "." && filename != ".." {
			imgPath := filepath.Join("storage", "uploads", "brand", filename)
			if raw, err := os.ReadFile(imgPath); err == nil {
				ext := strings.ToLower(filepath.Ext(filename))
				imgType := ""
				switch ext {
				case ".png":
					imgType = "PNG"
				case ".jpg", ".jpeg":
					imgType = "JPG"
				case ".gif":
					imgType = "GIF"
				}
				if imgType != "" {
					if cfg, _, decErr := image.DecodeConfig(bytes.NewReader(raw)); decErr == nil && cfg.Width > 0 && cfg.Height > 0 {
						alias := fmt.Sprintf("brand_logo_%d", len(raw))
						pdf.RegisterImageOptionsReader(alias, fpdf.ImageOptions{ImageType: imgType, ReadDpi: true}, bytes.NewReader(raw))
						if pdf.Ok() {
							ratio := float64(cfg.Width) / float64(cfg.Height)
							drawW := size
							drawH := size
							if ratio > 1.2 {
								drawW = min(size*2.2, size*ratio)
								drawH = drawW / ratio
							} else if ratio < 0.85 {
								drawH = size
								drawW = size * ratio
							}
							pdf.ImageOptions(alias, x, y+(size-drawH)/2, drawW, drawH, false, fpdf.ImageOptions{ImageType: imgType}, 0, "")
							return drawW
						}
					}
				}
			}
		}
	}

	// Default SorakLive geometric stubbed ticket + stage soundwave emblem
	pdf.SetFillColor(15, 17, 21) // Obsidian
	pdf.RoundedRect(x, y, size, size, size*0.24, "1234", "F")
	// Coral stage spark
	pdf.SetFillColor(255, 77, 45)
	pdf.RoundedRect(x+size*0.18, y+size*0.22, size*0.64, size*0.56, size*0.12, "1234", "F")
	// Acid lime soundwave bars inside
	pdf.SetFillColor(200, 246, 94)
	barW := size * 0.09
	pdf.Rect(x+size*0.30, y+size*0.42, barW, size*0.24, "F")
	pdf.Rect(x+size*0.455, y+size*0.30, barW, size*0.40, "F")
	pdf.Rect(x+size*0.61, y+size*0.38, barW, size*0.28, "F")
	return size
}

func drawPDFHeader(pdf *fpdf.Fpdf, company models.CompanySetting, docLabel, docCode string) {
	pdf.SetFillColor(15, 17, 21)
	pdf.Rect(0, 0, 210, 32, "F")
	// Coral top rule
	pdf.SetFillColor(255, 77, 45)
	pdf.Rect(0, 0, 210, 3.5, "F")

	logoW := drawBrandLogoPDF(pdf, company, 14, 7.5, 14)
	textX := 14.0
	if logoW > 0 {
		textX += logoW + 4.5
	}

	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 15)
	pdf.SetXY(textX, 8)
	pdf.CellFormat(100, 7, safeStr(company.CompanyName, "SorakLive"), "", 0, "L", false, 0, "")

	pdf.SetTextColor(200, 246, 94) // Acid lime
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(textX, 15.5)
	pdf.CellFormat(110, 5, truncateRunes(safeStr(company.Tagline, "Event Ticketing & Gate Platform"), 65), "", 0, "L", false, 0, "")

	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 11)
	pdf.SetXY(120, 8)
	pdf.CellFormat(76, 6, safeStr(docLabel, "DOKUMEN"), "", 0, "R", false, 0, "")
	pdf.SetTextColor(255, 160, 140)
	pdf.SetFont("Courier", "B", 10)
	pdf.SetXY(120, 15)
	pdf.CellFormat(76, 6, safeStr(docCode, ""), "", 0, "R", false, 0, "")
}

func BuildOrderInvoicePDF(company models.CompanySetting, ord models.Order, ev models.Event) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(true, 16)
	pdf.AddPage()

	invNum := ord.OrderCode
	if ord.Invoice != nil && ord.Invoice.InvoiceNumber != "" {
		invNum = ord.Invoice.InvoiceNumber
	}
	drawPDFHeader(pdf, company, "INVOICE PESANAN TIKET", invNum)

	pdf.SetY(40)
	pdf.SetTextColor(15, 17, 21)

	// Buyer & Event summary box
	pdf.SetFillColor(250, 248, 244)
	pdf.SetDrawColor(224, 218, 208)
	pdf.RoundedRect(14, 38, 182, 34, 3, "1234", "FD")

	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetTextColor(100, 100, 110)
	pdf.SetXY(19, 41)
	pdf.CellFormat(85, 4, "PEMBELI & KONTAK", "", 0, "L", false, 0, "")
	pdf.SetXY(110, 41)
	pdf.CellFormat(80, 4, "EVENT & STATUS PEMBAYARAN", "", 0, "L", false, 0, "")

	pdf.SetTextColor(15, 17, 21)
	pdf.SetFont("Helvetica", "B", 11)
	pdf.SetXY(19, 46)
	pdf.CellFormat(85, 5.5, truncateRunes(ord.BuyerName, 36), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetXY(19, 52.5)
	pdf.CellFormat(85, 4.5, safeStr(ord.BuyerEmail, "-"), "", 0, "L", false, 0, "")
	pdf.SetXY(19, 57.5)
	pdf.CellFormat(85, 4.5, fmt.Sprintf("Telp: %s | Kota: %s", safeStr(ord.BuyerPhone, "-"), safeStr(ord.BuyerCity, "-")), "", 0, "L", false, 0, "")
	pdf.SetXY(19, 63)
	pdf.SetFont("Courier", "B", 8.5)
	pdf.CellFormat(85, 4.5, "Booking: "+safeStr(ord.OrderCode, "-"), "", 0, "L", false, 0, "")

	pdf.SetFont("Helvetica", "B", 10.5)
	pdf.SetXY(110, 46)
	pdf.CellFormat(82, 5.5, truncateRunes(ev.Title, 38), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetXY(110, 52.5)
	pdf.CellFormat(82, 4.5, "Jadwal: "+ev.StartAt.Format("02 Jan 2006 15:04 WIB"), "", 0, "L", false, 0, "")
	pdf.SetXY(110, 57.5)
	pdf.CellFormat(82, 4.5, "Venue: "+truncateRunes(ord.VenueName, 34), "", 0, "L", false, 0, "")

	statusLabel := strings.ToUpper(strings.ReplaceAll(ord.Status, "_", " "))
	if ord.Status == "paid" {
		pdf.SetTextColor(22, 128, 60)
	} else {
		pdf.SetTextColor(255, 77, 45)
	}
	pdf.SetFont("Helvetica", "B", 9.5)
	pdf.SetXY(110, 63)
	pdf.CellFormat(82, 5, "STATUS: "+statusLabel, "", 0, "L", false, 0, "")

	// Tickets Table
	pdf.SetY(78)
	pdf.SetFillColor(15, 17, 21)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 8.5)
	pdf.SetX(14)
	pdf.CellFormat(10, 8, "NO", "", 0, "C", true, 0, "")
	pdf.CellFormat(40, 8, "KODE TIKET", "", 0, "L", true, 0, "")
	pdf.CellFormat(46, 8, "PEMEGANG TIKET", "", 0, "L", true, 0, "")
	pdf.CellFormat(44, 8, "KATEGORI / TIER", "", 0, "L", true, 0, "")
	pdf.CellFormat(16, 8, "KURSI", "", 0, "C", true, 0, "")
	pdf.CellFormat(26, 8, "HARGA", "", 1, "R", true, 0, "")

	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetTextColor(15, 17, 21)
	for i, t := range ord.Tickets {
		if i%2 == 1 {
			pdf.SetFillColor(248, 246, 241)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}
		seat := safeStr(t.SeatCode, "FREE")
		pdf.SetX(14)
		pdf.CellFormat(10, 7.5, fmt.Sprintf("%d", i+1), "B", 0, "C", true, 0, "")
		pdf.SetFont("Courier", "B", 8)
		pdf.CellFormat(40, 7.5, safeStr(t.TicketCode, "-"), "B", 0, "L", true, 0, "")
		pdf.SetFont("Helvetica", "", 8.5)
		pdf.CellFormat(46, 7.5, truncateRunes(t.HolderName, 23), "B", 0, "L", true, 0, "")
		pdf.CellFormat(44, 7.5, truncateRunes(t.TierName, 22), "B", 0, "L", true, 0, "")
		pdf.CellFormat(16, 7.5, seat, "B", 0, "C", true, 0, "")
		pdf.CellFormat(26, 7.5, formatIDRPDF(t.TierPrice), "B", 1, "R", true, 0, "")
	}

	// Totals
	y := pdf.GetY() + 6
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetXY(118, y)
	pdf.CellFormat(42, 6, "Subtotal Tiket", "", 0, "L", false, 0, "")
	pdf.CellFormat(36, 6, formatIDRPDF(ord.Subtotal), "", 1, "R", false, 0, "")

	if ord.DiscountAmount > 0 {
		pdf.SetX(118)
		pdf.SetTextColor(22, 128, 60)
		pdf.CellFormat(42, 6, "Promo "+safeStr(ord.PromoCode, ""), "", 0, "L", false, 0, "")
		pdf.CellFormat(36, 6, "-"+formatIDRPDF(ord.DiscountAmount), "", 1, "R", false, 0, "")
		pdf.SetTextColor(15, 17, 21)
	}

	pdf.SetX(118)
	pdf.CellFormat(42, 6, "Biaya Layanan", "", 0, "L", false, 0, "")
	pdf.CellFormat(36, 6, formatIDRPDF(ord.ServiceFee), "", 1, "R", false, 0, "")

	pdf.SetX(118)
	pdf.SetFillColor(15, 17, 21)
	pdf.SetTextColor(200, 246, 94)
	pdf.SetFont("Helvetica", "B", 10.5)
	pdf.CellFormat(42, 9, " TOTAL TAGIHAN", "", 0, "L", true, 0, "")
	pdf.CellFormat(36, 9, formatIDRPDF(ord.TotalAmount)+" ", "", 1, "R", true, 0, "")

	// Payment instructions box
	if ord.Status != "paid" {
		pdf.SetY(pdf.GetY() + 8)
		pdf.SetTextColor(15, 17, 21)
		pdf.SetFillColor(255, 244, 240)
		pdf.SetDrawColor(255, 77, 45)
		pdf.RoundedRect(14, pdf.GetY(), 182, 24, 3, "1234", "FD")
		boxY := pdf.GetY() + 4
		pdf.SetFont("Helvetica", "B", 9.5)
		pdf.SetXY(19, boxY)
		pdf.CellFormat(170, 5, "INSTRUKSI PEMBAYARAN RESMI", "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 9)
		pdf.SetXY(19, boxY+6)
		pdf.CellFormat(170, 5, fmt.Sprintf("Transfer ke %s %s a.n. %s", safeStr(company.BankName, "Mandiri"), safeStr(company.BankAccountNumber, "-"), safeStr(company.BankAccountHolder, "-")), "", 0, "L", false, 0, "")
		pdf.SetXY(19, boxY+11.5)
		pdf.CellFormat(170, 5, "Setelah transfer, unggah bukti pembayaran melalui halaman Cek Tiket dengan kode "+safeStr(ord.OrderCode, ""), "", 0, "L", false, 0, "")
	}

	pdf.SetY(-18)
	pdf.SetTextColor(120, 120, 130)
	pdf.SetFont("Helvetica", "", 8)
	pdf.CellFormat(182, 5, fmt.Sprintf("Dokumen diterbitkan %s oleh %s | %s", time.Now().Format("02 Jan 2006 15:04 WIB"), safeStr(company.CompanyName, "SorakLive"), safeStr(company.Website, "")), "", 0, "C", false, 0, "")

	return pdfBytes(pdf)
}

func BuildOrderETicketPDF(company models.CompanySetting, ord models.Order, ev models.Event) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(false, 10)

	for idx, t := range ord.Tickets {
		if idx%2 == 0 {
			pdf.AddPage()
			drawPDFHeader(pdf, company, "E-TICKET / ENTRY PASS", ord.OrderCode)
		}

		cardY := 40.0
		if idx%2 == 1 {
			cardY = 160.0
		}

		// Main ticket pass container
		pdf.SetFillColor(250, 248, 244)
		pdf.SetDrawColor(15, 17, 21)
		pdf.SetLineWidth(0.5)
		pdf.RoundedRect(14, cardY, 182, 106, 4, "1234", "FD")

		// Left vertical ticket stub / dark accent strip
		pdf.SetFillColor(15, 17, 21)
		pdf.RoundedRect(14, cardY, 126, 18, 4, "12", "F")
		pdf.SetFillColor(255, 77, 45)
		pdf.Rect(140, cardY, 56, 18, "F")

		// Event title on card header
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 11)
		pdf.SetXY(19, cardY+3)
		pdf.CellFormat(118, 6, truncateRunes(ev.Title, 44), "", 0, "L", false, 0, "")
		pdf.SetTextColor(200, 246, 94)
		pdf.SetFont("Courier", "B", 8)
		pdf.SetXY(19, cardY+9.5)
		pdf.CellFormat(118, 5, ev.StartAt.Format("02 Jan 2006 | 15:04 WIB")+" | "+truncateRunes(ord.VenueName, 30), "", 0, "L", false, 0, "")

		// Right header tier badge
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 9.5)
		pdf.SetXY(142, cardY+3.5)
		pdf.CellFormat(52, 5, truncateRunes(safeStr(t.TierName, "PASS"), 20), "", 0, "C", false, 0, "")
		pdf.SetFont("Courier", "B", 8.5)
		pdf.SetXY(142, cardY+9.5)
		pdf.CellFormat(52, 5, "SEAT: "+safeStr(t.SeatCode, "GENERAL"), "", 0, "C", false, 0, "")

		// Body details left side
		pdf.SetTextColor(110, 110, 120)
		pdf.SetFont("Helvetica", "B", 7.5)
		pdf.SetXY(20, cardY+24)
		pdf.CellFormat(60, 4, "NAMA PEMEGANG TIKET", "", 0, "L", false, 0, "")
		pdf.SetTextColor(15, 17, 21)
		pdf.SetFont("Helvetica", "B", 13)
		pdf.SetXY(20, cardY+28.5)
		pdf.CellFormat(112, 7, truncateRunes(t.HolderName, 32), "", 0, "L", false, 0, "")

		pdf.SetTextColor(110, 110, 120)
		pdf.SetFont("Helvetica", "B", 7.5)
		pdf.SetXY(20, cardY+39)
		pdf.CellFormat(55, 4, "KODE TIKET", "", 0, "L", false, 0, "")
		pdf.SetXY(80, cardY+39)
		pdf.CellFormat(55, 4, "STATUS VALIDASI GATE", "", 0, "L", false, 0, "")

		pdf.SetTextColor(15, 17, 21)
		pdf.SetFont("Courier", "B", 10.5)
		pdf.SetXY(20, cardY+43.5)
		pdf.CellFormat(55, 6, safeStr(t.TicketCode, "-"), "", 0, "L", false, 0, "")

		if t.Status == "checked_in" {
			pdf.SetTextColor(180, 90, 0)
			pdf.SetFont("Helvetica", "B", 9.5)
			pdf.SetXY(80, cardY+43.5)
			pdf.CellFormat(55, 6, "SUDAH CHECK-IN", "", 0, "L", false, 0, "")
		} else {
			pdf.SetTextColor(22, 128, 60)
			pdf.SetFont("Helvetica", "B", 9.5)
			pdf.SetXY(80, cardY+43.5)
			pdf.CellFormat(55, 6, "AKTIF / SIAP SCAN", "", 0, "L", false, 0, "")
		}

		// Code 128 Barcode horizontally
		key128 := barcode.RegisterCode128(pdf, safeStr(t.TicketCode, "SORAK"))
		barcode.Barcode(pdf, key128, 20, cardY+54, 112, 16, false)

		pdf.SetTextColor(90, 90, 100)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetXY(20, cardY+73)
		pdf.CellFormat(112, 4.5, "Tunjukkan QR Code di kanan kepada petugas scanner pada gate masuk.", "", 0, "L", false, 0, "")
		pdf.SetXY(20, cardY+78)
		pdf.CellFormat(112, 4.5, "Satu token QR hanya berlaku untuk 1x check-in (anti double-scan aktif).", "", 0, "L", false, 0, "")

		// Dashed tear line
		pdf.SetDrawColor(190, 185, 175)
		pdf.SetDashPattern([]float64{2, 2}, 0)
		pdf.Line(139, cardY+20, 139, cardY+104)
		pdf.SetDashPattern([]float64{}, 0)

		// QR Code on right stub
		qrToken := safeStr(t.QRToken, t.TicketCode)
		qrKey := barcode.RegisterQR(pdf, qrToken, qr.M, qr.Auto)
		barcode.Barcode(pdf, qrKey, 145, cardY+25, 45, 45, false)

		pdf.SetTextColor(15, 17, 21)
		pdf.SetFont("Courier", "B", 7.5)
		pdf.SetXY(141, cardY+72)
		pdf.CellFormat(53, 4.5, truncateRunes(qrToken, 24), "", 0, "C", false, 0, "")

		pdf.SetFillColor(200, 246, 94)
		pdf.SetTextColor(15, 17, 21)
		pdf.SetFont("Helvetica", "B", 8)
		pdf.SetXY(146, cardY+80)
		pdf.CellFormat(43, 7, fmt.Sprintf("PASS %d / %d", idx+1, len(ord.Tickets)), "", 0, "C", true, 0, "")
	}

	return pdfBytes(pdf)
}

func BuildEventManifestPDF(company models.CompanySetting, ev models.Event, tickets []models.Ticket) ([]byte, error) {
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetAutoPageBreak(true, 14)
	pdf.AddPage()

	// Landscape header
	pdf.SetFillColor(15, 17, 21)
	pdf.Rect(0, 0, 297, 28, "F")
	pdf.SetFillColor(255, 77, 45)
	pdf.Rect(0, 0, 297, 3, "F")

	logoW := drawBrandLogoPDF(pdf, company, 14, 6.5, 13)
	textX := 14.0
	if logoW > 0 {
		textX += logoW + 4
	}
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 14)
	pdf.SetXY(textX, 7)
	pdf.CellFormat(160, 6, "MANIFEST KEHADIRAN GATE — "+truncateRunes(ev.Title, 46), "", 0, "L", false, 0, "")
	pdf.SetTextColor(200, 246, 94)
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(textX, 14)
	pdf.CellFormat(170, 5, fmt.Sprintf("%s | Total Tiket: %d | Check-In: %d", safeStr(ev.VenueName, "Venue"), len(tickets), ev.CheckedIn), "", 0, "L", false, 0, "")

	pdf.SetY(34)
	pdf.SetFillColor(15, 17, 21)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetX(14)
	pdf.CellFormat(10, 7.5, "NO", "", 0, "C", true, 0, "")
	pdf.CellFormat(36, 7.5, "KODE TIKET", "", 0, "L", true, 0, "")
	pdf.CellFormat(28, 7.5, "ORDER", "", 0, "L", true, 0, "")
	pdf.CellFormat(50, 7.5, "PEMEGANG TIKET", "", 0, "L", true, 0, "")
	pdf.CellFormat(44, 7.5, "KATEGORI TIER", "", 0, "L", true, 0, "")
	pdf.CellFormat(20, 7.5, "KURSI", "", 0, "C", true, 0, "")
	pdf.CellFormat(26, 7.5, "STATUS", "", 0, "C", true, 0, "")
	pdf.CellFormat(55, 7.5, "WAKTU & GATE CHECK-IN", "", 1, "L", true, 0, "")

	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(15, 17, 21)
	for i, t := range tickets {
		if i%2 == 1 {
			pdf.SetFillColor(248, 246, 241)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}
		gateInfo := "-"
		if t.CheckedInAt != nil {
			gateInfo = fmt.Sprintf("%s (%s)", safeStr(t.CheckedInGate, "Gate"), t.CheckedInAt.Format("15:04:05"))
		}
		pdf.SetX(14)
		pdf.CellFormat(10, 7, fmt.Sprintf("%d", i+1), "B", 0, "C", true, 0, "")
		pdf.SetFont("Courier", "B", 7.5)
		pdf.CellFormat(36, 7, safeStr(t.TicketCode, "-"), "B", 0, "L", true, 0, "")
		pdf.CellFormat(28, 7, safeStr(t.OrderCode, "-"), "B", 0, "L", true, 0, "")
		pdf.SetFont("Helvetica", "", 8)
		pdf.CellFormat(50, 7, truncateRunes(t.HolderName, 26), "B", 0, "L", true, 0, "")
		pdf.CellFormat(44, 7, truncateRunes(t.TierName, 22), "B", 0, "L", true, 0, "")
		pdf.CellFormat(20, 7, safeStr(t.SeatCode, "-"), "B", 0, "C", true, 0, "")
		pdf.CellFormat(26, 7, strings.ToUpper(safeStr(t.Status, "-")), "B", 0, "C", true, 0, "")
		pdf.CellFormat(55, 7, truncateRunes(gateInfo, 30), "B", 1, "L", true, 0, "")
	}

	return pdfBytes(pdf)
}

type FinanceEventPDFRow struct {
	EventTitle    string
	TicketsSold   int
	CheckedIn     int
	GrossSales    int64
	Discounts     int64
	NetRevenue    int64
	ExpensesTotal int64
}

func BuildFinanceReportPDF(company models.CompanySetting, rows []FinanceEventPDFRow, expenses []models.Expense, gross, disc, rev, exp int64) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(true, 16)
	pdf.AddPage()

	drawPDFHeader(pdf, company, "LAPORAN KEUANGAN EVENT", time.Now().Format("02 Jan 2006"))

	// KPI Boxes
	pdf.SetY(38)
	kpis := []struct {
		label string
		val   string
	}{
		{"GROSS PENJUALAN", formatIDRPDF(gross)},
		{"TOTAL PROMO", formatIDRPDF(disc)},
		{"PENDAPATAN LUNAS", formatIDRPDF(rev)},
		{"SALDO BERSIH", formatIDRPDF(rev - exp)},
	}
	for i, k := range kpis {
		bx := 14.0 + float64(i)*46.5
		pdf.SetFillColor(250, 248, 244)
		pdf.SetDrawColor(220, 214, 204)
		pdf.RoundedRect(bx, 38, 43.5, 19, 2.5, "1234", "FD")
		pdf.SetTextColor(100, 100, 110)
		pdf.SetFont("Helvetica", "B", 7)
		pdf.SetXY(bx+3, 41)
		pdf.CellFormat(37.5, 4, k.label, "", 0, "L", false, 0, "")
		pdf.SetTextColor(15, 17, 21)
		pdf.SetFont("Helvetica", "B", 9.5)
		pdf.SetXY(bx+3, 47)
		pdf.CellFormat(37.5, 6, k.val, "", 0, "L", false, 0, "")
	}

	pdf.SetY(64)
	pdf.SetFillColor(15, 17, 21)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetX(14)
	pdf.CellFormat(64, 7.5, "EVENT", "", 0, "L", true, 0, "")
	pdf.CellFormat(20, 7.5, "TIKET", "", 0, "C", true, 0, "")
	pdf.CellFormat(20, 7.5, "HADIR", "", 0, "C", true, 0, "")
	pdf.CellFormat(39, 7.5, "OMZET LUNAS", "", 0, "R", true, 0, "")
	pdf.CellFormat(39, 7.5, "BIAYA PRODUKSI", "", 1, "R", true, 0, "")

	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(15, 17, 21)
	for i, r := range rows {
		if i%2 == 1 {
			pdf.SetFillColor(248, 246, 241)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}
		pdf.SetX(14)
		pdf.CellFormat(64, 7, truncateRunes(r.EventTitle, 32), "B", 0, "L", true, 0, "")
		pdf.CellFormat(20, 7, fmt.Sprintf("%d", r.TicketsSold), "B", 0, "C", true, 0, "")
		pdf.CellFormat(20, 7, fmt.Sprintf("%d", r.CheckedIn), "B", 0, "C", true, 0, "")
		pdf.CellFormat(39, 7, formatIDRPDF(r.NetRevenue), "B", 0, "R", true, 0, "")
		pdf.CellFormat(39, 7, formatIDRPDF(r.ExpensesTotal), "B", 1, "R", true, 0, "")
	}

	if len(expenses) > 0 {
		pdf.SetY(pdf.GetY() + 8)
		pdf.SetFont("Helvetica", "B", 10)
		pdf.SetX(14)
		pdf.CellFormat(182, 6, "RINCIAN PENGELUARAN PRODUKSI & VENUE", "", 1, "L", false, 0, "")

		pdf.SetFillColor(235, 232, 224)
		pdf.SetFont("Helvetica", "B", 8)
		pdf.SetX(14)
		pdf.CellFormat(28, 7, "TANGGAL", "", 0, "L", true, 0, "")
		pdf.CellFormat(28, 7, "KATEGORI", "", 0, "L", true, 0, "")
		pdf.CellFormat(86, 7, "DESKRIPSI & VENDOR", "", 0, "L", true, 0, "")
		pdf.CellFormat(40, 7, "NOMINAL", "", 1, "R", true, 0, "")

		pdf.SetFont("Helvetica", "", 8)
		for _, ex := range expenses {
			pdf.SetX(14)
			pdf.CellFormat(28, 6.5, ex.ExpenseDate.Format("02 Jan 2006"), "B", 0, "L", false, 0, "")
			pdf.CellFormat(28, 6.5, strings.ToUpper(safeStr(ex.Category, "-")), "B", 0, "L", false, 0, "")
			pdf.CellFormat(86, 6.5, truncateRunes(ex.Title+" ("+ex.Vendor+")", 44), "B", 0, "L", false, 0, "")
			pdf.CellFormat(40, 6.5, formatIDRPDF(ex.Amount), "B", 1, "R", false, 0, "")
		}
	}

	return pdfBytes(pdf)
}
