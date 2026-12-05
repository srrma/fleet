package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestServicesListPatchAndAction(t *testing.T) {
	server := startFakeCollectorServer(t, engineFixture)
	client := tests.New(t)
	user := client.Create(factories.User)
	host := client.Create(factories.Host, func(h *models.Host) {
		h.Name = "testbox"
		h.Address = "127.0.0.1"
		h.Port = server.port
		h.Username = "tester"
		h.KeyPath = &server.keyPath
	})
	service := client.Create(factories.Service, func(s *models.Service) {
		s.HostID = host.ID
		s.Name = "caddy.service"
		s.State = "running"
		s.Pinned = false
	})

	client.ActingAs(&user).GetJSON(fmt.Sprintf("/api/services?host_id=%d", host.ID)).
		AssertOK().
		AssertJSONPath("services.0.name", "caddy.service").
		AssertJSONPath("services.0.host_name", "testbox").
		AssertJSONPath("services.0.label", "caddy")

	client.ActingAs(&user).PatchJSON(fmt.Sprintf("/api/services/%d", service.ID), map[string]any{
		"display_name": "Caddy Server",
		"pinned":       true,
	}).AssertOK()

	updated, err := model.Find[models.Service](client.Context(), service.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.DisplayName == nil || *updated.DisplayName != "Caddy Server" || !updated.Pinned {
		t.Errorf("updated service = %+v", updated)
	}

	var actionBody struct {
		OK      bool   `json:"ok"`
		Command string `json:"command"`
	}
	resp := client.ActingAs(&user).PostJSON(fmt.Sprintf("/api/services/%d/action", service.ID), map[string]any{
		"action": "restart",
	}).AssertOK()
	actionBody = resp.JSON[struct {
		OK      bool   `json:"ok"`
		Command string `json:"command"`
	}]()
	if !actionBody.OK || !strings.Contains(actionBody.Command, "systemctl restart") {
		t.Errorf("action body = %+v", actionBody)
	}

	client.ActingAs(&user).PatchJSON("/api/services/999999", map[string]any{"grp": "x"}).AssertStatus(404)
}

func TestServiceActionRejectsUnsafeName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	host := client.Create(factories.Host)
	service := client.Create(factories.Service, func(s *models.Service) {
		s.HostID = host.ID
		s.Name = "bad;rm -rf"
	})

	client.ActingAs(&user).PostJSON(fmt.Sprintf("/api/services/%d/action", service.ID), map[string]any{
		"action": "restart",
	}).AssertStatus(502)
}

func TestAppsCRUDAndAction(t *testing.T) {
	server := startFakeCollectorServer(t, engineFixture)
	client := tests.New(t)
	user := client.Create(factories.User)
	host := client.Create(factories.Host, func(h *models.Host) {
		h.Name = "testbox"
		h.Address = "127.0.0.1"
		h.Port = server.port
		h.Username = "tester"
		h.KeyPath = &server.keyPath
	})
	first := client.Create(factories.Service, func(s *models.Service) {
		s.HostID = host.ID
		s.Name = "caddy.service"
		s.State = "running"
	})
	second := client.Create(factories.Service, func(s *models.Service) {
		s.HostID = host.ID
		s.Name = "worker.service"
		s.State = "stopped"
	})

	client.ActingAs(&user).PostJSON("/api/apps", map[string]any{
		"name":        "Portal",
		"description": "front door",
		"icon":        "globe",
		"url":         "https://example.com",
		"service_ids": []int64{first.ID, second.ID},
	}).
		AssertOK().
		AssertJSONPathWhere("id", func(id int64) bool { return id > 0 })

	client.ActingAs(&user).GetJSON("/api/apps").
		AssertOK().
		AssertJSONPath("apps.0.name", "Portal").
		AssertJSONPath("apps.0.state", "partial").
		AssertJSONCount("apps.0.services", 2).
		AssertJSONPath("apps.0.services.0.label", "caddy")

	app, err := model.Query[models.App]().WhereEq("name", "Portal").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).PatchJSON(fmt.Sprintf("/api/apps/%d", app.ID), map[string]any{
		"service_ids": []int64{second.ID},
	}).AssertOK()

	client.ActingAs(&user).GetJSON("/api/apps").
		AssertOK().
		AssertJSONCount("apps.0.services", 1).
		AssertJSONPath("apps.0.services.0.name", "worker.service").
		AssertJSONPath("apps.0.state", "stopped")

	// Stop runs in reverse order; with one service just assert the result.
	var actionBody struct {
		OK      bool `json:"ok"`
		Results []struct {
			Service string `json:"service"`
			OK      bool   `json:"ok"`
		} `json:"results"`
	}
	resp := client.ActingAs(&user).PostJSON(fmt.Sprintf("/api/apps/%d/action", app.ID), map[string]any{
		"action": "stop",
	}).AssertOK()
	actionBody = resp.JSON[struct {
		OK      bool `json:"ok"`
		Results []struct {
			Service string `json:"service"`
			OK      bool   `json:"ok"`
		} `json:"results"`
	}]()
	if !actionBody.OK || len(actionBody.Results) != 1 || actionBody.Results[0].Service != "worker.service" {
		t.Errorf("app action body = %+v", actionBody)
	}

	client.ActingAs(&user).PostJSON("/api/apps", map[string]any{
		"name": "Bad URL", "url": "not a url",
	}).AssertStatus(422)

	client.AssertDatabaseHas("audits", db.Values{"action": "app.stop", "target": "Portal"})

	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/api/apps/%d", app.ID)).AssertOK()
	client.AssertDatabaseMissing("apps", db.Values{"id": app.ID})
	client.AssertDatabaseMissing("app_services", db.Values{"app_id": app.ID})
}
