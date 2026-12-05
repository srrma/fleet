package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAppsTable(ctx context.Context) error {
	return schema.Create(ctx, "apps", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("description").Default("")
		table.String("icon").Default("box")
		table.String("url").Default("")
		table.Timestamps()
	})
}
