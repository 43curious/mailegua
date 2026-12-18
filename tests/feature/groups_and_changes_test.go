package feature_test

import (
	"fmt"
	neturl "net/url"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdministratorsBookForAGroup(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC))
	admin := client.Create(factories.User.State(factories.Admin))
	student := client.Create(factories.User)
	mate := client.Create(factories.User)
	outsider := client.Create(factories.User)
	product := kit(t, client, 2)
	start := client.Now().Add(time.Hour)

	body := materialBody(start, start.Add(100*time.Hour), line(product, 1))
	body["user_id"] = student.ID
	body["member_ids"] = []int64{mate.ID}

	client.ActingAs(&student).PostJSON("/material/reservations", body).AssertInvalid("user_id")

	client.ActingAs(&admin).PostJSON("/material/reservations", body).AssertRedirectContains("/reservations/")
	reservation := latestReservation(t, client, student)
	if reservation.Status != models.StatusApproved {
		t.Fatalf("status = %s, want approved: administrators need no approval", reservation.Status)
	}
	client.AssertDatabaseHas("reservation_members", db.Values{"reservation_id": reservation.ID, "user_id": mate.ID})

	url := path("/reservations/%s", reservation.Code)
	client.ActingAs(&mate).Get(url).AssertOK().AssertProp("reservation.members.0.name", mate.Name)
	client.ActingAs(&outsider).Get(url).AssertNotFound()

	client.ActingAs(&mate).Get("/").AssertOK().
		AssertProp("reservations.0.code", reservation.Code).
		AssertProp("reservations.0.user.name", student.Name)
	client.ActingAs(&outsider).Get("/").AssertOK().AssertPropMissing("reservations.0")
}

func TestAvailabilityShowsWhoHasEachUnit(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC))
	student := client.Create(factories.User)
	other := client.Create(factories.User)
	product := kit(t, client, 1)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, start.Add(time.Hour), line(product, 1)))

	client.ActingAs(&other).Get("/material").AssertOK().
		AssertProp("availability.0.items.0.bookings.0.holder", student.Name).
		AssertProp("people", nil)
}

func TestAdministratorsReassignReservations(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	admin := client.Create(factories.User.State(factories.Admin))
	student := client.Create(factories.User)
	other := client.Create(factories.User)
	product := kit(t, client, 3)
	units := itemsOf(t, client, product)
	start := client.Now().Add(time.Hour)
	end := start.Add(2 * time.Hour)

	pick := func(ids ...int64) map[string]any {
		return map[string]any{"product_id": product.ID, "quantity": len(ids), "item_ids": ids}
	}
	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, end, pick(units[0].ID)))
	reservation := latestReservation(t, client, student)
	client.ActingAs(&other).PostJSON("/material/reservations", materialBody(start, end, pick(units[1].ID)))

	url := path("/reservations/%s", reservation.Code)
	change := map[string]any{"user_id": other.ID, "starts_at": rfc(start), "ends_at": rfc(end), "item_ids": []int64{units[1].ID}}

	client.ActingAs(&student).PutJSON(url, change).AssertForbidden()
	client.ActingAs(&admin).PutJSON(url, change).AssertInvalid("item_ids")

	change["item_ids"] = []int64{units[2].ID}
	client.ActingAs(&admin).PutJSON(url, change).AssertRedirect(url)

	client.AssertDatabaseHas("reservations", db.Values{"id": reservation.ID, "user_id": other.ID})
	client.AssertDatabaseHas("reservation_items", db.Values{"reservation_id": reservation.ID, "item_id": units[2].ID})
	client.AssertDatabaseMissing("reservation_items", db.Values{"reservation_id": reservation.ID, "item_id": units[0].ID})
	client.AssertDatabaseHas("notifications", db.Values{"user_id": other.ID, "type": "reservation.updated"})
}

func TestAdministratorsMoveASpaceReservationOnlyToAFreeRoom(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	admin := client.Create(factories.User.State(factories.Admin))
	student := client.Create(factories.User)
	classroom := client.Create(factories.Space)
	studio := client.Create(factories.Space)
	start := client.Now().Add(time.Hour)
	end := start.Add(2 * time.Hour)
	book := func(space models.Space) map[string]any {
		return map[string]any{"space_id": space.ID, "starts_at": rfc(start), "ends_at": rfc(end)}
	}

	client.ActingAs(&student).PostJSON("/spaces/reservations", book(classroom))
	reservation := latestReservation(t, client, student)
	client.ActingAs(&admin).PostJSON("/spaces/reservations", book(studio))

	url := path("/reservations/%s", reservation.Code)
	move := book(studio)
	move["user_id"] = student.ID
	client.ActingAs(&admin).PutJSON(url, move).AssertInvalid("starts_at")

	move["starts_at"], move["ends_at"] = rfc(end), rfc(end.Add(time.Hour))
	client.ActingAs(&admin).PutJSON(url, move).AssertRedirect(url)
	client.AssertDatabaseHas("reservations", db.Values{"id": reservation.ID, "space_id": studio.ID, "starts_at": end.Truncate(time.Second).UTC()})
}

func TestInternsBookOnSomeoneElsesBehalf(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	intern := client.Create(factories.User.State(factories.Intern))
	teacher := client.Create(factories.User.State(factories.Teacher))
	student := client.Create(factories.User)
	product := kit(t, client, 1)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&intern).Get("/material").AssertOK().
		AssertProp("people.2.id", lastByName(intern, teacher, student).ID).
		AssertPropMissing("people.3")
	client.ActingAs(&teacher).Get("/material").AssertOK().AssertProp("people", nil)

	body := materialBody(start, start.Add(2*time.Hour), line(product, 1))
	body["user_id"] = teacher.ID
	client.ActingAs(&student).PostJSON("/material/reservations", body).AssertInvalid("user_id")
	client.ActingAs(&intern).PostJSON("/material/reservations", body).AssertRedirectContains("/reservations/")

	if reservation := latestReservation(t, client, teacher); reservation.Status != models.StatusApproved {
		t.Fatalf("status = %s, want approved", reservation.Status)
	}
}

func lastByName(users ...models.User) models.User {
	last := users[0]
	for _, user := range users[1:] {
		if user.Name > last.Name {
			last = user
		}
	}

	return last
}

func TestTheEditPanelShowsWhatIsFreeAtTheNewTimes(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	admin := client.Create(factories.User.State(factories.Admin))
	student := client.Create(factories.User)
	other := client.Create(factories.User)
	camera := kit(t, client, 1)
	tripod := kit(t, client, 1)
	start := client.Now().Add(time.Hour)
	end := start.Add(2 * time.Hour)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, end, line(camera, 1)))
	reservation := latestReservation(t, client, student)
	client.ActingAs(&other).PostJSON("/material/reservations", materialBody(end, end.Add(2*time.Hour), line(camera, 1)))

	url := path("/reservations/%s", reservation.Code)
	client.ActingAs(&admin).Get(url).AssertOK().
		AssertProp("choices.units.0.busy", false).
		AssertPropMissing("choices.units.1")

	later := fmt.Sprintf("%s?start=%s&end=%s&add=%d", url,
		neturl.QueryEscape(rfc(end)), neturl.QueryEscape(rfc(end.Add(time.Hour))), tripod.ID)
	client.ActingAs(&admin).Get(later).AssertOK().
		AssertProp("choices.units.0.busy", true).
		AssertProp("choices.units.0.holder", other.Name).
		AssertProp("choices.units.1.product", tripod.Name).
		AssertProp("choices.units.1.busy", false)
}

func TestAdministratorsAddMaterialToAnExistingReservation(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	admin := client.Create(factories.User.State(factories.Admin))
	student := client.Create(factories.User)
	camera := kit(t, client, 1)
	light := kit(t, client, 1)
	start := client.Now().Add(time.Hour)
	end := start.Add(2 * time.Hour)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, end, line(camera, 1)))
	reservation := latestReservation(t, client, student)
	cameraUnit, lightUnit := itemsOf(t, client, camera)[0], itemsOf(t, client, light)[0]

	url := path("/reservations/%s", reservation.Code)
	change := map[string]any{
		"user_id": student.ID, "starts_at": rfc(start), "ends_at": rfc(end),
		"item_ids": []int64{cameraUnit.ID, lightUnit.ID},
	}
	client.ActingAs(&admin).PutJSON(url, change).AssertRedirect(url)

	client.AssertDatabaseHas("reservation_items", db.Values{"reservation_id": reservation.ID, "item_id": cameraUnit.ID})
	client.AssertDatabaseHas("reservation_items", db.Values{"reservation_id": reservation.ID, "item_id": lightUnit.ID})
}
