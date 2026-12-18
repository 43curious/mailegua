package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSpacesTable(ctx context.Context) error {
	return schema.Create(ctx, "spaces", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("kind").Index()
		table.String("location").Nullable()
		table.Integer("capacity").Default(0)
		table.Text("description").Nullable()
		table.Boolean("requires_approval").Default(false)
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
}
