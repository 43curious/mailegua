package home

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/reservations"
	"app/models"
)

// Index is the page everyone lands on: the intern's to-do list for the desk,
// and the reservations table for everybody else.
func Index(r *web.Request) *web.Response {
	if !models.CurrentUser(r).HasRole(models.RoleIntern) {
		return reservations.Index(r)
	}

	agenda, err := actions.TodaysAgenda(r)
	if err != nil {
		return web.Fail(err)
	}

	for _, list := range [][]models.Reservation{agenda.Pickups, agenda.Returns} {
		for i := range list {
			actions.Redact(models.CurrentUser(r), &list[i])
		}
	}

	return inertia.Render("Home/Agenda", inertia.Props{
		"pickups": agenda.Pickups,
		"returns": agenda.Returns,
		"now":     date.Now(r),
	})
}
