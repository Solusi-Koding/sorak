package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrdersTicketsScansFinanceTables(ctx context.Context) error {
	if err := schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.String("order_code").Unique()
		table.BigInteger("event_id")
		table.String("promo_code").Default("")
		table.String("buyer_name")
		table.String("buyer_email")
		table.String("buyer_phone").Default("")
		table.String("buyer_city").Default("")
		table.BigInteger("subtotal").Default(0)
		table.BigInteger("discount_amount").Default(0)
		table.BigInteger("service_fee").Default(0)
		table.BigInteger("total_amount").Default(0)
		table.String("status").Default("pending_payment")
		table.String("payment_method").Default("transfer_bank")
		table.String("payment_proof_url").Default("")
		table.Text("payment_note").Default("")
		table.Timestamp("payment_uploaded_at").Nullable()
		table.Timestamp("confirmed_at").Nullable()
		table.String("confirmed_by").Default("")
		table.Text("notes").Default("")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "tickets", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("order_id")
		table.BigInteger("event_id")
		table.BigInteger("tier_id")
		table.String("ticket_code").Unique()
		table.String("qr_token").Unique()
		table.String("holder_name")
		table.String("holder_email").Default("")
		table.String("seat_code").Default("")
		table.String("status").Default("pending")
		table.Timestamp("checked_in_at").Nullable()
		table.String("checked_in_gate").Default("")
		table.String("checked_in_by").Default("")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "gate_scan_logs", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("event_id").Nullable()
		table.BigInteger("ticket_id").Nullable()
		table.String("scanned_code")
		table.String("gate_name")
		table.String("scanner_name").Default("")
		table.String("result")
		table.String("message").Default("")
		table.Timestamp("scanned_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "invoices", func(table *schema.Blueprint) {
		table.ID()
		table.String("invoice_number").Unique()
		table.BigInteger("order_id").Nullable()
		table.BigInteger("event_id").Nullable()
		table.String("title")
		table.BigInteger("total_amount").Default(0)
		table.BigInteger("paid_amount").Default(0)
		table.String("status").Default("unpaid")
		table.Timestamp("due_date").Nullable()
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "expenses", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("event_id").Nullable()
		table.String("category").Default("produksi")
		table.String("title")
		table.String("vendor").Default("")
		table.BigInteger("amount").Default(0)
		table.Timestamp("expense_date")
		table.Text("notes").Default("")
		table.Timestamps()
	})
}
