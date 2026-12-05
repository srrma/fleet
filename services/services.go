package services

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/collector"
	"app/engine"
	"app/events"
	"app/models"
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

	if raw := env.String("SEED_HOSTS", ""); raw != "" {
		seedHostsFromEnv(app, raw)
	}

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

type seedHost struct {
	Name     string  `json:"name"`
	Address  string  `json:"address"`
	Port     int64   `json:"port"`
	Username string  `json:"username"`
	KeyPath  *string `json:"key_path"`
	Tags     string  `json:"tags"`
	Notes    string  `json:"notes"`
}

// seedHostsFromEnv inserts SEED_HOSTS rows on startup when the hosts table
// exists and is still empty, matching fleet-hub's deployment seeding...
func seedHostsFromEnv(app *laravel.App, raw string) {
	var hosts []seedHost
	if err := json.Unmarshal([]byte(raw), &hosts); err != nil {
		slog.Error("SEED_HOSTS invalid", "error", err)
		return
	}

	ctx := app.Context(context.Background())
	exists, err := schema.HasTable(ctx, "hosts")
	if err != nil || !exists {
		return
	}

	count, err := model.Query[models.Host]().Count(ctx)
	if err != nil || count > 0 {
		return
	}

	for _, seed := range hosts {
		port := seed.Port
		if port == 0 {
			port = 22
		}
		host := models.Host{
			Name:     seed.Name,
			Address:  seed.Address,
			Port:     port,
			Username: seed.Username,
			KeyPath:  seed.KeyPath,
			Tags:     seed.Tags,
			Notes:    seed.Notes,
			Enabled:  true,
			Manager:  "systemd",
		}
		if err := model.Create(ctx, &host); err != nil {
			slog.Error("seeding host", "host", seed.Name, "error", err)
		}
	}
}
