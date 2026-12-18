package checkouts

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Store hands a reservation's material over to its owner.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HandleDesk()); err != nil {
		return web.Fail(err)
	}

	reservation, err := model.FromRoute[models.Reservation](r, "reservation")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.CheckOut(r, &reservation); err != nil {
		return actions.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "reservation.checked_out", "code": reservation.Code})

	return web.Back()
}
