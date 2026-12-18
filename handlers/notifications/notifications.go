package notifications

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Filters is the inbox filter: all, unread, overdue, approvals or other.
type Filters struct {
	Filter string `json:"filter"`
}

func Index(r *web.Request) *web.Response {
	var filters Filters
	_ = r.QueryInto(&filters)
	user := models.CurrentUser(r)

	query := model.Query[models.Notification]().WhereEq("user_id", user.ID)
	switch filters.Filter {
	case "unread":
		query = query.WhereNull("read_at")
	case "overdue", "approvals":
		query = query.WhereIn("type", models.NotificationFilters[filters.Filter])
	case "other":
		for _, kinds := range models.NotificationFilters {
			query = query.WhereNotIn("type", kinds)
		}
	default:
		filters.Filter = "all"
	}

	notifications, err := query.OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	counts, err := countByFilter(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notifications/Index", inertia.Props{
		"notifications": notifications,
		"filters":       filters,
		"counts":        counts,
	})
}

// countByFilter counts the user's notifications under each filter; for the filters,
// the unread ones, since those are what need attention.
func countByFilter(r *web.Request, userID int64) (map[string]int, error) {
	type row struct {
		Type   string `json:"type"`
		Total  int    `json:"total"`
		Unread int    `json:"unread"`
	}
	rows, err := db.Select[row](r, `select type, count(*) as total, sum(case when read_at is null then 1 else 0 end) as unread
		from notifications where user_id = ? group by type`, userID)
	if err != nil {
		return nil, err
	}

	counts := map[string]int{"all": 0, "unread": 0, "overdue": 0, "approvals": 0, "other": 0}
	for _, row := range rows {
		counts["all"] += row.Total
		counts["unread"] += row.Unread
		counts[models.NotificationFilter(row.Type)] += row.Unread
	}

	return counts, nil
}

// Store marks every unread notification of the signed-in user as read.
func Store(r *web.Request) *web.Response {
	_, err := model.Query[models.Notification]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereNull("read_at").
		Update(r, db.Values{"read_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func UnreadCount(r *web.Request) (int, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return 0, nil
	}

	return model.Query[models.Notification]().WhereEq("user_id", user.ID).WhereNull("read_at").Count(r)
}
