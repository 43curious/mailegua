package feature_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/handlers/apitokens"
	"app/models"
	"app/operations"
	"app/services"
	"app/tests"
)

func TestCheckedOutLoanDoesNotBlockFutureBookings(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	mailtest.New(client)

	student := client.Create(factories.User)
	other := client.Create(factories.User)
	staff := client.Create(factories.User.State(factories.Staff))
	product := kit(t, client, 1)

	start := client.Now().Add(time.Minute)
	end := start.Add(2 * time.Hour)

	client.ActingAs(&student).
		PostJSON("/material/reservations", materialBody(start, end, line(product, 1))).
		AssertRedirectContains("/reservations/")
	loan := latestReservation(t, client, student)

	client.ActingAs(&staff).
		PostJSON(path("/admin/desk/%s/checkout", loan.Code), nil).
		AssertOK()

	// A future booking after the checked-out loan ends must succeed.
	futureStart := client.Now().Add(24 * time.Hour)
	client.ActingAs(&other).
		PostJSON("/material/reservations", materialBody(futureStart, futureStart.Add(2*time.Hour), line(product, 1))).
		AssertRedirectContains("/reservations/")
	client.AssertDatabaseCount("reservations", 2)

	// Once the loan is overdue, a window starting before now is still blocked by it.
	client.Travel(4 * time.Hour)
	overdueCheckStart := client.Now().Add(-30 * time.Minute)
	bookings, err := actions.ItemBookings(client.Context(), []int64{product.ID}, overdueCheckStart, client.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(bookings) != 1 || bookings[0].ReservationID != loan.ID {
		t.Fatalf("expected overdue loan to block current window, got %+v", bookings)
	}
}

func TestRestAPIUpdateReservationNullBodyAndQueryValidation(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	mailtest.New(client)

	token := "mlg_admin_api_token"
	admin := client.Create(factories.User.State(factories.Admin), func(u *models.User) {
		u.APIToken = new(apitokens.Hash(token))
	})
	student := client.Create(factories.User)
	product := kit(t, client, 1)
	units := itemsOf(t, client, product)

	start := client.Now().Add(2 * time.Hour)
	end := start.Add(2 * time.Hour)
	res, err := actions.ReserveMaterial(client.Context(), &student, &actions.MaterialRequest{
		StartsAt: start,
		EndsAt:   end,
		Lines:    []actions.MaterialLine{{ProductID: product.ID, Quantity: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// PUT /api/reservations/{code} must be registered and normalize uppercase codes.
	client.WithToken(token).
		PutJSON(path("/api/reservations/%s", strings.ToUpper(res.Code)), map[string]any{
			"user_id":   admin.ID,
			"starts_at": rfc(start.Add(time.Hour)),
			"ends_at":   rfc(end.Add(time.Hour)),
			"item_ids":  []int64{units[0].ID},
			"notes":     "API bidez eguneratua",
		}).
		AssertOK().
		AssertJSONPath("data.user_id", admin.ID).
		AssertJSONPath("data.notes", "API bidez eguneratua")

	// JSON null body on a {code} route must return 422 rather than panicking.
	client.WithToken(token).
		PostJSON(path("/api/reservations/%s/cancel", res.Code), nil).
		AssertUnprocessable().
		AssertInvalid("body")

	// Invalid integer query param must return 422 instead of silently returning all products.
	client.WithToken(token).
		GetJSON(path("/api/availability/material?product_id=abc&from=%s&to=%s", rfc(start), rfc(end))).
		AssertUnprocessable().
		AssertInvalid("product_id")
}

func TestGroupMembersSeeSharedReservationsInAPI(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	mailtest.New(client)

	admin := client.Create(factories.User.State(factories.Admin))
	owner := client.Create(factories.User)
	memberToken := "mlg_member_token"
	member := client.Create(factories.User, func(u *models.User) {
		u.APIToken = new(apitokens.Hash(memberToken))
	})
	product := kit(t, client, 1)

	start := client.Now().Add(2 * time.Hour)
	res, err := actions.ReserveMaterial(client.Context(), &admin, &actions.MaterialRequest{
		StartsAt: start,
		EndsAt:   start.Add(2 * time.Hour),
		Lines:    []actions.MaterialLine{{ProductID: product.ID, Quantity: 1}},
		For:      actions.For{UserID: &owner.ID, MemberIDs: []int64{member.ID}},
	})
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(memberToken).
		GetJSON("/api/reservations").
		AssertOK().
		AssertJSONPath("data.0.code", res.Code).
		AssertJSONPath("data.0.members.0.id", member.ID)
}

func TestStaffCSVImportCannotOverwriteAdminFieldsAndHandlesCodeMatching(t *testing.T) {
	client := tests.New(t)

	initial := "product,category,number,code,serial_number,purchased_on\n" +
		"Kamara A,Kamerak,1,KAMA01,ADMIN-SN-1,2024-01-15\n" +
		"Kamara B,Kamerak,1,KAMB01,ADMIN-SN-2,2024-02-20\n"
	if _, err := actions.ImportInventory(client.Context(), strings.NewReader(initial)); err != nil {
		t.Fatal(err)
	}

	staffToken := "mlg_staff_import_token"
	client.Create(factories.User.State(factories.Staff), func(u *models.User) {
		u.APIToken = new(apitokens.Hash(staffToken))
	})

	// Staff attempts to overwrite serial_number & purchased_on, re-code existing (product, number),
	// and reuse a code belonging to another product.
	staffCSV := "product,category,number,code,serial_number,purchased_on,notes\n" +
		"Kamara A,Kamerak,1,KAMA01-NEW,HACKED-SN,2026-01-01,Oharra\n" +
		"Kamara A,Kamerak,2,KAMB01,HACKED-SN-2,2026-01-01,\n"

	client.WithToken(staffToken).
		PostJSON("/api/inventory/import", map[string]any{"csv": staffCSV}).
		AssertOK().
		AssertJSONPath("data.updated", 1).
		AssertJSONPath("data.created", 0)

	// Admin-only fields must be preserved, while non-admin fields (code, notes) updated.
	client.AssertDatabaseHas("items", db.Values{
		"code":          "KAMA01-NEW",
		"serial_number": "ADMIN-SN-1",
		"notes":         "Oharra",
	})
	// Kamara B's unit must not have been touched by the cross-product code collision.
	client.AssertDatabaseHas("items", db.Values{
		"code":          "KAMB01",
		"serial_number": "ADMIN-SN-2",
	})
}

func TestDeletingUserWithReservationsIsBlocked(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	mailtest.New(client)

	admin := client.Create(factories.User.State(factories.Admin))
	borrower := client.Create(factories.User)
	unused := client.Create(factories.User)
	product := kit(t, client, 1)

	start := client.Now().Add(time.Hour)
	if _, err := actions.ReserveMaterial(client.Context(), &borrower, &actions.MaterialRequest{
		StartsAt: start,
		EndsAt:   start.Add(2 * time.Hour),
		Lines:    []actions.MaterialLine{{ProductID: product.ID, Quantity: 1}},
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).
		Delete(path("/admin/users/%d", borrower.ID)).
		AssertInvalid("user")
	client.AssertModelExists(&borrower)
	client.AssertDatabaseCount("reservations", 1)

	client.ActingAs(&admin).
		Delete(path("/admin/users/%d", unused.ID)).
		AssertOK()
	client.AssertModelMissing(&unused)
}

func TestPastSpaceReservationCannotBeCancelled(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	mailtest.New(client)

	student := client.Create(factories.User)
	space := client.Create(factories.Space)

	start := client.Now().Add(time.Hour)
	res, err := actions.ReserveSpace(client.Context(), &student, &actions.SpaceRequest{
		SpaceID:  space.ID,
		StartsAt: start,
		EndsAt:   start.Add(2 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	// Move past EndsAt: cancellation must now be rejected.
	client.Travel(4 * time.Hour)
	client.ActingAs(&student).
		Delete(path("/reservations/%s", res.Code)).
		AssertForbidden()
	client.AssertDatabaseHas("reservations", db.Values{"id": res.ID, "status": string(models.StatusApproved)})
}

func TestUpdatingSpaceReservationToInactiveSpaceIsRejected(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	mailtest.New(client)

	student := client.Create(factories.User)
	activeSpace := client.Create(factories.Space)
	inactiveSpace := client.Create(factories.Space, func(s *models.Space) { s.Active = false })

	start := client.Now().Add(time.Hour)
	res, err := actions.ReserveSpace(client.Context(), &student, &actions.SpaceRequest{
		SpaceID:  activeSpace.ID,
		StartsAt: start,
		EndsAt:   start.Add(2 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	err = actions.UpdateReservation(client.Context(), res, &actions.ReservationChange{
		UserID:   student.ID,
		StartsAt: start,
		EndsAt:   start.Add(2 * time.Hour),
		SpaceID:  &inactiveSpace.ID,
	})
	if err == nil {
		t.Fatal("expected inactive space reassignment to fail")
	}
	client.AssertDatabaseHas("reservations", db.Values{"id": res.ID, "space_id": activeSpace.ID})
}

func TestAtomicStatusTransitionsAndLookupWhitespace(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	mailtest.New(client)

	student := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))
	product := kit(t, client, 1)

	start := client.Now().Add(time.Hour)
	res, err := actions.ReserveMaterial(client.Context(), &student, &actions.MaterialRequest{
		StartsAt: start,
		EndsAt:   start.Add(2 * time.Hour),
		Lines:    []actions.MaterialLine{{ProductID: product.ID, Quantity: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Lookup must trim whitespace before stripping '#'.
	scan, err := actions.Lookup(client.Context(), "  #"+strings.ToUpper(res.Code)+"  ")
	if err != nil || scan.Reservation == nil || scan.Reservation.ID != res.ID {
		t.Fatalf("expected lookup to resolve padded #code, got scan=%+v err=%v", scan, err)
	}

	// Keep a stale copy showing StatusApproved, then check out the real reservation.
	stale := *res
	if err := actions.CheckOut(client.Context(), res); err != nil {
		t.Fatal(err)
	}

	// Cancelling with the stale StatusApproved struct must fail and preserve checked_out.
	if err := actions.Cancel(client.Context(), &stale); err == nil {
		t.Fatal("expected stale cancel after checkout to fail")
	}
	client.AssertDatabaseHas("reservations", db.Values{"id": res.ID, "status": string(models.StatusCheckedOut)})

	// Create a pending reservation (> 72h), cancel it, then attempt Review with a stale copy.
	longRes, err := actions.ReserveMaterial(client.Context(), &student, &actions.MaterialRequest{
		StartsAt: client.Now().Add(48 * time.Hour),
		EndsAt:   client.Now().Add(48*time.Hour + 96*time.Hour),
		Lines:    []actions.MaterialLine{{ProductID: product.ID, Quantity: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	stalePending := *longRes
	if err := actions.Cancel(client.Context(), longRes); err != nil {
		t.Fatal(err)
	}
	if err := actions.Review(client.Context(), &admin, &stalePending, true, nil); err == nil {
		t.Fatal("expected stale review after cancel to fail")
	}
	client.AssertDatabaseHas("reservations", db.Values{"id": longRes.ID, "status": string(models.StatusCancelled)})
}

func TestInvalidItemIDOnReturnDoesNotReturnWholeLoan(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	mailtest.New(client)

	student := client.Create(factories.User)
	staff := client.Create(factories.User.State(factories.Staff))
	product := kit(t, client, 2)

	start := client.Now().Add(time.Minute)
	res, err := actions.ReserveMaterial(client.Context(), &student, &actions.MaterialRequest{
		StartsAt: start,
		EndsAt:   start.Add(2 * time.Hour),
		Lines:    []actions.MaterialLine{{ProductID: product.ID, Quantity: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.CheckOut(client.Context(), res); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&staff).
		PostJSON(path("/admin/desk/%s/returns", res.Code), map[string]any{"item_id": 0}).
		AssertInvalid("item_id")

	client.AssertDatabaseHas("reservations", db.Values{"id": res.ID, "status": string(models.StatusCheckedOut)})
}

func TestMCPDestructiveHintsAndSafeErrorMessages(t *testing.T) {
	client := tests.New(t)
	token := "mlg_admin_mcp_token"
	client.Create(factories.User.State(factories.Admin), func(u *models.User) {
		u.APIToken = new(apitokens.Hash(token))
	})

	resp := client.WithToken(token).
		PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}).
		AssertOK().
		JSON[struct {
		Result struct {
			Tools []struct {
				Name        string `json:"name"`
				Annotations struct {
					ReadOnly    bool `json:"readOnlyHint"`
					Destructive bool `json:"destructiveHint"`
				} `json:"annotations"`
			} `json:"tools"`
		} `json:"result"`
	}]()

	hints := map[string]bool{}
	for _, tool := range resp.Result.Tools {
		hints[tool.Name] = tool.Annotations.Destructive
	}
	for _, name := range []string{"reservations_cancel", "reservations_update", "reviews_decide", "inventory_import"} {
		if !hints[name] {
			t.Errorf("expected %s to have destructiveHint=true", name)
		}
	}
	if hints["products_list"] {
		t.Errorf("expected products_list to have destructiveHint=false")
	}

	msg := operations.Message(errors.New("sqlite3: internal schema detail"))
	if strings.Contains(msg, "sqlite3") {
		t.Fatalf("expected internal error details to be hidden, got %q", msg)
	}
}

func TestStatsDaysIncludesFullFirstDay(t *testing.T) {
	client := tests.New(t)
	tz := services.From(client.Context()).Timezone
	// Freeze at 18:00 local time so a reservation at 09:00 on day -30 is earlier than now's time-of-day.
	now := time.Date(2026, 12, 18, 18, 0, 0, 0, tz)
	client.TravelTo(now)

	student := client.Create(factories.User)
	space := client.Create(factories.Space)

	firstDayMorning := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, tz).AddDate(0, 0, -30)
	res := models.Reservation{
		Code:     "stat01",
		Kind:     models.KindSpace,
		UserID:   student.ID,
		SpaceID:  &space.ID,
		StartsAt: firstDayMorning.UTC(),
		EndsAt:   firstDayMorning.Add(time.Hour).UTC(),
		Status:   models.StatusApproved,
	}
	if err := model.Create(client.Context(), &res); err != nil {
		t.Fatal(err)
	}

	stats, err := actions.Stats(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(stats.Days) == 0 || stats.Days[0].Space != 1 {
		t.Fatalf("expected first day (%s) to include morning booking, got %+v", firstDayMorning.Format("2006-01-02"), stats.Days[0])
	}
}
