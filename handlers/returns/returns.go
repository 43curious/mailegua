package returns

import (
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

// Index is the check-in of one loan coming back: every unit is scanned, or checked in by
// hand when its label will not read.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HandleDesk()); err != nil {
		return web.Fail(err)
	}

	found, err := model.FromRoute[models.Reservation](r, "reservation")
	if err != nil {
		return web.Fail(err)
	}

	reservation, err := actions.LoadReservation(r, found.Code)
	if err != nil {
		return web.Fail(err)
	}
	if reservation.Kind != models.KindMaterial {
		return web.Abort(404)
	}
	actions.Redact(models.CurrentUser(r), reservation)

	wholeLoans, err := auth.Can(r, models.ReturnWholeLoans())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Return", inertia.Props{
		"reservation": reservation,
		"can":         map[string]bool{"return_all": wholeLoans},
		"now":         date.Now(r),
	})
}

// Return is one unit coming back: by its code, scanned or typed, or by its id when its
// label would not scan, which checks it in by hand and flags the label. With neither,
// the whole loan comes back, which only staff may do.
type Return struct {
	ItemCode string `json:"item_code"`
	ItemID   *int64 `json:"item_id"`
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HandleDesk()); err != nil {
		return web.Fail(err)
	}

	reservation, err := model.FromRoute[models.Reservation](r, "reservation")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Return]()
	if err != nil {
		return web.Fail(err)
	}

	code := strings.ToUpper(strings.TrimSpace(form.ItemCode))
	switch {
	case code != "":
		if code == strings.ToUpper(reservation.Code) {
			return web.Invalid("item_code", "Hori erreserbaren kodea da: eskaneatu unitate bakoitzaren etiketa.")
		}
		item, findErr := model.Query[models.Item]().WhereEq("code", code).First(r)
		if db.IsNotFound(findErr) {
			return web.Invalid("item_code", "Kode ezezaguna.")
		}
		if findErr != nil {
			return web.Fail(findErr)
		}
		err = actions.ReturnItem(r, &reservation, item.ID, false)
	case form.ItemID != nil:
		if *form.ItemID <= 0 {
			return web.Invalid("item_id", "Unitate okerra.")
		}
		err = actions.ReturnItem(r, &reservation, *form.ItemID, true)
	default:
		if err := auth.Authorize(r, models.ReturnWholeLoans()); err != nil {
			return web.Invalid("item_code", "Unitate bakoitza eskaneatu behar da.")
		}
		err = actions.ReturnAll(r, &reservation)
	}
	if err != nil {
		return actions.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "item.returned", "code": reservation.Code})

	return web.Back()
}
