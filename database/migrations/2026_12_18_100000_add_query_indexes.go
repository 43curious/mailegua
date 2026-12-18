package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addQueryIndexes(ctx context.Context) error {
	if err := schema.Alter(ctx, "reservation_items", func(table *schema.Blueprint) {
		table.Index("item_id", "returned_at")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "reservations", func(table *schema.Blueprint) {
		table.Index("space_id", "status", "starts_at")
		table.Index("user_id")
		table.Index("status", "ends_at")
		table.Index("checked_out_at")
		table.Index("returned_at")
		table.Index("module_id")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "reservation_members", func(table *schema.Blueprint) {
		table.Index("user_id")
	})
}
