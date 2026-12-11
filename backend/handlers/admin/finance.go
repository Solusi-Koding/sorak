package admin

import (
	"fmt"
	"io"
	"net/http"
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

func ListInvoices(r *web.Request) *web.Response {
	ctx := r.Context()
	rows, err := db.Table("invoices").OrderByDesc("id").Get[models.Invoice](ctx)
	if err != nil {
		return web.Fail(err)
	}
	orders, _ := db.Table("orders").Get[models.Order](ctx)
	ordMap := map[int64]models.Order{}
	for _, o := range orders {
		ordMap[o.ID] = o
	}
	events, _ := db.Table("events").Get[models.Event](ctx)
	evMap := map[int64]string{}
	for _, e := range events {
		evMap[e.ID] = e.Title
	}
	for i := range rows {
		if rows[i].OrderID != nil {
			if o, ok := ordMap[*rows[i].OrderID]; ok {
				rows[i].OrderCode = o.OrderCode
				rows[i].BuyerName = o.BuyerName
			}
		}
		if rows[i].EventID != nil {
			rows[i].EventTitle = evMap[*rows[i].EventID]
		}
	}
	return web.JSON(map[string]any{"invoices": rows})
}

func ListExpenses(r *web.Request) *web.Response {
	ctx := r.Context()
	rows, err := db.Table("expenses").OrderByDesc("expense_date").OrderByDesc("id").Get[models.Expense](ctx)
	if err != nil {
		return web.Fail(err)
	}
	events, _ := db.Table("events").Get[models.Event](ctx)
	evMap := map[int64]string{}
	for _, e := range events {
		evMap[e.ID] = e.Title
	}
	for i := range rows {
		if rows[i].EventID != nil {
			rows[i].EventTitle = evMap[*rows[i].EventID]
		}
	}
	return web.JSON(map[string]any{"expenses": rows})
}

type ExpenseForm struct {
	EventID     *int64 `json:"event_id"`
	Category    string `json:"category"`
	Title       string `json:"title"`
	Vendor      string `json:"vendor"`
	Amount      int64  `json:"amount"`
	ExpenseDate string `json:"expense_date"`
	Notes       string `json:"notes"`
}

func (f *ExpenseForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(2)),
		rule.Field(&f.Category, rule.Required),
	)
}

func CreateExpense(r *web.Request) *web.Response {
	form, err := r.Validate[ExpenseForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	expDate := parseFlexTime(form.ExpenseDate, now)
	id, err := db.Table("expenses").InsertGetID(r.Context(), db.Values{
		"event_id":     form.EventID,
		"category":     strings.ToLower(strings.TrimSpace(form.Category)),
		"title":        strings.TrimSpace(form.Title),
		"vendor":       strings.TrimSpace(form.Vendor),
		"amount":       max(int64(1), form.Amount),
		"expense_date": expDate,
		"notes":        strings.TrimSpace(form.Notes),
		"created_at":   now,
		"updated_at":   now,
	})
	if err != nil {
		return web.Fail(err)
	}
	row, _ := db.Table("expenses").Where("id", "=", id).First[models.Expense](r.Context())
	return web.JSON(map[string]any{"expense": row}).WithStatus(http.StatusCreated)
}

func DeleteExpense(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	_, _ = db.Table("expenses").Where("id", "=", id).Delete(r.Context())
	return web.NoContent()
}

type FinanceEventSummary struct {
	EventID       int64  `json:"event_id"`
	EventTitle    string `json:"event_title"`
	TicketsSold   int    `json:"tickets_sold"`
	CheckedIn     int    `json:"checked_in"`
	GrossSales    int64  `json:"gross_sales"`
	Discounts     int64  `json:"discounts"`
	ServiceFees   int64  `json:"service_fees"`
	NetRevenue    int64  `json:"net_revenue"`
	ExpensesTotal int64  `json:"expenses_total"`
}

func computeFinanceSummary(r *web.Request) ([]FinanceEventSummary, int64, int64, int64, int64) {
	ctx := r.Context()
	events, _ := db.Table("events").OrderBy("id").Get[models.Event](ctx)
	orders, _ := db.Table("orders").Where("status", "=", "paid").Get[models.Order](ctx)
	expenses, _ := db.Table("expenses").Get[models.Expense](ctx)
	tickets, _ := db.Table("tickets").Get[models.Ticket](ctx)

	byEvent := map[int64]*FinanceEventSummary{}
	for _, ev := range events {
		byEvent[ev.ID] = &FinanceEventSummary{
			EventID:    ev.ID,
			EventTitle: ev.Title,
		}
	}

	var totalGross, totalDisc, totalRev, totalExp int64
	for _, o := range orders {
		totalGross += o.Subtotal
		totalDisc += o.DiscountAmount
		totalRev += o.TotalAmount
		if sum, ok := byEvent[o.EventID]; ok {
			sum.GrossSales += o.Subtotal
			sum.Discounts += o.DiscountAmount
			sum.ServiceFees += o.ServiceFee
			sum.NetRevenue += o.TotalAmount
		}
	}
	for _, t := range tickets {
		if sum, ok := byEvent[t.EventID]; ok {
			if t.Status == "active" || t.Status == "checked_in" {
				sum.TicketsSold++
			}
			if t.Status == "checked_in" {
				sum.CheckedIn++
			}
		}
	}
	for _, ex := range expenses {
		totalExp += ex.Amount
		if ex.EventID != nil {
			if sum, ok := byEvent[*ex.EventID]; ok {
				sum.ExpensesTotal += ex.Amount
			}
		}
	}

	out := make([]FinanceEventSummary, 0, len(byEvent))
	for _, ev := range events {
		if s, ok := byEvent[ev.ID]; ok {
			out = append(out, *s)
		}
	}
	return out, totalGross, totalDisc, totalRev, totalExp
}

func FinanceReport(r *web.Request) *web.Response {
	perEvent, gross, disc, rev, exp := computeFinanceSummary(r)
	return web.JSON(map[string]any{
		"summary": map[string]any{
			"gross_sales":    gross,
			"discounts":      disc,
			"total_revenue":  rev,
			"total_expenses": exp,
			"net_profit":     rev - exp,
		},
		"per_event": perEvent,
	})
}

func FinanceReportPDF(r *web.Request) *web.Response {
	ctx := r.Context()
	perEvent, gross, disc, rev, exp := computeFinanceSummary(r)
	expenses, _ := db.Table("expenses").OrderByDesc("expense_date").Get[models.Expense](ctx)
	company, _ := db.Table("company_settings").First[models.CompanySetting](ctx)

	pdfRows := make([]services.FinanceEventPDFRow, 0, len(perEvent))
	for _, item := range perEvent {
		pdfRows = append(pdfRows, services.FinanceEventPDFRow{
			EventTitle:    item.EventTitle,
			TicketsSold:   item.TicketsSold,
			CheckedIn:     item.CheckedIn,
			GrossSales:    item.GrossSales,
			Discounts:     item.Discounts,
			NetRevenue:    item.NetRevenue,
			ExpensesTotal: item.ExpensesTotal,
		})
	}
	pdfBytes, err := services.BuildFinanceReportPDF(company, pdfRows, expenses, gross, disc, rev, exp)
	if err != nil {
		return web.Fail(err)
	}
	return web.Stream(func(w io.Writer) error {
		_, writeErr := w.Write(pdfBytes)
		return writeErr
	}).
		WithHeader("Content-Type", "application/pdf").
		WithHeader("Content-Disposition", fmt.Sprintf("inline; filename=%q", "Laporan-Keuangan-SorakLive.pdf"))
}
