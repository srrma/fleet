package commands

import (
	"context"
	"encoding/json"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// Settings prints the effective fleet configuration as JSON.
type Settings struct{}

func (*Settings) Name() string        { return "settings" }
func (*Settings) Description() string { return "Show fleet configuration" }

func (*Settings) Run(ctx context.Context, c *console.Console) error {
	svc := services.From(ctx)
	hostCount, err := model.Query[models.Host]().Count(ctx)
	if err != nil {
		return err
	}

	payload := map[string]any{
		"version":        services.Version,
		"db":             config.From(ctx).Database.URL,
		"ssh_key":        svc.Fleet.SSHKey,
		"sample_ms":      svc.Fleet.SampleInterval.Milliseconds(),
		"retention_days": models.RetentionDays(ctx, svc.Fleet.RetentionDays),
		"hosts":          hostCount,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}

	c.Line(string(data))

	return nil
}
