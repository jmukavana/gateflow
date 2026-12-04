package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_03_000001_create_organizations_tables", Run: createOrganizationsTables},
	{Name: "2026_12_03_000002_create_projects_and_keys_tables", Run: createProjectsAndKeysTables},
	{Name: "2026_12_03_000003_create_ratelimits_and_quotas_tables", Run: createRateLimitsAndQuotasTables},
	{Name: "2026_12_03_000004_create_analytics_tables", Run: createAnalyticsTables},
	{Name: "2026_12_03_000005_create_notifications_tables", Run: createNotificationsTables},
	{Name: "2026_12_03_000006_create_idempotency_keys_table", Run: createIdempotencyKeysTable},
	{Name: "2026_12_04_000007_add_enterprise_wave3_features", Run: addEnterpriseWave3Features},
	{Name: "2026_12_04_000008_create_organization_tokens_table", Run: createOrganizationTokensTable},
}
