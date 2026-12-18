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
	todayStart, todayEnd := Today(ctx)

	stats := Statistics{WindowDays: statsWindow}
	var err error

	type reservationCounts struct {
		ActiveLoans    int `json:"active_loans"`
		Overdue        int `json:"overdue"`
		PendingReviews int `json:"pending_reviews"`
		StartingToday  int `json:"starting_today"`
	}
	resCounts, err := db.SelectOne[reservationCounts](ctx, `select
		coalesce(sum(case when status = ? then 1 else 0 end), 0) as active_loans,
		coalesce(sum(case when status = ? and ends_at < ? then 1 else 0 end), 0) as overdue,
		coalesce(sum(case when status = ? then 1 else 0 end), 0) as pending_reviews,
		coalesce(sum(case when status in (?, ?, ?) and starts_at >= ? and starts_at < ? then 1 else 0 end), 0) as starting_today
		from reservations`,
		models.StatusCheckedOut,
		models.StatusCheckedOut, now.UTC(),
		models.StatusPending,
		models.StatusPending, models.StatusApproved, models.StatusCheckedOut, todayStart.UTC(), todayEnd.UTC(),
	)
	if err != nil {
		return stats, err
	}
	stats.ActiveLoans = resCounts.ActiveLoans
	stats.Overdue = resCounts.Overdue
	stats.PendingReviews = resCounts.PendingReviews
	stats.StartingToday = resCounts.StartingToday

	type itemCounts struct {
		Items         int `json:"items"`
		InMaintenance int `json:"in_maintenance"`
	}
	itCounts, err := db.SelectOne[itemCounts](ctx, `select
		coalesce(sum(case when status != ? then 1 else 0 end), 0) as items,
		coalesce(sum(case when status = ? then 1 else 0 end), 0) as in_maintenance
		from items`,
		models.ItemRetired, models.ItemMaintenance,
	)
	if err != nil {
		return stats, err
	}
	stats.Items = itCounts.Items
	stats.InMaintenance = itCounts.InMaintenance

	if stats.Users, err = model.Query[models.User]().Count(ctx); err != nil {
		return stats, err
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

	type row struct {
		StartsAt time.Time              `json:"starts_at"`
		Kind     models.ReservationKind `json:"kind"`
	}
	reservations, err := db.Select[row](ctx, `select starts_at, kind from reservations
		where status not in (?, ?) and starts_at >= ? and starts_at < ?`,
		models.StatusCancelled, models.StatusRejected, firstDay.UTC(), lastDay.AddDate(0, 0, 1).UTC(),
	)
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
