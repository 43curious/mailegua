package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_16_100000_create_inventory_tables", Run: createInventoryTables},
	{Name: "2026_12_16_100100_create_spaces_table", Run: createSpacesTable},
	{Name: "2026_12_16_100200_create_reservations_tables", Run: createReservationsTables},
	{Name: "2026_12_16_100300_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_12_16_150000_add_prepared_at_to_reservation_items_table", Run: addPreparedAtToReservationItemsTable},
	{Name: "2026_12_16_160000_create_modules_table", Run: createModulesTable},
	{Name: "2026_12_16_170000_create_reservation_members_table", Run: createReservationMembersTable},
	{Name: "2026_12_17_100000_add_return_checks", Run: addReturnChecks},
	{Name: "2026_12_18_100000_add_query_indexes", Run: addQueryIndexes},
}
