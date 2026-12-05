package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIncidentsTable(ctx context.Context) error {
	return schema.Create(ctx, "incidents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("check_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("service_id").Nullable().Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("cause").Default("")
		table.Timestamp("started_at")
		table.Timestamp("resolved_at").Nullable()
		table.String("state").Default("open")
		table.Timestamps()

		table.Index("state", "started_at")
	})
}
