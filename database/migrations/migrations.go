package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_05_000000_create_plugins_table", Run: createPluginsTable},
	{Name: "2026_12_05_000001_create_docs_tables", Run: createDocsTables},
	{Name: "2026_12_05_000002_add_developers_and_content", Run: addDevelopersAndContent},
	{Name: "2026_12_05_000003_keep_the_team_in_the_panel", Run: keepTheTeamInThePanel},
	{Name: "2026_12_06_000000_read_the_docs_in_more_languages", Run: readTheDocsInMoreLanguages},
}
