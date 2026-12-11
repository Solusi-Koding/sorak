package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGalleryTables(ctx context.Context) error {
	if err := schema.Create(ctx, "gallery_albums", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.String("slug").Unique()
		table.String("event_name").Default("")
		table.String("album_date").Default("")
		table.Text("description").Default("")
		table.String("cover_url").Default("")
		table.Boolean("is_published").Default(true)
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "gallery_photos", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("album_id")
		table.String("title").Default("")
		table.Text("caption").Default("")
		table.String("image_url")
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	})
}
