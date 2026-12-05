package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHostsTable(ctx context.Context) error {
	return schema.Create(ctx, "hosts", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("address")
		table.Integer("port").Default(22)
		table.String("username")
		table.String("key_path").Nullable()
		table.String("tags").Default("")
		table.Text("notes").Default("")
		table.Boolean("enabled").Default(true)
		table.String("os").Nullable()
		table.String("kernel").Nullable()
		table.String("virt").Nullable()
		table.String("cpu_model").Nullable()
		table.Integer("cores").Nullable()
		table.Integer("mem_total").Nullable()
		table.Integer("disk_total").Nullable()
		table.Integer("uptime_s").Nullable()
		table.String("manager").Default("systemd")
		table.Timestamp("last_ok_at").Nullable()
		table.Text("last_error").Nullable()
		table.Timestamps()
	})
}
