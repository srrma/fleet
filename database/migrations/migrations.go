package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_05_113023_create_audits_table", Run: createAuditsTable},
	{Name: "2026_12_05_113903_create_hosts_table", Run: createHostsTable},
	{Name: "2026_12_05_114830_create_host_samples_table", Run: createHostSamplesTable},
	{Name: "2026_12_05_114841_create_services_table", Run: createServicesTable},
	{Name: "2026_12_05_114848_create_service_samples_table", Run: createServiceSamplesTable},
	{Name: "2026_12_05_115652_create_checks_table", Run: createChecksTable},
	{Name: "2026_12_05_115708_create_check_samples_table", Run: createCheckSamplesTable},
	{Name: "2026_12_05_115717_create_incidents_table", Run: createIncidentsTable},
	{Name: "2026_12_05_120652_create_alert_channels_table", Run: createAlertChannelsTable},
	{Name: "2026_12_05_120659_create_alert_rules_table", Run: createAlertRulesTable},
	{Name: "2026_12_05_120705_create_alert_events_table", Run: createAlertEventsTable},
	{Name: "2026_12_05_123102_create_apps_table", Run: createAppsTable},
	{Name: "2026_12_05_123110_create_app_services_table", Run: createAppServicesTable},
	{Name: "2026_12_05_123116_create_settings_table", Run: createSettingsTable},
}
