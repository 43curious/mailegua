package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStudentsLandOnTheirOwnReservations(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC))
	student := client.Create(factories.User)
	other := client.Create(factories.User)
	product := kit(t, client, 2)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, start.Add(time.Hour), line(product, 1)))
	client.ActingAs(&other).PostJSON("/material/reservations", materialBody(start, start.Add(time.Hour), line(product, 1)))
	mine := latestReservation(t, client, student)

	client.ActingAs(&student).Get("/").
		AssertOK().
		AssertInertia("Reservations/Index").
		AssertProp("everyone", false).
		AssertProp("filters.tab", "today").
		AssertProp("counts.today", 1).
		AssertProp("reservations.0.code", mine.Code)

	client.ActingAs(&student).Get("/?tab=upcoming").AssertOK().AssertProp("counts.upcoming", 0)
}

func TestAdministratorsLandOnEveryReservation(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC))
	admin := client.Create(factories.User.State(factories.Admin))
	student := client.Create(factories.User)
	product := kit(t, client, 1)
	start := client.Now().Add(72 * time.Hour)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, start.Add(time.Hour), line(product, 1)))

	client.ActingAs(&admin).Get("/?tab=upcoming").
		AssertOK().
		AssertInertia("Reservations/Index").
		AssertProp("everyone", true).
		AssertProp("counts.upcoming", 1).
		AssertProp("reservations.0.user.name", student.Name)
}

func TestInternsLandOnTodaysPickupsAndReturns(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC))
	intern := client.Create(factories.User.State(factories.Intern))
	student := client.Create(factories.User)
	product := kit(t, client, 3)
	now := client.Now()

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(now.Add(2*time.Hour), now.Add(4*time.Hour), line(product, 1)))
	pickup := latestReservation(t, client, student)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(now, now.Add(3*time.Hour), line(product, 1)))
	loan := latestReservation(t, client, student)
	if err := actions.CheckOut(client.Context(), &loan); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(now.Add(48*time.Hour), now.Add(50*time.Hour), line(product, 1)))

	client.ActingAs(&intern).Get("/").
		AssertOK().
		AssertInertia("Home/Agenda").
		AssertProp("pickups.0.code", loan.Code).
		AssertProp("pickups.0.status", models.StatusCheckedOut).
		AssertProp("pickups.1.code", pickup.Code).
		AssertPropMissing("pickups.2").
		AssertProp("returns.0.code", loan.Code).
		AssertPropMissing("returns.1")
}

func TestInternsTickOffPreparedUnits(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	intern := client.Create(factories.User.State(factories.Intern))
	student := client.Create(factories.User)
	product := kit(t, client, 1)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, start.Add(time.Hour), line(product, 1)))
	reservation := latestReservation(t, client, student)
	unit := itemsOf(t, client, product)[0]
	url := path("/admin/desk/%s/preparations", reservation.Code)

	client.ActingAs(&student).PostJSON(url, map[string]any{"item_id": unit.ID, "prepared": true}).AssertForbidden()

	client.ActingAs(&intern).From("/").PostJSON(url, map[string]any{"item_id": unit.ID, "prepared": true}).AssertRedirectBack()
	client.AssertDatabaseHas("reservation_items", db.Values{"reservation_id": reservation.ID, "prepared_at": client.Now()})

	client.ActingAs(&intern).PostJSON(url, map[string]any{"item_id": unit.ID, "prepared": false})
	client.AssertDatabaseHas("reservation_items", db.Values{"reservation_id": reservation.ID, "prepared_at": nil})
}

func TestInternsDoNotManageTheInventory(t *testing.T) {
	client := tests.New(t)
	intern := client.Create(factories.User.State(factories.Intern))

	client.ActingAs(&intern).Get("/admin/products").AssertForbidden()
	client.ActingAs(&intern).Get("/admin/desk").AssertOK()
	client.ActingAs(&intern).Get("/admin/modules").AssertForbidden()
}
