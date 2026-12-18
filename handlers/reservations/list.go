package reservations

import (
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Tab    string `json:"tab"`
	Search string `json:"search"`
	Module string `json:"module"`
	// Status narrows to "checked_out" or "overdue" loans, for the statistics tiles.
	Status string `json:"status"`
	Page   int    `json:"page"`
}

const reservationsPerPage = 50

// Index is the reservations table: one's own (and one's groups') reservations for students
// and teachers, every reservation for the people who manage them. Administrators also get
// the approvals tab, the batch module assignment and the filters.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	everyone, err := auth.Can(r, models.SeeAllReservations())
	if err != nil {
		return web.Fail(err)
	}

	tabs := []string{"today", "upcoming", "all"}
	if user.IsAdmin() {
		tabs = []string{"today", "upcoming", "pending", "all"}
	}

	var filters Filters
	_ = r.QueryInto(&filters)
	if !slices.Contains(tabs, filters.Tab) {
		filters.Tab = "today"
	}

	query := func(tab string) *model.Builder[models.Reservation] {
		q := model.Query[models.Reservation]()
		if !everyone {
			q = q.WhereGroup(func(q *model.Builder[models.Reservation]) *model.Builder[models.Reservation] {
				return q.WhereEq("user_id", user.ID).OrWhereRaw(models.MemberClause, user.ID)
			})
		}

		return inTab(r, filtered(r, q, filters), tab)
	}

	counts, err := countTabs(r, everyone, user.ID, filters, user.IsAdmin())
	if err != nil {
		return web.Fail(err)
	}

	total := counts[filters.Tab]
	lastPage := max(1, (total+reservationsPerPage-1)/reservationsPerPage)
	page := min(max(1, filters.Page), lastPage)

	reservations, err := query(filters.Tab).
		With("user", "space", "items.item.product", "module", "members").
		Limit(reservationsPerPage).
		Offset((page - 1) * reservationsPerPage).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var modules []models.Module
	if user.IsAdmin() {
		if modules, err = model.Query[models.Module]().OrderBy("code").Get(r); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Reservations/Index", inertia.Props{
		"everyone":     everyone,
		"tabs":         tabs,
		"filters":      filters,
		"counts":       counts,
		"reservations": redacted(reservations, user),
		"pagination": map[string]int{
			"page":      page,
			"per_page":  reservationsPerPage,
			"total":     total,
			"last_page": lastPage,
		},
		"modules": modules,
		"now":     date.Now(r),
	})
}

func filtered(r *web.Request, q *model.Builder[models.Reservation], filters Filters) *model.Builder[models.Reservation] {
	switch filters.Status {
	case "checked_out":
		q = q.WhereEq("status", models.StatusCheckedOut)
	case "overdue":
		q = q.WhereEq("status", models.StatusCheckedOut).WhereLt("ends_at", date.Now(r))
	}

	if filters.Module == "none" {
		q = q.WhereNull("module_id")
	} else if id, err := strconv.ParseInt(filters.Module, 10, 64); err == nil {
		q = q.WhereEq("module_id", id)
	}

	if filters.Search != "" {
		like := "%" + filters.Search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.Reservation]) *model.Builder[models.Reservation] {
			return q.WhereLike("code", like, false).
				OrWhereRelation("user", "name", "like", like).
				OrWhereRelation("module", "code", "like", like)
		})
	}

	return q
}

// inTab narrows a query to "today" (anything active today), "upcoming" (live reservations
// starting after today), "pending" (waiting for an administrator) or "all".
func inTab(r *web.Request, q *model.Builder[models.Reservation], tab string) *model.Builder[models.Reservation] {
	start, end := actions.Today(r)

	switch tab {
	case "today":
		return q.WhereNotIn("status", []any{models.StatusCancelled, models.StatusRejected}).
			WhereLt("starts_at", end).
			WhereGroup(func(q *model.Builder[models.Reservation]) *model.Builder[models.Reservation] {
				return q.WhereGe("ends_at", start).OrWhereEq("status", models.StatusCheckedOut)
			}).
			OrderBy("starts_at")
	case "upcoming":
		return q.WhereIn("status", []any{models.StatusPending, models.StatusApproved}).
			WhereGe("starts_at", end).
			OrderBy("starts_at")
	case "pending":
		return q.WhereEq("status", models.StatusPending).OrderBy("starts_at")
	default:
		return q.OrderByDesc("starts_at").OrderByDesc("id")
	}
}

func countTabs(r *web.Request, everyone bool, userID int64, filters Filters, includePending bool) (map[string]int, error) {
	start, end := actions.Today(r)
	now := date.Now(r)

	where := []string{"1 = 1"}
	args := []any{
		models.StatusCancelled, models.StatusRejected, end.UTC(), start.UTC(), models.StatusCheckedOut,
		models.StatusPending, models.StatusApproved, end.UTC(),
		models.StatusPending,
	}

	if !everyone {
		where = append(where, "(reservations.user_id = ? or "+models.MemberClause+")")
		args = append(args, userID, userID)
	}
	switch filters.Status {
	case "checked_out":
		where = append(where, "reservations.status = ?")
		args = append(args, models.StatusCheckedOut)
	case "overdue":
		where = append(where, "reservations.status = ? and reservations.ends_at < ?")
		args = append(args, models.StatusCheckedOut, now.UTC())
	}
	if filters.Module == "none" {
		where = append(where, "reservations.module_id is null")
	} else if id, err := strconv.ParseInt(filters.Module, 10, 64); err == nil {
		where = append(where, "reservations.module_id = ?")
		args = append(args, id)
	}
	if filters.Search != "" {
		like := "%" + filters.Search + "%"
		where = append(where, `(lower(reservations.code) like lower(?)
			or exists (select 1 from users u where u.id = reservations.user_id and u.name like ?)
			or exists (select 1 from modules m where m.id = reservations.module_id and m.code like ?))`)
		args = append(args, like, like, like)
	}

	type row struct {
		Today    int `json:"today"`
		Upcoming int `json:"upcoming"`
		Pending  int `json:"pending"`
		All      int `json:"all"`
	}
	totals, err := db.SelectOne[row](r, `select
		coalesce(sum(case when status not in (?, ?) and starts_at < ? and (ends_at >= ? or status = ?) then 1 else 0 end), 0) as today,
		coalesce(sum(case when status in (?, ?) and starts_at >= ? then 1 else 0 end), 0) as upcoming,
		coalesce(sum(case when status = ? then 1 else 0 end), 0) as pending,
		count(*) as "all"
		from reservations where `+strings.Join(where, " and "), args...)
	if err != nil {
		return nil, err
	}

	counts := map[string]int{
		"today":    totals.Today,
		"upcoming": totals.Upcoming,
		"all":      totals.All,
	}
	if includePending {
		counts["pending"] = totals.Pending
	}

	return counts, nil
}
