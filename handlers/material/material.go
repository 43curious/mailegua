package material

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

type Window struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

// Index shows the material catalogue and, for the window the page asks for, when each unit is taken.
func Index(r *web.Request) *web.Response {
	window := ViewWindow(r)

	products, err := model.Query[models.Product]().OrderBy("category").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	availability, err := actions.Availability(r, products, window.From, window.To)
	if err != nil {
		return web.Fail(err)
	}

	modules, err := actions.ActiveModules(r)
	if err != nil {
		return web.Fail(err)
	}

	// Only loans staff book for other people; everyone else gets no list of users.
	var people any
	if models.CurrentUser(r).BooksForOthers() {
		if people, err = actions.People(r); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Material/Index", inertia.Props{
		"people":       people,
		"modules":      modules,
		"availability": availability,
		"window":       window,
	})
}

// Store books material for the signed-in user.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.MaterialRequest]()
	if err != nil {
		return web.Fail(err)
	}

	reservation, err := actions.ReserveMaterial(r, models.CurrentUser(r), &form)
	if err != nil {
		return actions.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": flashKey(reservation), "code": reservation.Code})

	return web.RedirectRoute("reservations.show", "reservation", reservation)
}

// ViewWindow reads the window a page shows, defaulting to today, and caps it at five weeks.
func ViewWindow(r *web.Request) Window {
	var window Window
	_ = r.QueryInto(&window)

	if window.From.IsZero() {
		now := date.Now(r).In(services.From(r).Timezone)
		window.From = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	}
	if !window.To.After(window.From) || window.To.Sub(window.From) > 35*24*time.Hour {
		window.To = window.From.Add(24 * time.Hour)
	}

	return window
}

func flashKey(reservation *models.Reservation) string {
	if reservation.Status == models.StatusPending {
		return "reservation.pending"
	}

	return "reservation.created"
}
