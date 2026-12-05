package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createServiceSamplesTable(ctx context.Context) error {
	return schema.Create(ctx, "service_samples", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("service_id").Constrained().CascadeOnDelete()
		table.Integer("ts")
		table.String("state")

		table.Index("service_id", "ts")
	})
}
