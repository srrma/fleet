package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/services"
	"app/tests"
)

func TestFleetSettingsComeFromEnvironment(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SSH_KEY":        "/keys/id_test",
		"SAMPLE_MS":      "1234",
		"CHECK_TICK_MS":  "250",
		"RETENTION_DAYS": "30",
		"DASHBOARD_URL":  "https://dashboard.example/",
	}))

	fleet := services.From(client.Context()).Fleet

	if fleet.SSHKey != "/keys/id_test" {
		t.Errorf("SSHKey = %q, want /keys/id_test", fleet.SSHKey)
	}
	if fleet.SampleInterval != 1234*time.Millisecond {
		t.Errorf("SampleInterval = %v, want 1.234s", fleet.SampleInterval)
	}
	if fleet.CheckTick != 250*time.Millisecond {
		t.Errorf("CheckTick = %v, want 250ms", fleet.CheckTick)
	}
	if fleet.RetentionDays != 30 {
		t.Errorf("RetentionDays = %d, want 30", fleet.RetentionDays)
	}
	if fleet.DashboardURL != "https://dashboard.example/" {
		t.Errorf("DashboardURL = %q, want https://dashboard.example/", fleet.DashboardURL)
	}
}
