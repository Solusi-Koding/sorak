package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVenueLayoutsTable(ctx context.Context) error {
	return schema.Create(ctx, "venue_layouts", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("layout_type").Default("stadium_tribune")
		table.Boolean("has_seat_map").Default(false)
		table.Text("seat_map_json").Default("{}")
		table.Text("description").Default("")
		table.Timestamps()
	})
}
