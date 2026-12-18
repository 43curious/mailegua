package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/material").AssertRedirect("/login")
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertAuthenticatedAs(&user)
}

func TestTheMaterialTabShowsEachProductsUnits(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	product := kit(t, client, 3)

	client.ActingAs(&user).Get("/material").
		AssertOK().
		AssertInertia("Material/Index").
		AssertProp("availability.0.product.name", product.Name).
		AssertProp("availability.0.total", 3).
		AssertProp("availability.0.free", 3)
}

func TestReservingMaterialAssignsTheNewestFreeUnits(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	product := kit(t, client, 3)
	start := client.Now().Add(2 * time.Hour)

	client.ActingAs(&student).
		PostJSON("/material/reservations", materialBody(start, start.Add(4*time.Hour), line(product, 2))).
		AssertRedirectContains("/reservations/")

	reservation := latestReservation(t, client, student)
	if reservation.Status != models.StatusApproved {
		t.Fatalf("status = %s, want approved", reservation.Status)
	}

	lines := reservationLines(t, client, reservation.Code)
	numbers := []int{lines[0].Item.Number, lines[1].Item.Number}
	if numbers[0]+numbers[1] != 5 {
		t.Fatalf("assigned units %v, want the two newest (2 and 3)", numbers)
	}

	client.AssertDatabaseHas("notifications", db.Values{"user_id": student.ID, "type": "reservation.created"})
}

func TestStudentsCanPickTheExactUnits(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	product := kit(t, client, 3)
	first := itemsOf(t, client, product)[0]
	start := client.Now().Add(time.Hour)

	body := materialBody(start, start.Add(time.Hour), map[string]any{"product_id": product.ID, "item_ids": []int64{first.ID}})
	client.ActingAs(&student).PostJSON("/material/reservations", body).AssertRedirectContains("/reservations/")

	lines := reservationLines(t, client, latestReservation(t, client, student).Code)
	if len(lines) != 1 || lines[0].ItemID != first.ID {
		t.Fatalf("expected unit 01 to be reserved, got %+v", lines)
	}
}

func TestUnitsAreNeverDoubleBooked(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	product := kit(t, client, 2)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&first).
		PostJSON("/material/reservations", materialBody(start, start.Add(3*time.Hour), line(product, 2))).
		AssertRedirectContains("/reservations/")

	client.ActingAs(&second).
		PostJSON("/material/reservations", materialBody(start.Add(time.Hour), start.Add(2*time.Hour), line(product, 1))).
		AssertInvalid("lines.0.quantity")

	client.ActingAs(&second).
		PostJSON("/material/reservations", materialBody(start.Add(3*time.Hour), start.Add(5*time.Hour), line(product, 2))).
		AssertRedirectContains("/reservations/")
}

func TestUnitsInMaintenanceAreNotAssigned(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	product := client.Create(factories.Product)
	client.Create(factories.Item.For("product", product), func(item *models.Item) { item.Status = models.ItemMaintenance })
	start := client.Now().Add(time.Hour)

	client.ActingAs(&student).
		PostJSON("/material/reservations", materialBody(start, start.Add(time.Hour), line(product, 1))).
		AssertInvalid("lines.0.quantity")
}

func TestLoansLongerThan72HoursWaitForAnAdministrator(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))
	product := kit(t, client, 1)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&student).
		PostJSON("/material/reservations", materialBody(start, start.Add(72*time.Hour), line(product, 1))).
		AssertRedirectContains("/reservations/")
	if status := latestReservation(t, client, student).Status; status != models.StatusApproved {
		t.Fatalf("a 72-hour loan is %s, want approved", status)
	}

	client.ActingAs(&student).
		PostJSON("/material/reservations", materialBody(start.Add(80*time.Hour), start.Add(153*time.Hour), line(product, 1))).
		AssertRedirectContains("/reservations/")

	reservation := latestReservation(t, client, student)
	if reservation.Status != models.StatusPending {
		t.Fatalf("status = %s, want pending", reservation.Status)
	}

	client.AssertDatabaseHas("notifications", db.Values{"user_id": admin.ID, "type": "reservation.awaiting_review"})
}

func TestReservationsCannotStartInThePast(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	product := kit(t, client, 1)
	start := client.Now().Add(-2 * time.Hour)

	client.ActingAs(&student).
		PostJSON("/material/reservations", materialBody(start, start.Add(time.Hour), line(product, 1))).
		AssertInvalid("starts_at")
}
