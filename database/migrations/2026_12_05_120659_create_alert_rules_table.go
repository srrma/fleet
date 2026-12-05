package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAlertRulesTable(ctx context.Context) error {
	return schema.Create(ctx, "alert_rules", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("metric")
		table.String("op").Default(">")
		table.Float("threshold")
		table.String("channel_ids").Default("")
		table.Boolean("enabled").Default(true)
		table.Integer("cooldown_s").Default(300)
		table.Timestamps()
	})
}
