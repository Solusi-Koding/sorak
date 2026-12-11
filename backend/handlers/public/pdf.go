package public

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"sorak/models"
	"sorak/services"
)

func pdfResponse(pdfBytes []byte, filename string) *web.Response {
	return web.Stream(func(w io.Writer) error {
		_, err := w.Write(pdfBytes)
		return err
	}).
		WithHeader("Content-Type", "application/pdf").
		WithHeader("Content-Disposition", fmt.Sprintf("inline; filename=%q", filename))
}

func OrderInvoicePDF(r *web.Request) *web.Response {
	ctx := r.Context()
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	ord, err := services.From(ctx).LoadOrderByCode(ctx, code)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	ev, _ := db.Table("events").Where("id", "=", ord.EventID).First[models.Event](ctx)
	company, _ := db.Table("company_settings").First[models.CompanySetting](ctx)

	pdfBytes, err := services.BuildOrderInvoicePDF(company, *ord, ev)
	if err != nil {
		return web.Fail(err)
	}
	return pdfResponse(pdfBytes, fmt.Sprintf("Invoice-%s.pdf", ord.OrderCode))
}

func OrderETicketPDF(r *web.Request) *web.Response {
	ctx := r.Context()
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	ord, err := services.From(ctx).LoadOrderByCode(ctx, code)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if ord.Status != "paid" {
		return web.JSON(map[string]any{
			"message": "E-Ticket PDF baru tersedia setelah pembayaran dikonfirmasi lunas.",
		}).WithStatus(http.StatusForbidden)
	}
	ev, _ := db.Table("events").Where("id", "=", ord.EventID).First[models.Event](ctx)
	company, _ := db.Table("company_settings").First[models.CompanySetting](ctx)

	pdfBytes, err := services.BuildOrderETicketPDF(company, *ord, ev)
	if err != nil {
		return web.Fail(err)
	}
	return pdfResponse(pdfBytes, fmt.Sprintf("ETicket-%s.pdf", ord.OrderCode))
}
