package spaces

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/material"
	"app/models"
)

type SpaceAvailability struct {
	Space    models.Space      `json:"space"`
	Bookings []actions.Booking `json:"bookings"`
}

func Index(r *web.Request) *web.Response {
	window := material.ViewWindow(r)

	spaces, err := model.Query[models.Space]().WhereEq("active", true).OrderBy("kind").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	spaceIDs := make([]int64, len(spaces))
	for i, space := range spaces {
		spaceIDs[i] = space.ID
	}
	allBookings, err := actions.SpacesBookings(r, spaceIDs, window.From, window.To)
	if err != nil {
		return web.Fail(err)
	}
	bySpace := map[int64][]actions.Booking{}
	for _, booking := range allBookings {
		bySpace[booking.SpaceID] = append(bySpace[booking.SpaceID], booking)
	}

	availability := make([]SpaceAvailability, 0, len(spaces))
	for _, space := range spaces {
		bookings := bySpace[space.ID]
		if bookings == nil {
			bookings = []actions.Booking{}
		}
		availability = append(availability, SpaceAvailability{Space: space, Bookings: bookings})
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

	return inertia.Render("Spaces/Index", inertia.Props{
		"people":       people,
		"modules":      modules,
		"availability": availability,
		"window":       window,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.SpaceRequest]()
	if err != nil {
		return web.Fail(err)
	}

	reservation, err := actions.ReserveSpace(r, models.CurrentUser(r), &form)
	if err != nil {
		return actions.Fail(err)
	}

	key := "reservation.created"
	if reservation.Status == models.StatusPending {
		key = "reservation.pending"
	}
	inertia.Flash(r, "toast", map[string]string{"key": key, "code": reservation.Code})

	return web.RedirectRoute("reservations.show", "reservation", reservation)
}
