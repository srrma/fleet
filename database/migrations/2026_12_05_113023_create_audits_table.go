package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditsTable(ctx context.Context) error {
	return schema.Create(ctx, "audits", func(table *schema.Blueprint) {
		table.ID()
		table.String("user")
		table.String("action")
		table.String("target").Default("")
		table.Text("detail").Default("")
		table.String("ip").Default("")
		table.Timestamps()
	})
}
