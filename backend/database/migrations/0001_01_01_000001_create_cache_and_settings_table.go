package migrations

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/schema"
)

func createCacheAndSettingsTable(ctx context.Context) error {
	if err := cache.CreateTables(ctx); err != nil {
		return err
	}

	return schema.Create(ctx, "company_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("company_name")
		table.String("tagline").Default("")
		table.Text("description").Default("")
		table.Text("address").Default("")
		table.String("city").Default("")
		table.String("phone").Default("")
		table.String("whatsapp").Default("")
		table.String("email").Default("")
		table.String("website").Default("")
		table.String("npwp").Default("")
		table.String("bank_name").Default("")
		table.String("bank_account_number").Default("")
		table.String("bank_account_holder").Default("")
		table.String("qris_label").Default("")
		table.String("logo_url").Default("")
		table.Boolean("logo_in_docs").Default(true)
		table.String("order_prefix").Default("SRK")
		table.String("ticket_prefix").Default("TIX")
		table.String("invoice_prefix").Default("INV")
		table.Integer("service_fee_percent").Default(3)
		table.Boolean("auto_approve_free").Default(true)
		table.Timestamps()
	})
}
