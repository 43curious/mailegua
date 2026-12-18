package desk

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Lookup struct {
	Code string `json:"code"`
}

// Show is the lending desk: a scanner field that looks up reservations and items,
// with today's pickups and the loans that are out.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HandleDesk()); err != nil {
		return web.Fail(err)
	}

	var lookup Lookup
	_ = r.QueryInto(&lookup)

	props := inertia.Props{"code": lookup.Code, "scan": nil, "error": nil, "now": date.Now(r)}

	if lookup.Code != "" {
		scan, err := actions.Lookup(r, lookup.Code)
		if p, ok := err.(*actions.Problem); ok {
			props["error"] = p.Message
		} else if err != nil {
			return web.Fail(err)
		} else {
			actions.Redact(models.CurrentUser(r), scan.Reservation)
			if scan.Item != nil {
				visible := scan.Item.ForViewer(models.CurrentUser(r))
				scan.Item = &visible
			}
			props["scan"] = scan
		}
	}

	now := date.Now(r)
	upcoming, err := model.Query[models.Reservation]().
		With("user", "items.item.product", "module").
		WhereEq("kind", models.KindMaterial).
		WhereEq("status", models.StatusApproved).
		WhereLt("starts_at", now.Add(36*time.Hour)).
		WhereGt("ends_at", now).
		OrderBy("starts_at").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	out, err := model.Query[models.Reservation]().
		With("user", "items.item.product", "module").
		WhereEq("status", models.StatusCheckedOut).
		OrderBy("ends_at").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	for _, list := range [][]models.Reservation{upcoming, out} {
		for i := range list {
			actions.Redact(models.CurrentUser(r), &list[i])
		}
	}

	props["upcoming"] = upcoming
	props["out"] = out

	return inertia.Render("Admin/Desk", props)
}
