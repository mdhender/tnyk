package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000004_create_invitations_table", Run: createInvitationsTable},
	{Name: "2026_12_28_000000_create_game_tables", Run: createGameTables},
	{Name: "2026_12_28_000001_order_report_sightings", Run: orderReportSightings},
	{Name: "2026_12_28_000002_add_corrections", Run: addCorrections},
}
