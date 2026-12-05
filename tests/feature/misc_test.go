package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSettingsAndAuditAPI(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Host)

	client.ActingAs(&user).GetJSON("/api/settings").
		AssertOK().
		AssertJSONPath("version", "0.1.0").
		AssertJSONPath("sample_ms", int64(10000)).
		AssertJSONPath("retention_days", 14).
		AssertJSONPath("host_count", 1).
		AssertJSONPath("sse_clients", 0)

	client.ActingAs(&user).PatchJSON("/api/settings", map[string]any{
		"retention_days": 30,
	}).AssertOK().AssertJSON(map[string]any{"ok": true})

	client.AssertDatabaseHas("settings", db.Values{"key": "retention_days", "value": "30"})

	client.ActingAs(&user).GetJSON("/api/settings").
		AssertOK().
		AssertJSONPath("retention_days", 30)

	client.ActingAs(&user).PatchJSON("/api/settings", map[string]any{
		"retention_days": 0,
	}).AssertStatus(422)

	client.ActingAs(&user).GetJSON("/api/audit?limit=1").
		AssertOK().
		AssertJSONCount("entries", 1).
		AssertJSONPath("entries.0.action", "settings.update").
		AssertJSONPath("entries.0.user", user.Username)
}

func TestOverviewAPI(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	host := client.Create(factories.Host, func(h *models.Host) {
		h.Name = "overviewbox"
	})
	client.Create(factories.Service, func(s *models.Service) {
		s.HostID = host.ID
		s.Name = "caddy.service"
		s.State = "running"
		s.Hidden = false
	})
	ok := true
	check := client.Create(factories.Check, func(c *models.Check) {
		c.Name = "site"
		c.LastOK = &ok
	})
	client.Create(factories.Incident, func(i *models.Incident) {
		i.Kind = "check"
		i.CheckID = &check.ID
		i.State = "open"
		i.Cause = "site: HTTP 500"
	})
	client.Create(factories.App, func(a *models.App) {
		a.Name = "Portal"
	})

	var body struct {
		Services map[string]int `json:"services"`
	}
	resp := client.ActingAs(&user).GetJSON("/api/overview").AssertOK().
		AssertJSONPath("hosts.0.name", "overviewbox").
		AssertJSONPath("checks.total", 1).
		AssertJSONPath("checks.up", 1).
		AssertJSONPath("checks.down", 0).
		AssertJSONPath("incidents.0.check_name", "site").
		AssertJSONPath("apps.0.name", "Portal")
	body = resp.JSON[struct {
		Services map[string]int `json:"services"`
	}]()
	if body.Services["running"] != 1 {
		t.Errorf("overview services = %v, want running 1", body.Services)
	}
}
