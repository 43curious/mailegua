package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestInternsCheckInEveryUnitOneByOne(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	intern := client.Create(factories.User.State(factories.Intern))
	product := kit(t, client, 2)
	units := itemsOf(t, client, product)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, start.Add(2*time.Hour), line(product, 2)))
	reservation := latestReservation(t, client, student)
	client.ActingAs(&intern).PostJSON(path("/admin/desk/%s/checkout", reservation.Code), nil)

	returns := path("/admin/desk/%s/returns", reservation.Code)
	client.ActingAs(&intern).Get(returns).AssertOK().
		AssertInertia("Admin/Return").
		AssertProp("can.return_all", false).
		AssertProp("reservation.items.1.returned_at", nil)

	// No shortcuts: the whole loan, or the reservation's own code, does not check anything in.
	client.ActingAs(&intern).PostJSON(returns, map[string]any{}).AssertInvalid("item_code")
	client.ActingAs(&intern).PostJSON(returns, map[string]any{"item_code": reservation.Code}).AssertInvalid("item_code")
	client.ActingAs(&intern).PostJSON(returns, map[string]any{"item_code": "NOPE"}).AssertInvalid("item_code")

	// One unit scans; the other's label is broken, so it goes in by hand and gets flagged.
	client.ActingAs(&intern).PostJSON(returns, map[string]any{"item_code": units[0].Code}).AssertRedirect(returns)
	client.AssertDatabaseHas("reservations", db.Values{"id": reservation.ID, "status": "checked_out"})
	client.ActingAs(&intern).PostJSON(returns, map[string]any{"item_id": units[1].ID}).AssertRedirect(returns)

	client.AssertDatabaseHas("reservation_items", db.Values{"item_id": units[0].ID, "returned_by_hand": false})
	client.AssertDatabaseHas("reservation_items", db.Values{"item_id": units[1].ID, "returned_by_hand": true})
	client.AssertDatabaseHas("items", db.Values{"id": units[0].ID, "label_damaged_at": nil})
	client.AssertDatabaseMissing("items", db.Values{"id": units[1].ID, "label_damaged_at": nil})
	client.AssertDatabaseHas("reservations", db.Values{"id": reservation.ID, "status": "returned"})

	// The flagged unit is the one to reprint, until its new label is on.
	admin := client.Create(factories.User.State(factories.Admin))
	client.ActingAs(&admin).Get("/admin/labels?damaged=1").AssertOK().
		AssertProp("items.0.id", units[1].ID).
		AssertPropMissing("items.1")
	client.ActingAs(&admin).PutJSON(path("/admin/items/%d", units[1].ID), map[string]any{
		"product_id": product.ID, "number": units[1].Number, "status": "available", "label_damaged": false,
	})
	client.AssertDatabaseHas("items", db.Values{"id": units[1].ID, "label_damaged_at": nil})
}

func TestStaffMayStillCloseAWholeLoan(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	staff := client.Create(factories.User.State(factories.Staff))
	product := kit(t, client, 2)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, start.Add(2*time.Hour), line(product, 2)))
	reservation := latestReservation(t, client, student)
	client.ActingAs(&staff).PostJSON(path("/admin/desk/%s/checkout", reservation.Code), nil)

	returns := path("/admin/desk/%s/returns", reservation.Code)
	client.ActingAs(&staff).Get(returns).AssertOK().AssertProp("can.return_all", true)
	client.ActingAs(&staff).PostJSON(returns, map[string]any{}).AssertRedirect(returns)
	client.AssertDatabaseHas("reservations", db.Values{"id": reservation.ID, "status": "returned"})
}
