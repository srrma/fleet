package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAlertEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "alert_events", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("rule_id").Nullable()
		table.String("subject")
		table.Text("message").Default("")
		table.Integer("ts")
		table.Boolean("ok")
		table.String("error").Nullable()

		table.Index("ts")
	})
}
