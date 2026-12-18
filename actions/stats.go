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

type Count struct {
	Name  string `json:"name"`
	Total int64  `json:"total"`
}

type Day struct {
	Date     string `json:"date"`
	Material int    `json:"material"`
	Space    int    `json:"space"`
}

type Statistics struct {
	ActiveLoans    int     `json:"active_loans"`
	Overdue        int     `json:"overdue"`
	PendingReviews int     `json:"pending_reviews"`
	StartingToday  int     `json:"starting_today"`
	Items          int     `json:"items"`
	InMaintenance  int     `json:"in_maintenance"`
	Users          int     `json:"users"`
	TopProducts    []Count `json:"top_products"`
	TopSpaces      []Count `json:"top_spaces"`
	ByRole         []Count `json:"by_role"`
	ByModule       []Count `json:"by_module"`
	Days           []Day   `json:"days"`
	WindowDays     int     `json:"window_days"`
}

const statsWindow = 30

// Stats summarises how the material and the spaces were used over the last 30 days.
func Stats(ctx context.Context) (Statistics, error) {
	now := date.Now(ctx)
	tz := services.From(ctx).Timezone
	since := now.AddDate(0, 0, -statsWindow).UTC()
	todayStart := startOfDay(now.In(tz))

	stats := Statistics{WindowDays: statsWindow}
	var err error

	counts := []struct {
		target *int
		query  func() (int, error)
	}{
		{&stats.ActiveLoans, func() (int, error) {
			return model.Query[models.Reservation]().WhereEq("status", models.StatusCheckedOut).Count(ctx)
		}},
		{&stats.Overdue, func() (int, error) {
			return model.Query[models.Reservation]().WhereEq("status", models.StatusCheckedOut).WhereLt("ends_at", now).Count(ctx)
		}},
		{&stats.PendingReviews, func() (int, error) {
			return model.Query[models.Reservation]().WhereEq("status", models.StatusPending).Count(ctx)
		}},
		{&stats.StartingToday, func() (int, error) {
			return model.Query[models.Reservation]().
				WhereIn("status", models.BlockingStatuses).
				WhereGe("starts_at", todayStart.UTC()).
				WhereLt("starts_at", todayStart.AddDate(0, 0, 1).UTC()).
				Count(ctx)
		}},
		{&stats.Items, func() (int, error) {
			return model.Query[models.Item]().WhereNe("status", models.ItemRetired).Count(ctx)
		}},
		{&stats.InMaintenance, func() (int, error) {
			return model.Query[models.Item]().WhereEq("status", models.ItemMaintenance).Count(ctx)
		}},
		{&stats.Users, func() (int, error) { return model.Query[models.User]().Count(ctx) }},
	}
	for _, c := range counts {
		if *c.target, err = c.query(); err != nil {
			return stats, err
		}
	}

	booked := `r.status not in ('cancelled', 'rejected') and r.starts_at >= ?`

	if stats.TopProducts, err = db.Select[Count](ctx, `select p.name as name, count(*) as total
		from reservation_items ri
		join reservations r on r.id = ri.reservation_id
		join items i on i.id = ri.item_id
		join products p on p.id = i.product_id
		where `+booked+` group by p.name order by total desc limit 8`, since); err != nil {
		return stats, err
	}

	if stats.TopSpaces, err = db.Select[Count](ctx, `select s.name as name, count(*) as total
		from reservations r join spaces s on s.id = r.space_id
		where `+booked+` group by s.name order by total desc limit 8`, since); err != nil {
		return stats, err
	}

	if stats.ByRole, err = db.Select[Count](ctx, `select u.role as name, count(*) as total
		from reservations r join users u on u.id = r.user_id
		where `+booked+` group by u.role order by total desc`, since); err != nil {
		return stats, err
	}

	if stats.ByModule, err = db.Select[Count](ctx, `select m.code as name, count(*) as total
		from reservations r join modules m on m.id = r.module_id
		where `+booked+` group by m.code order by total desc limit 8`, since); err != nil {
		return stats, err
	}

	stats.Days, err = days(ctx, since, now, tz)

	return stats, err
}

func days(ctx context.Context, since, now time.Time, tz *time.Location) ([]Day, error) {
	firstDay := startOfDay(since.In(tz))
	lastDay := startOfDay(now.In(tz))

	reservations, err := model.Query[models.Reservation]().
		WhereNotIn("status", []models.ReservationStatus{models.StatusCancelled, models.StatusRejected}).
		WhereGe("starts_at", firstDay.UTC()).
		WhereLt("starts_at", lastDay.AddDate(0, 0, 1).UTC()).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	buckets := map[string]*Day{}
	var out []Day
	for d := firstDay; !d.After(lastDay); d = d.AddDate(0, 0, 1) {
		out = append(out, Day{Date: d.Format("2006-01-02")})
	}
	for i := range out {
		buckets[out[i].Date] = &out[i]
	}

	for _, reservation := range reservations {
		day, ok := buckets[reservation.StartsAt.In(tz).Format("2006-01-02")]
		if !ok {
			continue
		}
		if reservation.Kind == models.KindSpace {
			day.Space++
		} else {
			day.Material++
		}
	}

	return out, nil
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
