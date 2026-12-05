package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCheckSamplesTable(ctx context.Context) error {
	return schema.Create(ctx, "check_samples", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("check_id").Constrained().CascadeOnDelete()
		table.Integer("ts")
		table.Boolean("ok")
		table.Float("latency_ms").Nullable()
		table.Text("detail").Nullable()

		table.Index("check_id", "ts")
	})
}
