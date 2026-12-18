package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addReturnChecks records how each unit came back: scanned, or checked in by hand because
// its label would not scan, in which case the unit is flagged until the label is replaced.
func addReturnChecks(ctx context.Context) error {
	if err := schema.Alter(ctx, "items", func(table *schema.Blueprint) {
		table.Timestamp("label_damaged_at").Nullable()
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "reservation_items", func(table *schema.Blueprint) {
		table.Boolean("returned_by_hand").Default(false)
	})
}
