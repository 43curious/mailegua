package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("reservation-reminders", func(ctx context.Context) error {
		_, err := actions.SendReminders(ctx)

		return err
	}).EveryFifteenMinutes()
}
