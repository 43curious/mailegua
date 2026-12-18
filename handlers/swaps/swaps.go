package swaps

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Swap struct {
	ItemCode string `json:"item_code"`
}

func (f *Swap) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ItemCode, rule.Required))
}

// Store puts a scanned unit in place of the unit the system assigned for the same product.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HandleDesk()); err != nil {
		return web.Fail(err)
	}

	reservation, err := model.FromRoute[models.Reservation](r, "reservation")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Swap]()
	if err != nil {
		return web.Fail(err)
	}

	item, err := model.Query[models.Item]().WhereEq("code", strings.ToUpper(strings.TrimSpace(form.ItemCode))).First(r)
	if db.IsNotFound(err) {
		return web.Invalid("item_code", "Kode ezezaguna.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SwapItem(r, &reservation, &item); err != nil {
		return actions.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "item.swapped", "code": reservation.Code})

	return web.Back()
}
