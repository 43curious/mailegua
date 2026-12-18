package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInventoryTables(ctx context.Context) error {
	err := schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("category").Index()
		table.Text("description").Nullable()
		table.JSON("components")
		table.Boolean("requires_approval").Default(false)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.Integer("number")
		table.String("code").Length(32).Unique()
		table.String("serial_number").Nullable()
		table.Date("purchased_on").Nullable()
		table.JSON("components")
		table.String("status").Default("available").Index()
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Unique("product_id", "number")
	})
}
