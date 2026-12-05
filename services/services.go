package services

import (
	"context"
	"os"
	"path/filepath"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/collector"
	"app/engine"
	"app/events"
)

// Version is the fleet application version, reported by /api/health.
const Version = "0.1.0"

type Services struct {
	Fleet  FleetSettings
	SSH    *collector.Pool
	Events *events.Hub
	Engine *engine.Engine
}

// FleetSettings holds fleet-hub's deployment settings that have no framework
// equivalent. Framework settings (server host/port, database, session) stay
// in config.Config and are set through .env variables.
type FleetSettings struct {
	SSHKey         string
	SampleInterval time.Duration
	CheckTick      time.Duration
	RetentionDays  int
	DashboardURL   string
}

func New(env *config.Env, app *laravel.App) Services {
	home, _ := os.UserHomeDir()
	fleet := FleetSettings{
		SSHKey:         env.String("SSH_KEY", filepath.Join(home, ".ssh", "id_ed25519")),
		SampleInterval: time.Duration(env.Int("SAMPLE_MS", 10_000)) * time.Millisecond,
		CheckTick:      time.Duration(env.Int("CHECK_TICK_MS", 5_000)) * time.Millisecond,
		RetentionDays:  env.Int("RETENTION_DAYS", 14),
		DashboardURL:   env.String("DASHBOARD_URL", "https://home.usrarama.eu.org/"),
	}

	hub := events.NewHub()
	pool := collector.NewPool(fleet.SSHKey)

	return Services{
		Fleet:  fleet,
		SSH:    pool,
		Events: hub,
		Engine: engine.New(pool, hub, fleet.SampleInterval, fleet.CheckTick, fleet.RetentionDays, fleet.DashboardURL),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
