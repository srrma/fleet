package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createServicesTable(ctx context.Context) error {
	return schema.Create(ctx, "services", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("host_id").Constrained().CascadeOnDelete()
		table.String("manager")
		table.String("name")
		table.String("display_name").Nullable()
		table.String("grp").Default("services")
		table.Boolean("hidden").Default(false)
		table.Boolean("pinned").Default(false)
		table.String("notes").Default("")
		table.String("state").Default("unknown")
		table.String("sub_state").Default("")
		table.Boolean("enabled").Nullable()
		table.Timestamps()

		table.Unique("host_id", "manager", "name")
	})
}
