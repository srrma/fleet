package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAlertChannelsTable(ctx context.Context) error {
	return schema.Create(ctx, "alert_channels", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("kind")
		table.String("config").Default("{}")
		table.Boolean("enabled").Default(true)
		table.Timestamps()
	})
}
