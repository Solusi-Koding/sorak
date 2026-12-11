package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVenuesEventsTiersPromosTables(ctx context.Context) error {
	if err := schema.Create(ctx, "venues", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("city")
		table.Text("address").Default("")
		table.String("venue_type").Default("Arena & Stadium")
		table.Integer("capacity").Default(1000)
		table.Float("latitude").Default(-6.2185)
		table.Float("longitude").Default(106.8025)
		table.Text("facilities_json").Default("[]")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "events", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.String("slug").Unique()
		table.String("category").Default("musik")
		table.String("status").Default("published")
		table.BigInteger("venue_id")
		table.String("organizer_name").Default("")
		table.String("tagline").Default("")
		table.Text("description").Default("")
		table.String("cover_image_url").Default("")
		table.Timestamp("start_at")
		table.Timestamp("end_at")
		table.Text("gates_json").Default("[]")
		table.Text("lineup_json").Default("[]")
		table.Boolean("has_seat_map").Default(false)
		table.Text("seat_map_json").Default("{}")
		table.Boolean("is_featured").Default(false)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "ticket_tiers", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("event_id")
		table.String("name")
		table.String("code")
		table.String("badge_color").Default("#FF4D2D")
		table.BigInteger("price").Default(0)
		table.Integer("quota").Default(100)
		table.Integer("sold_count").Default(0)
		table.Text("perks").Default("")
		table.String("seat_prefix").Default("")
		table.Integer("max_per_order").Default(6)
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "promo_codes", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("description").Default("")
		table.String("discount_type").Default("percent")
		table.BigInteger("discount_value").Default(0)
		table.BigInteger("min_subtotal").Default(0)
		table.BigInteger("max_discount").Default(0)
		table.Integer("quota").Default(100)
		table.Integer("used_count").Default(0)
		table.BigInteger("event_id").Nullable()
		table.Timestamp("valid_until").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
}
