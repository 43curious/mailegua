package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createReservationMembersTable lets one reservation belong to a group: the reservation's
// user is the person responsible, and the members share it.
func createReservationMembersTable(ctx context.Context) error {
	return schema.Create(ctx, "reservation_members", func(table *schema.Blueprint) {
		table.ForeignID("reservation_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()

		table.Unique("reservation_id", "user_id")
	})
}
