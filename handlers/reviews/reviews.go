package reviews

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Decision struct {
	Decision string  `json:"decision"`
	Note     *string `json:"note"`
}

func (f *Decision) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Decision, rule.Required, rule.In("approve", "reject")),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

// Store records an administrator's decision on one reservation.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReviewReservations()); err != nil {
		return web.Fail(err)
	}

	reservation, err := model.FromRoute[models.Reservation](r, "reservation")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Decision]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Review(r, models.CurrentUser(r), &reservation, form.Decision == "approve", form.Note); err != nil {
		return actions.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "reservation." + string(reservation.Status), "code": reservation.Code})

	return web.Back()
}
