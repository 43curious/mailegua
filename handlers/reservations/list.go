package reservations

import (
	"slices"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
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
}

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

	counts := map[string]int{}
	for _, tab := range tabs {
		if counts[tab], err = query(tab).Count(r); err != nil {
			return web.Fail(err)
		}
	}

	reservations, err := query(filters.Tab).With("user", "space", "items.item.product", "module", "members").Limit(300).Get(r)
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
		"modules":      modules,
		"now":          date.Now(r),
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
