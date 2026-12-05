package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("username").Unique()
		table.String("password")
		table.RememberToken()
		table.Timestamp("last_login_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
