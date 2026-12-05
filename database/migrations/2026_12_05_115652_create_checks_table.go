package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChecksTable(ctx context.Context) error {
	return schema.Create(ctx, "checks", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.ForeignID("host_id").Nullable().Constrained().NullOnDelete()
		table.String("type")
		table.String("target")
		table.String("method").Default("GET")
		table.String("expect_status").Default("")
		table.Text("expect_body").Default("")
		table.Integer("interval_s").Default(60)
		table.Integer("timeout_s").Default(8)
		table.Boolean("enabled").Default(true)
		table.String("grp").Default("services")
		table.Timestamp("last_run_at").Nullable()
		table.Boolean("last_ok").Nullable()
		table.Float("last_latency_ms").Nullable()
		table.Text("last_detail").Nullable()
		table.Timestamps()
	})
}
