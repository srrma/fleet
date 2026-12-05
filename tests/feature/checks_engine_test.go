package feature_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

const engineFixtureJournaldRecovered = "meta\thostname\ttestbox\n" +
	"meta\tos\tDebian GNU/Linux 13 (trixie)\n" +
	"meta\tmanager\tsystemd\n" +
	"meta\tts\t1733400020\n" +
	"disk\t/\t100000\t40000\t60000\n" +
	"unit\tcaddy.service\tactive\trunning\n" +
	"unit\tsystemd-journald.service\tactive\trunning\n" +
	"super\tworker\tRUNNING\t4242\n"

func TestCheckFailuresOpenIncidentAfterThreshold(t *testing.T) {
	var failing atomic.Bool
	failing.Store(true)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if failing.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, "ok")
	}))
	defer server.Close()

	client := tests.New(t)
	check := client.Create(factories.Check, func(c *models.Check) {
		c.Name = "web health"
		c.Type = "http"
		c.Target = server.URL + "/health"
		c.Method = "GET"
		c.IntervalS = 60
		c.TimeoutS = 5
		c.Enabled = true
	})
	svc := services.From(client.Context())

	runNow := func() {
		result, found, err := svc.Engine.RunCheckNow(client.Context(), check.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !found {
			t.Fatal("check not found")
		}
		_ = result
	}
	incidentCount := func() int {
		n, err := model.Query[models.Incident]().WhereEq("check_id", check.ID).Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	runNow()
	runNow()
	if got := incidentCount(); got != 0 {
		t.Fatalf("incidents after 2 failures = %d, want 0 (flap damping)", got)
	}

	runNow()
	if got := incidentCount(); got != 1 {
		t.Fatalf("incidents after 3 failures = %d, want 1", got)
	}
	client.AssertDatabaseHas("incidents", db.Values{
		"check_id": check.ID, "kind": "check", "state": "open",
		"cause": "web health: HTTP 500",
	})

	// Further failures do not duplicate the open incident.
	runNow()
	if got := incidentCount(); got != 1 {
		t.Fatalf("incidents after 4th failure = %d, want still 1", got)
	}

	// Recovery resolves it and resets the streak.
	incident, err := model.Query[models.Incident]().WhereEq("check_id", check.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	failing.Store(false)
	runNow()

	resolved, err := model.Find[models.Incident](client.Context(), incident.ID)
	if err != nil {
		t.Fatal(err)
	}
	if resolved.State != "resolved" || resolved.ResolvedAt == nil {
		t.Errorf("incident after recovery = %+v, want resolved with resolved_at", resolved)
	}

	// One new failure after recovery does not reopen (streak was reset).
	failing.Store(true)
	runNow()
	client.AssertDatabaseMissing("incidents", db.Values{"check_id": check.ID, "state": "open"})
}

func TestEngineTickRunsDueChecks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "ok")
	}))
	defer server.Close()

	client := tests.New(t)
	lastRun := date.Now(client.Context()).Add(-2 * time.Hour)
	check := client.Create(factories.Check, func(c *models.Check) {
		c.Name = "tick health"
		c.Type = "http"
		c.Target = server.URL + "/health"
		c.Method = "GET"
		c.IntervalS = 60
		c.TimeoutS = 5
		c.Enabled = true
		c.LastRunAt = &lastRun
	})

	if err := client.Tick("engine"); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("check_samples", db.Values{"check_id": check.ID, "ok": true})
}

func TestServiceFailureOpensAndResolvesIncident(t *testing.T) {
	server := startFakeCollectorServer(t, engineFixture)
	client := tests.New(t)
	host := client.Create(factories.Host, func(h *models.Host) {
		h.Name = "testbox"
		h.Address = "127.0.0.1"
		h.Port = server.port
		h.Username = "tester"
		h.KeyPath = &server.keyPath
	})

	svc := services.From(client.Context())
	svc.Engine.CollectHost(client.Context(), host)

	client.AssertDatabaseHas("incidents", db.Values{
		"kind": "service", "state": "open",
		"cause": "systemd-journald.service entered failed",
	})

	// Unchanged failed state does not duplicate the incident.
	svc.Engine.CollectHost(client.Context(), host)
	n, err := model.Query[models.Incident]().WhereEq("kind", "service").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("service incidents = %d, want 1", n)
	}

	server.setOutput(engineFixtureJournaldRecovered)
	svc.Engine.CollectHost(client.Context(), host)

	client.AssertDatabaseMissing("incidents", db.Values{"kind": "service", "state": "open"})
	client.AssertDatabaseHas("incidents", db.Values{"kind": "service", "state": "resolved"})
}

func TestEnginePruneDeletesOldCheckSamples(t *testing.T) {
	client := tests.New(t)
	check := client.Create(factories.Check)
	now := date.Now(client.Context())

	oldSample := client.Create(factories.CheckSample, func(s *models.CheckSample) {
		s.CheckID = check.ID
		s.TS = now.AddDate(0, 0, -30).Unix()
	})
	newSample := client.Create(factories.CheckSample, func(s *models.CheckSample) {
		s.CheckID = check.ID
		s.TS = now.AddDate(0, 0, -1).Unix()
	})

	svc := services.From(client.Context())
	if err := svc.Engine.Prune(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("check_samples", db.Values{"id": oldSample.ID})
	client.AssertDatabaseHas("check_samples", db.Values{"id": newSample.ID})
}
