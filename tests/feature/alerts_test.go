package feature_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/alerts"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

type webhookCapture struct {
	mu     sync.Mutex
	bodies []map[string]any
}

func (c *webhookCapture) server() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(data, &body)

		c.mu.Lock()
		c.bodies = append(c.bodies, body)
		c.mu.Unlock()
	}))
}

func (c *webhookCapture) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return len(c.bodies)
}

func (c *webhookCapture) content(i int) string {
	c.mu.Lock()
	defer c.mu.Unlock()

	content, _ := c.bodies[i]["content"].(string)
	return content
}

func TestDispatchRecordsChannelEvents(t *testing.T) {
	capture := &webhookCapture{}
	server := capture.server()
	defer server.Close()

	client := tests.New(t)
	client.Create(factories.AlertChannel, func(ch *models.AlertChannel) {
		ch.Name = "ops discord"
		ch.Kind = "discord"
		ch.Config = fmt.Sprintf(`{"url":%q}`, server.URL)
		ch.Enabled = true
	})
	client.Create(factories.AlertChannel, func(ch *models.AlertChannel) {
		ch.Name = "disabled"
		ch.Kind = "discord"
		ch.Config = fmt.Sprintf(`{"url":%q}`, server.URL)
		ch.Enabled = false
	})

	count, err := alerts.Dispatch(client.Context(), "Title", "Body", nil)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("Dispatch count = %d, want 1 enabled channel", count)
	}

	client.AssertDatabaseHas("alert_events", db.Values{
		"subject": "ops discord", "message": "Title", "ok": true,
	})
	if capture.count() != 1 || capture.content(0) != "**Title**\nBody" {
		t.Errorf("captured = %d bodies, first content %q", capture.count(), capture.content(0))
	}
}

func TestIncidentAlertsDownRecoveredAndCooldown(t *testing.T) {
	capture := &webhookCapture{}
	webhook := capture.server()
	defer webhook.Close()

	var failing atomic.Bool
	failing.Store(true)
	flap := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if failing.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, "ok")
	}))
	defer flap.Close()

	client := tests.New(t, laraveltest.Env(map[string]string{"DASHBOARD_URL": "https://home.usrarama.eu.org/"}))
	client.Create(factories.AlertChannel, func(ch *models.AlertChannel) {
		ch.Name = "ops"
		ch.Kind = "discord"
		ch.Config = fmt.Sprintf(`{"url":%q}`, webhook.URL)
		ch.Enabled = true
	})
	check := client.Create(factories.Check, func(c *models.Check) {
		c.Name = "web health"
		c.Type = "http"
		c.Target = flap.URL + "/health"
		c.Method = "GET"
		c.IntervalS = 60
		c.TimeoutS = 5
		c.Enabled = true
	})
	svc := services.From(client.Context())
	runNow := func() {
		if _, _, err := svc.Engine.RunCheckNow(client.Context(), check.ID); err != nil {
			t.Fatal(err)
		}
	}

	runNow()
	runNow()
	runNow()
	if capture.count() != 1 {
		t.Fatalf("captured after 3 failures = %d, want 1 down alert", capture.count())
	}
	down := capture.content(0)
	for _, want := range []string{
		"🔴 web health is down",
		"Target: " + flap.URL + "/health",
		"Cause: HTTP 500",
		"Dashboard: https://home.usrarama.eu.org/",
		"Action: Open the dashboard, then SSH in and check the service (systemctl status / docker ps).",
	} {
		if !strings.Contains(down, want) {
			t.Errorf("down alert missing %q:\n%s", want, down)
		}
	}

	failing.Store(false)
	runNow()
	if capture.count() != 2 {
		t.Fatalf("captured after recovery = %d, want 2", capture.count())
	}
	if recovered := capture.content(1); !strings.Contains(recovered, "✅ web health recovered") || !strings.Contains(recovered, "No action needed.") {
		t.Errorf("recovered alert = %q", recovered)
	}

	// Reopen within the cooldown: incident opens in DB but no new alerts.
	failing.Store(true)
	runNow()
	runNow()
	runNow()
	client.AssertDatabaseHas("incidents", db.Values{"check_id": check.ID, "state": "open"})
	if capture.count() != 2 {
		t.Errorf("captured after suppressed reopen = %d, want 2 (cooldown)", capture.count())
	}

	failing.Store(false)
	runNow()
	if capture.count() != 2 {
		t.Errorf("captured after suppressed recovery = %d, want 2 (cooldown)", capture.count())
	}
}

const thresholdFixture = "meta\thostname\ttestbox\n" +
	"meta\tmem_total\t8000\n" +
	"meta\tmem_avail\t4000\n" +
	"meta\tmanager\tsystemd\n" +
	"meta\tts\t1733400000\n" +
	"disk\t/\t100000\t40000\t60000\n" +
	"unit\tcaddy.service\tactive\trunning\n"

func TestThresholdRuleFiresOncePerCooldown(t *testing.T) {
	capture := &webhookCapture{}
	webhook := capture.server()
	defer webhook.Close()

	fake := startFakeCollectorServer(t, thresholdFixture)
	client := tests.New(t)
	client.Create(factories.AlertChannel, func(ch *models.AlertChannel) {
		ch.Name = "ops"
		ch.Kind = "discord"
		ch.Config = fmt.Sprintf(`{"url":%q}`, webhook.URL)
		ch.Enabled = true
	})
	client.Create(factories.AlertRule, func(r *models.AlertRule) {
		r.Name = "mem high"
		r.Metric = "mem_pct"
		r.Op = ">"
		r.Threshold = 40
		r.CooldownS = 300
		r.Enabled = true
	})
	host := client.Create(factories.Host, func(h *models.Host) {
		h.Name = "testbox"
		h.Address = "127.0.0.1"
		h.Port = fake.port
		h.Username = "tester"
		h.KeyPath = &fake.keyPath
	})

	svc := services.From(client.Context())
	svc.Engine.CollectHost(client.Context(), host)

	if capture.count() != 1 {
		t.Fatalf("captured = %d, want 1 threshold alert", capture.count())
	}
	content := capture.content(0)
	if !strings.Contains(content, "🟠 testbox Memory 50.0%") || !strings.Contains(content, "threshold > 40%") {
		t.Errorf("threshold alert = %q", content)
	}
	client.AssertDatabaseHas("alert_events", db.Values{
		"subject": fmt.Sprintf("host:%d", host.ID), "ok": true,
	})

	svc.Engine.CollectHost(client.Context(), host)
	if capture.count() != 1 {
		t.Errorf("captured after second collect = %d, want 1 (cooldown)", capture.count())
	}
}

func TestThresholdRuleNotBreached(t *testing.T) {
	capture := &webhookCapture{}
	webhook := capture.server()
	defer webhook.Close()

	fake := startFakeCollectorServer(t, thresholdFixture)
	client := tests.New(t)
	client.Create(factories.AlertChannel, func(ch *models.AlertChannel) {
		ch.Name = "ops"
		ch.Kind = "discord"
		ch.Config = fmt.Sprintf(`{"url":%q}`, webhook.URL)
		ch.Enabled = true
	})
	client.Create(factories.AlertRule, func(r *models.AlertRule) {
		r.Name = "cpu high"
		r.Metric = "cpu_pct"
		r.Op = ">"
		r.Threshold = 90
		r.CooldownS = 300
		r.Enabled = true
	})
	host := client.Create(factories.Host, func(h *models.Host) {
		h.Name = "testbox"
		h.Address = "127.0.0.1"
		h.Port = fake.port
		h.Username = "tester"
		h.KeyPath = &fake.keyPath
	})

	svc := services.From(client.Context())
	svc.Engine.CollectHost(client.Context(), host)

	if capture.count() != 0 {
		t.Errorf("captured = %d, want 0 when not breached", capture.count())
	}
}
