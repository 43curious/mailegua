package actions

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SendReminders warns owners a day before their reservation starts and once when a loan is overdue.
func SendReminders(ctx context.Context) (int, error) {
	now := date.Now(ctx)
	sent := 0
	var errs []error

	upcoming, err := model.Query[models.Reservation]().
		With("user").
		WhereEq("status", models.StatusApproved).
		WhereNull("reminded_at").
		WhereGt("starts_at", now).
		WhereLe("starts_at", now.Add(24*time.Hour)).
		Get(ctx)
	if err != nil {
		return sent, err
	}

	for i := range upcoming {
		reservation := &upcoming[i]
		changed, err := model.Query[models.Reservation]().
			WhereEq("id", reservation.ID).
			WhereNull("reminded_at").
			Update(ctx, db.Values{"reminded_at": now})
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if changed == 0 {
			continue
		}
		if err := notifyLoadedOwner(ctx, reservation, "reservation.reminder"); err != nil {
			errs = append(errs, err)
			continue
		}
		sent++
	}

	overdue, err := model.Query[models.Reservation]().
		With("user").
		WhereEq("status", models.StatusCheckedOut).
		WhereNull("overdue_notified_at").
		WhereLt("ends_at", now).
		Get(ctx)
	if err != nil {
		return sent, errors.Join(append(errs, err)...)
	}

	for i := range overdue {
		reservation := &overdue[i]
		changed, err := model.Query[models.Reservation]().
			WhereEq("id", reservation.ID).
			WhereNull("overdue_notified_at").
			Update(ctx, db.Values{"overdue_notified_at": now})
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if changed == 0 {
			continue
		}
		if err := notifyLoadedOwner(ctx, reservation, "reservation.overdue"); err != nil {
			errs = append(errs, err)
			continue
		}
		sent++
	}

	return sent, errors.Join(errs...)
}

func notifyLoadedOwner(ctx context.Context, reservation *models.Reservation, kind string) error {
	if reservation.User != nil {
		return NotifyReservation(ctx, reservation.User, kind, reservation, nil)
	}

	return notifyOwner(ctx, reservation, kind, nil)
}
