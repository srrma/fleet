package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHostSamplesTable(ctx context.Context) error {
	return schema.Create(ctx, "host_samples", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("host_id").Constrained().CascadeOnDelete()
		table.Integer("ts")
		table.Float("cpu_pct").Default(0)
		table.Float("load1").Default(0)
		table.Float("load5").Default(0)
		table.Float("load15").Default(0)
		table.Integer("mem_used").Default(0)
		table.Integer("mem_total").Default(0)
		table.Integer("swap_used").Default(0)
		table.Integer("swap_total").Default(0)
		table.Integer("disk_used").Default(0)
		table.Integer("disk_total").Default(0)
		table.Integer("net_rx").Default(0)
		table.Integer("net_tx").Default(0)
		table.Integer("uptime_s").Default(0)

		table.Index("host_id", "ts")
	})
}
