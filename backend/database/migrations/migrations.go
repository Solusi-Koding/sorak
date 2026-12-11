package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_and_settings_table", Run: createCacheAndSettingsTable},
	{Name: "0001_01_01_000002_create_venues_events_tiers_promos", Run: createVenuesEventsTiersPromosTables},
	{Name: "0001_01_01_000003_create_orders_tickets_scans_finance", Run: createOrdersTicketsScansFinanceTables},
	{Name: "0001_01_01_000004_create_gallery_tables", Run: createGalleryTables},
	{Name: "0001_01_01_000005_create_venue_layouts_table", Run: createVenueLayoutsTable},
}
