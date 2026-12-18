package reservations

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	found, err := model.FromRoute[models.Reservation](r, "reservation")
	if err != nil {
		return web.Fail(err)
	}

	reservation, err := actions.LoadReservation(r, found.Code)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewReservation(reservation)); err != nil {
		return web.Abort(404)
	}

	canCancel, err := auth.Can(r, models.CancelReservation(reservation))
	if err != nil {
		return web.Fail(err)
	}
	canReview, err := auth.Can(r, models.ReviewReservations())
	if err != nil {
		return web.Fail(err)
	}

	canEdit, err := auth.Can(r, models.EditReservations())
	if err != nil {
		return web.Fail(err)
	}
	canEdit = canEdit && slices.Contains(models.BlockingStatuses, reservation.Status)

	props := inertia.Props{
		"reservation": redacted([]models.Reservation{*reservation}, models.CurrentUser(r))[0],
		"can": map[string]bool{
			"cancel": canCancel,
			"review": canReview && reservation.Status == models.StatusPending,
			"edit":   canEdit,
		},
		"now": date.Now(r),
	}

	if canEdit {
		window := editWindow(r, reservation)
		choices, err := actions.EditChoices(r, reservation, window.Start, window.End, window.extra())
		if err != nil {
			return web.Fail(err)
		}
		props["choices"] = choices
	}

	return inertia.Render("Reservations/Show", props)
}

// EditWindow is what the edit panel is looking at: the times it is moving the reservation
// to, and products it is adding (comma-separated ids). It starts as the reservation's own times.
type EditWindow struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	Add   string    `json:"add"`
}

func editWindow(r *web.Request, reservation *models.Reservation) EditWindow {
	var window EditWindow
	_ = r.QueryInto(&window)

	if window.Start.IsZero() || !window.End.After(window.Start) || window.End.Sub(window.Start) > actions.MaxReservationLength {
		window.Start, window.End = reservation.StartsAt, reservation.EndsAt
	}

	return window
}

func (w EditWindow) extra() []int64 {
	ids := []int64{}
	for _, part := range strings.Split(w.Add, ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil {
			ids = append(ids, id)
		}
	}

	return ids
}

// Update lets an administrator reassign a reservation: who it is for, when, and what it holds.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.EditReservations()); err != nil {
		return web.Fail(err)
	}

	reservation, err := model.FromRoute[models.Reservation](r, "reservation")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[actions.ReservationChange]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateReservation(r, &reservation, &form); err != nil {
		return actions.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "reservation.updated", "code": reservation.Code})

	return web.RedirectRoute("reservations.show", "reservation", &reservation)
}

// Destroy cancels the reservation; the row stays for the history and statistics.
func Destroy(r *web.Request) *web.Response {
	reservation, err := model.FromRoute[models.Reservation](r, "reservation")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewReservation(&reservation)); err != nil {
		return web.Abort(404)
	}
	if err := auth.Authorize(r, models.CancelReservation(&reservation)); err != nil {
		return web.Fail(err)
	}

	if err := actions.Cancel(r, &reservation); err != nil {
		return actions.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "reservation.cancelled", "code": reservation.Code})

	return web.RedirectRoute("reservations.show", "reservation", &reservation)
}

func redacted(reservations []models.Reservation, viewer *models.User) []models.Reservation {
	for i := range reservations {
		actions.Redact(viewer, &reservations[i])
	}

	return reservations
}
