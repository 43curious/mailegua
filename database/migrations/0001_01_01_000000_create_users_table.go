package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.String("role").Default("ikaslea").Index()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.String("api_token").Length(64).Nullable().Unique()
		table.RememberToken()
		table.Timestamps()
	})
}
