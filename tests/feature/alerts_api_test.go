package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAlertChannelsAPI(t *testing.T) {
	capture := &webhookCapture{}
	server := capture.server()
	defer server.Close()

	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/api/alerts/channels", map[string]any{
		"name":   "ops",
		"kind":   "discord",
		"config": map[string]any{"url": server.URL},
	}).
		AssertOK().
		AssertJSONPathWhere("id", func(id int64) bool { return id > 0 })

	channel, err := model.Query[models.AlertChannel]().WhereEq("name", "ops").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).PostJSON(fmt.Sprintf("/api/alerts/channels/%d/test", channel.ID), nil).
		AssertOK().
		AssertJSON(map[string]any{"ok": true})
	if capture.count() != 1 || capture.content(0) != "**Fleet test**\nThis is a test notification from Fleet." {
		t.Errorf("captured = %d, first = %q", capture.count(), capture.content(0))
	}
	client.AssertDatabaseHas("alert_events", db.Values{"subject": "ops", "message": "test notification", "ok": true})

	// Patching to disabled persists (db default omission regression).
	client.ActingAs(&user).PatchJSON(fmt.Sprintf("/api/alerts/channels/%d", channel.ID), map[string]any{
		"enabled": false,
	}).AssertOK()
	updated, err := model.Find[models.AlertChannel](client.Context(), channel.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Enabled {
		t.Error("channel still enabled after patch")
	}

	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/api/alerts/channels/%d", channel.ID)).
		AssertOK().
		AssertJSON(map[string]any{"ok": true})
	client.AssertDatabaseMissing("alert_channels", db.Values{"id": channel.ID})

	// fleet-hub deletes are idempotent: missing id still ok.
	client.ActingAs(&user).DeleteJSON("/api/alerts/channels/999999").
		AssertOK().
		AssertJSON(map[string]any{"ok": true})

	client.ActingAs(&user).PostJSON("/api/alerts/channels", map[string]any{
		"name": "bad", "kind": "carrier", "config": map[string]any{},
	}).AssertStatus(422)
	client.ActingAs(&user).PostJSON("/api/alerts/channels/999999/test", nil).AssertStatus(404)
}

func TestAlertRulesAndEventsAPI(t *testing.T) {
	capture := &webhookCapture{}
	server := capture.server()
	defer server.Close()

	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.AlertChannel, func(ch *models.AlertChannel) {
		ch.Name = "ops"
		ch.Kind = "webhook"
		ch.Config = fmt.Sprintf(`{"url":%q}`, server.URL)
		ch.Enabled = true
	})

	client.ActingAs(&user).PostJSON("/api/alerts/rules", map[string]any{
		"name":       "mem high",
		"metric":     "mem_pct",
		"op":         ">",
		"threshold":  40,
		"cooldown_s": 300,
	}).
		AssertOK().
		AssertJSONPathWhere("id", func(id int64) bool { return id > 0 })

	rule, err := model.Query[models.AlertRule]().WhereEq("name", "mem high").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if rule.Threshold != 40 || rule.Op != ">" {
		t.Errorf("rule = %+v", rule)
	}

	client.ActingAs(&user).PatchJSON(fmt.Sprintf("/api/alerts/rules/%d", rule.ID), map[string]any{
		"threshold": 55,
	}).AssertOK()

	client.ActingAs(&user).GetJSON("/api/alerts/rules").
		AssertOK().
		AssertJSONPath("rules.0.threshold", 55.0)

	// POST /alerts/test sends to enabled channels without recording events.
	client.ActingAs(&user).PostJSON("/api/alerts/test", nil).
		AssertOK().
		AssertJSONPath("results.0.channel", "ops").
		AssertJSONPath("results.0.ok", true)
	if capture.count() != 1 {
		t.Errorf("captured = %d, want 1 from test-all", capture.count())
	}

	now := date.Now(client.Context())
	client.Create(factories.AlertEvent, func(e *models.AlertEvent) {
		e.Subject = "old"
		e.TS = now.Add(-time.Minute).Unix()
	})
	client.Create(factories.AlertEvent, func(e *models.AlertEvent) {
		e.Subject = "newest"
		e.TS = now.Unix()
	})

	client.ActingAs(&user).GetJSON("/api/alerts/events?limit=1").
		AssertOK().
		AssertJSONCount("events", 1).
		AssertJSONPath("events.0.subject", "newest")

	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/api/alerts/rules/%d", rule.ID)).AssertOK()
	client.AssertDatabaseMissing("alert_rules", db.Values{"id": rule.ID})
}
