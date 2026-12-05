package feature_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCheckCRUDRunAndSamples(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "ok")
	}))
	defer server.Close()

	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/api/checks", map[string]any{
		"name":   "site",
		"type":   "http",
		"target": server.URL + "/health",
	}).
		AssertOK().
		AssertJSONPathWhere("id", func(id int64) bool { return id > 0 })

	client.AssertDatabaseHas("checks", db.Values{
		"name": "site", "type": "http", "interval_s": int64(60), "timeout_s": int64(8), "method": "GET",
	})

	client.ActingAs(&user).GetJSON("/api/checks").
		AssertOK().
		AssertJSONPath("checks.0.name", "site").
		AssertJSONPath("checks.0.uptime", nil).
		AssertJSONCount("checks.0.heartbeats", 0)

	check, err := model.Query[models.Check]().WhereEq("name", "site").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	var runBody struct {
		OK        bool     `json:"ok"`
		LatencyMS *float64 `json:"latencyMs"`
		Detail    string   `json:"detail"`
	}
	resp := client.ActingAs(&user).PostJSON(fmt.Sprintf("/api/checks/%d/run", check.ID), nil).AssertOK()
	runBody = resp.JSON[struct {
		OK        bool     `json:"ok"`
		LatencyMS *float64 `json:"latencyMs"`
		Detail    string   `json:"detail"`
	}]()
	if !runBody.OK || runBody.LatencyMS == nil || runBody.Detail != "HTTP 200" {
		t.Errorf("run body = %+v", runBody)
	}

	client.ActingAs(&user).GetJSON(fmt.Sprintf("/api/checks/%d/samples?hours=1", check.ID)).
		AssertOK().
		AssertJSONCount("samples", 1).
		AssertJSONPath("samples.0.ok", 1).
		AssertJSONPath("samples.0.detail", "HTTP 200")

	client.ActingAs(&user).PatchJSON(fmt.Sprintf("/api/checks/%d", check.ID), map[string]any{
		"interval_s": 120,
		"enabled":    false,
	}).AssertOK()

	updated, err := model.Find[models.Check](client.Context(), check.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.IntervalS != 120 || updated.Enabled {
		t.Errorf("updated check = %+v", updated)
	}

	client.ActingAs(&user).PostJSON("/api/checks", map[string]any{
		"name": "bad type", "type": "carrier", "target": "x",
	}).AssertStatus(422)
	client.ActingAs(&user).PostJSON("/api/checks", map[string]any{
		"name": "bad interval", "type": "http", "target": "https://example.com", "interval_s": 5,
	}).AssertStatus(422)
	client.ActingAs(&user).PostJSON("/api/checks", map[string]any{
		"name": "bad host", "type": "ping", "target": "127.0.0.1", "host_id": 999999,
	}).AssertStatus(400)
	client.ActingAs(&user).PostJSON("/api/checks/999999/run", nil).AssertStatus(404)

	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/api/checks/%d", check.ID)).AssertOK()
	client.AssertDatabaseMissing("checks", db.Values{"id": check.ID})
}

func TestIncidentsListAndManualResolve(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	check := client.Create(factories.Check, func(c *models.Check) {
		c.Name = "site"
	})
	open := client.Create(factories.Incident, func(i *models.Incident) {
		i.Kind = "check"
		i.CheckID = &check.ID
		i.State = "open"
		i.Cause = "site: HTTP 500"
	})
	client.Create(factories.Incident, func(i *models.Incident) {
		i.Kind = "check"
		i.CheckID = &check.ID
		i.State = "resolved"
		i.Cause = "site: HTTP 500"
	})

	client.ActingAs(&user).GetJSON("/api/incidents").
		AssertOK().
		AssertJSONCount("incidents", 1).
		AssertJSONPath("incidents.0.check_name", "site").
		AssertJSONPath("incidents.0.cause", "site: HTTP 500")

	client.ActingAs(&user).GetJSON("/api/incidents?state=all").
		AssertOK().
		AssertJSONCount("incidents", 2)

	client.ActingAs(&user).PostJSON(fmt.Sprintf("/api/incidents/%d/resolve", open.ID), nil).
		AssertOK().
		AssertJSON(map[string]any{"ok": true})

	resolved, err := model.Find[models.Incident](client.Context(), open.ID)
	if err != nil {
		t.Fatal(err)
	}
	if resolved.State != "resolved" || resolved.ResolvedAt == nil {
		t.Errorf("incident = %+v, want resolved with timestamp", resolved)
	}
	client.AssertDatabaseHas("audits", db.Values{"action": "incident.resolve"})

	client.ActingAs(&user).PostJSON("/api/incidents/999999/resolve", nil).AssertStatus(404)
}
