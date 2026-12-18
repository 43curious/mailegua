package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// Today returns the bounds of the current day in the application's timezone.
func Today(ctx context.Context) (start, end time.Time) {
	now := date.Now(ctx).In(services.From(ctx).Timezone)
	start = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	return start, start.AddDate(0, 0, 1)
}

// Agenda is the desk's to-do list for the day.
type Agenda struct {
	// Pickups are loans to prepare and hand out today, including ones already handed out today.
	Pickups []models.Reservation `json:"pickups"`
	// Returns are loans due back today or earlier, including ones that came back today.
	Returns []models.Reservation `json:"returns"`
}

func TodaysAgenda(ctx context.Context) (Agenda, error) {
	start, end := Today(ctx)
	now := date.Now(ctx)

	pickups, err := model.Query[models.Reservation]().
		With("user", "items.item.product", "module").
		WhereEq("kind", models.KindMaterial).
		WhereGroup(func(q *model.Builder[models.Reservation]) *model.Builder[models.Reservation] {
			return q.WhereGroup(func(q *model.Builder[models.Reservation]) *model.Builder[models.Reservation] {
				return q.WhereEq("status", models.StatusApproved).WhereLt("starts_at", end).WhereGt("ends_at", now)
			}).OrWhereGe("checked_out_at", start)
		}).
		OrderBy("starts_at").
		Limit(200).
		Get(ctx)
	if err != nil {
		return Agenda{}, err
	}

	returns, err := model.Query[models.Reservation]().
		With("user", "items.item.product", "module").
		WhereEq("kind", models.KindMaterial).
		WhereGroup(func(q *model.Builder[models.Reservation]) *model.Builder[models.Reservation] {
			return q.WhereGroup(func(q *model.Builder[models.Reservation]) *model.Builder[models.Reservation] {
				return q.WhereEq("status", models.StatusCheckedOut).WhereLt("ends_at", end)
			}).OrWhereGroup(func(q *model.Builder[models.Reservation]) *model.Builder[models.Reservation] {
				return q.WhereEq("status", models.StatusReturned).WhereGe("returned_at", start)
			})
		}).
		OrderBy("ends_at").
		Limit(200).
		Get(ctx)
	if err != nil {
		return Agenda{}, err
	}

	return Agenda{Pickups: pickups, Returns: returns}, nil
}

// Prepare ticks a unit off (or back on) the list of material to get ready for pickup.
func Prepare(ctx context.Context, reservation *models.Reservation, itemID int64, prepared bool) error {
	if reservation.Kind != models.KindMaterial || reservation.Status != models.StatusApproved {
		return problem("item_id", "Onartutako eta oraindik eman gabeko erreserben materiala bakarrik presta daiteke.")
	}

	var at any
	if prepared {
		at = date.Now(ctx)
	}

	changed, err := model.Query[models.ReservationItem]().
		WhereEq("reservation_id", reservation.ID).
		WhereEq("item_id", itemID).
		Update(ctx, db.Values{"prepared_at": at})
	if err != nil {
		return err
	}
	if changed == 0 {
		return problem("item_id", "Unitate hau ez da erreserba honetakoa.")
	}

	return nil
}
