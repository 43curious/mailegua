package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPreparedAtToReservationItemsTable(ctx context.Context) error {
	return schema.Alter(ctx, "reservation_items", func(table *schema.Blueprint) {
		table.Timestamp("prepared_at").Nullable()
	})
}
