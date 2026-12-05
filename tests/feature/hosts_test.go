package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestHostCRUD(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/api/hosts", map[string]any{
		"name":     "alpha-1",
		"address":  "127.0.0.1",
		"port":     2222,
		"username": "ops",
		"tags":     "prod, edge",
		"enabled":  true,
	}).
		AssertOK().
		AssertJSONPathWhere("id", func(id int64) bool { return id > 0 })

	client.AssertDatabaseHas("hosts", db.Values{
		"name": "alpha-1", "address": "127.0.0.1", "port": int64(2222), "enabled": true,
	})
	client.AssertDatabaseHas("audits", db.Values{"user": user.Username, "action": "host.add", "target": "alpha-1"})

	client.ActingAs(&user).GetJSON("/api/hosts").
		AssertOK().
		AssertJSONPath("hosts.0.name", "alpha-1").
		AssertJSONPath("hosts.0.tags.0", "prod").
		AssertJSONPath("hosts.0.tags.1", "edge")

	// Duplicate name and invalid name.
	client.ActingAs(&user).PostJSON("/api/hosts", map[string]any{
		"name": "alpha-1", "address": "10.0.0.1", "username": "ops",
	}).AssertStatus(409)
	client.ActingAs(&user).PostJSON("/api/hosts", map[string]any{
		"name": "Bad Name!", "address": "10.0.0.1", "username": "ops",
	}).AssertStatus(422)

	host, err := model.Query[models.Host]().WhereEq("name", "alpha-1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Patch to disabled persists false.
	client.ActingAs(&user).PatchJSON(fmt.Sprintf("/api/hosts/%d", host.ID), map[string]any{
		"enabled": false,
		"notes":   "retiring soon",
	}).AssertOK().AssertJSON(map[string]any{"ok": true})

	updated, err := model.Find[models.Host](client.Context(), host.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Enabled || updated.Notes != "retiring soon" {
		t.Errorf("updated host = %+v, want disabled with notes", updated)
	}

	client.ActingAs(&user).PatchJSON("/api/hosts/999999", map[string]any{"notes": "x"}).AssertStatus(404)

	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/api/hosts/%d", host.ID)).
		AssertOK().
		AssertJSON(map[string]any{"ok": true})
	client.AssertDatabaseMissing("hosts", db.Values{"id": host.ID})
	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/api/hosts/%d", host.ID)).AssertStatus(404)
}

func TestHostShowAndSamples(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	host := client.Create(factories.Host, func(h *models.Host) {
		h.Name = "samplebox"
		h.Enabled = true
	})
	now := date.Now(client.Context())
	client.Create(factories.HostSample, func(s *models.HostSample) {
		s.HostID = host.ID
		s.TS = now.Add(-120 * time.Second).Unix()
		s.CPUPct = 10
		s.MemUsed = 1000
		s.MemTotal = 2000
	})
	client.Create(factories.HostSample, func(s *models.HostSample) {
		s.HostID = host.ID
		s.TS = now.Unix()
		s.CPUPct = 30
		s.MemUsed = 1500
		s.MemTotal = 2000
	})
	client.Create(factories.Service, func(s *models.Service) {
		s.HostID = host.ID
		s.Name = "caddy.service"
		s.State = "running"
		s.Hidden = false
	})
	client.Create(factories.Service, func(s *models.Service) {
		s.HostID = host.ID
		s.Name = "hidden.service"
		s.Hidden = true
	})

	client.ActingAs(&user).GetJSON(fmt.Sprintf("/api/hosts/%d", host.ID)).
		AssertOK().
		AssertJSONPath("host.name", "samplebox").
		AssertJSONPath("host.status", "unknown").
		AssertJSONPath("host.spark.1", 30.0).
		AssertJSONPath("host.sample.mem_pct", 75.0).
		AssertJSONPath("services.0.name", "caddy.service").
		AssertJSONCount("services", 1)

	client.ActingAs(&user).GetJSON(fmt.Sprintf("/api/hosts/%d/samples?hours=1&points=30", host.ID)).
		AssertOK().
		AssertJSONPath("bucket", int64(120)).
		AssertJSONPathWhere("samples", func(samples []map[string]any) bool { return len(samples) >= 1 })
}

func TestHostTestCollectAndLogs(t *testing.T) {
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

	var testBody struct {
		OK     bool   `json:"ok"`
		Output string `json:"output"`
	}
	resp := client.ActingAs(&user).PostJSON(fmt.Sprintf("/api/hosts/%d/test", host.ID), nil).AssertOK()
	testBody = resp.JSON[struct {
		OK     bool   `json:"ok"`
		Output string `json:"output"`
	}]()
	if !testBody.OK || !strings.Contains(testBody.Output, "testbox") {
		t.Errorf("test endpoint body = %+v", testBody)
	}

	var collectBody struct {
		Host *struct {
			Name string `json:"name"`
			OS   string `json:"os"`
		} `json:"host"`
	}
	resp = client.ActingAs(&user).PostJSON(fmt.Sprintf("/api/hosts/%d/collect", host.ID), nil).AssertOK()
	collectBody = resp.JSON[struct {
		Host *struct {
			Name string `json:"name"`
			OS   string `json:"os"`
		} `json:"host"`
	}]()
	if collectBody.Host == nil || collectBody.Host.OS != "Debian GNU/Linux 13 (trixie)" {
		t.Errorf("collect body = %+v", collectBody)
	}
	client.AssertDatabaseHas("host_samples", db.Values{"host_id": host.ID})

	var logsBody struct {
		Lines []string `json:"lines"`
		Code  int      `json:"code"`
	}
	resp = client.ActingAs(&user).GetJSON(fmt.Sprintf("/api/hosts/%d/logs?unit=caddy.service&lines=50", host.ID)).AssertOK()
	logsBody = resp.JSON[struct {
		Lines []string `json:"lines"`
		Code  int      `json:"code"`
	}]()
	if logsBody.Code != 0 || len(logsBody.Lines) == 0 {
		t.Errorf("logs body = %+v", logsBody)
	}

	client.ActingAs(&user).GetJSON(fmt.Sprintf("/api/hosts/%d/logs", host.ID)).AssertStatus(400)
}
