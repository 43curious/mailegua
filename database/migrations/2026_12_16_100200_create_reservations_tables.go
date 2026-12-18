package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createReservationsTables(ctx context.Context) error {
	err := schema.Create(ctx, "reservations", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(16).Unique()
		table.String("kind").Index()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("space_id").Nullable().Constrained().CascadeOnDelete()
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.String("status").Index()
		table.String("module").Nullable()
		table.Text("notes").Nullable()
		table.ForeignID("reviewed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.Text("review_note").Nullable()
		table.Timestamp("checked_out_at").Nullable()
		table.Timestamp("returned_at").Nullable()
		table.Timestamp("reminded_at").Nullable()
		table.Timestamp("overdue_notified_at").Nullable()
		table.Timestamps()

		table.Index("starts_at", "ends_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "reservation_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("reservation_id").Constrained().CascadeOnDelete()
		table.ForeignID("item_id").Constrained().CascadeOnDelete()
		table.Timestamp("checked_out_at").Nullable()
		table.Timestamp("returned_at").Nullable()
		table.Timestamps()

		table.Unique("reservation_id", "item_id")
	})
}
