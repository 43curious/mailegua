package preparations

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Preparation struct {
	ItemID   int64 `json:"item_id"`
	Prepared bool  `json:"prepared"`
}

func (p *Preparation) Rules() validation.Rules {
	return validation.For(p, rule.Field(&p.ItemID, rule.Required))
}

// Store ticks a unit off the list of material to get ready, or puts it back on.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HandleDesk()); err != nil {
		return web.Fail(err)
	}

	reservation, err := model.FromRoute[models.Reservation](r, "reservation")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Preparation]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Prepare(r, &reservation, form.ItemID, form.Prepared); err != nil {
		return actions.Fail(err)
	}

	return web.Back()
}
