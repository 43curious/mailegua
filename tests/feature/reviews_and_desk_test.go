package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOnlyAdministratorsReviewReservations(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))
	product := kit(t, client, 1)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, start.Add(80*time.Hour), line(product, 1)))
	reservation := latestReservation(t, client, student)

	client.ActingAs(&admin).Get("/?tab=pending").AssertOK().
		AssertProp("counts.pending", 1).
		AssertProp("reservations.0.code", reservation.Code)
	client.ActingAs(&student).Get("/?tab=pending").AssertOK().AssertProp("filters.tab", "today")

	client.ActingAs(&student).PostJSON(path("/admin/reviews/%s", reservation.Code), map[string]any{"decision": "approve"}).
		AssertForbidden()

	client.ActingAs(&admin).PostJSON(path("/admin/reviews/%s", reservation.Code), map[string]any{"decision": "reject", "note": "Ez dago"})

	client.AssertDatabaseHas("reservations", db.Values{"id": reservation.ID, "status": models.StatusRejected, "reviewed_by": admin.ID})
	client.AssertDatabaseHas("notifications", db.Values{"user_id": student.ID, "type": "reservation.rejected"})
}

func TestSpacesThatNeedAuthorisationStayPendingAndCannotOverlap(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	other := client.Create(factories.User)
	plato := client.Create(factories.Space.State(factories.NeedsApproval))
	start := client.Now().Add(time.Hour)
	body := map[string]any{"space_id": plato.ID, "starts_at": rfc(start), "ends_at": rfc(start.Add(2 * time.Hour))}

	client.ActingAs(&student).PostJSON("/spaces/reservations", body).AssertRedirectContains("/reservations/")
	if latestReservation(t, client, student).Status != models.StatusPending {
		t.Fatal("expected the plató reservation to wait for approval")
	}

	client.ActingAs(&other).PostJSON("/spaces/reservations", body).AssertInvalid("starts_at")
}

func TestOwnersCancelAndOthersCannotSeeTheReservation(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	owner := client.Create(factories.User)
	stranger := client.Create(factories.User)
	product := kit(t, client, 1)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&owner).PostJSON("/material/reservations", materialBody(start, start.Add(time.Hour), line(product, 1)))
	reservation := latestReservation(t, client, owner)

	client.ActingAs(&stranger).Get(path("/reservations/%s", reservation.Code)).AssertNotFound()
	client.ActingAs(&stranger).Delete(path("/reservations/%s", reservation.Code)).AssertNotFound()

	client.ActingAs(&owner).Delete(path("/reservations/%s", reservation.Code)).AssertRedirectContains(reservation.Code)
	client.AssertDatabaseHas("reservations", db.Values{"id": reservation.ID, "status": models.StatusCancelled})
}

func TestStudentsNeverSeeSerialNumbersOrPurchaseDates(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	product := client.Create(factories.Product)
	client.Create(factories.Item.For("product", product), func(item *models.Item) { item.SerialNumber = new("SN-123") })
	start := client.Now().Add(time.Hour)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, start.Add(time.Hour), line(product, 1)))
	reservation := latestReservation(t, client, student)

	client.ActingAs(&student).Get(path("/reservations/%s", reservation.Code)).
		AssertOK().
		AssertProp("reservation.items.0.item.serial_number", nil).
		AssertDontSee("SN-123")
}

func TestTheDeskHandsOutSwapsAndTakesBackMaterial(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	staff := client.Create(factories.User.State(factories.Staff))
	product := kit(t, client, 3)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, start.Add(time.Hour), line(product, 1)))
	reservation := latestReservation(t, client, student)
	units := itemsOf(t, client, product)

	client.ActingAs(&student).PostJSON(path("/admin/desk/%s/checkout", reservation.Code), nil).AssertForbidden()

	client.ActingAs(&staff).Get("/admin/desk?code="+reservation.Code).
		AssertOK().
		AssertInertia("Admin/Desk").
		AssertProp("scan.reservation.code", reservation.Code)

	client.ActingAs(&staff).PostJSON(path("/admin/desk/%s/swaps", reservation.Code), map[string]any{"item_code": units[0].Code})
	lines := reservationLines(t, client, reservation.Code)
	if lines[0].ItemID != units[0].ID {
		t.Fatalf("expected unit 01 after the swap, got item %d", lines[0].ItemID)
	}

	client.ActingAs(&staff).PostJSON(path("/admin/desk/%s/checkout", reservation.Code), nil)
	client.AssertDatabaseHas("reservations", db.Values{"id": reservation.ID, "status": models.StatusCheckedOut})

	client.ActingAs(&staff).PostJSON(path("/admin/desk/%s/returns", reservation.Code), map[string]any{"item_code": units[0].Code})
	client.AssertDatabaseHas("reservations", db.Values{"id": reservation.ID, "status": models.StatusReturned})
	client.AssertDatabaseHas("notifications", db.Values{"user_id": student.ID, "type": "reservation.returned"})
}

func TestOverdueLoansAreNotifiedOnce(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	product := kit(t, client, 1)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, start.Add(2*time.Hour), line(product, 1)))
	reservation := latestReservation(t, client, student)
	if err := actions.CheckOut(client.Context(), &reservation); err != nil {
		t.Fatal(err)
	}

	client.Travel(4 * time.Hour)

	for range 2 {
		if _, err := actions.SendReminders(client.Context()); err != nil {
			t.Fatal(err)
		}
	}

	count, err := model.Query[models.Notification]().
		WhereEq("user_id", student.ID).
		WhereEq("type", "reservation.overdue").
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("overdue notifications = %d, want 1", count)
	}
}
