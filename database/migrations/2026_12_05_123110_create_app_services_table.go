package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAppServicesTable(ctx context.Context) error {
	return schema.Create(ctx, "app_services", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("app_id").Constrained().CascadeOnDelete()
		table.ForeignID("service_id").Constrained().CascadeOnDelete()
		table.Integer("position").Default(0)

		table.Unique("app_id", "service_id")
	})
}
