package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/handlers/apitokens"
	"app/models"
	"app/tests"
)

func TestReservationsPickAModuleFromTheList(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	product := kit(t, client, 2)
	module := client.Create(factories.Module)
	retired := client.Create(factories.Module.State(factories.Inactive))
	start := client.Now().Add(time.Hour)

	body := materialBody(start, start.Add(time.Hour), line(product, 1))
	body["module_id"] = retired.ID
	client.ActingAs(&student).PostJSON("/material/reservations", body).AssertInvalid("module_id")

	body["module_id"] = module.ID
	client.ActingAs(&student).PostJSON("/material/reservations", body).AssertRedirectContains("/reservations/")

	reservation := latestReservation(t, client, student)
	client.ActingAs(&student).Get(path("/reservations/%s", reservation.Code)).
		AssertOK().
		AssertProp("reservation.module.code", module.Code)
}

func TestTheBookingPagesOfferOnlyActiveModules(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.User)
	module := client.Create(factories.Module)
	client.Create(factories.Module.State(factories.Inactive))

	client.ActingAs(&student).Get("/material").AssertOK().AssertProp("modules.0.code", module.Code).AssertPropMissing("modules.1")
	client.ActingAs(&student).Get("/spaces").AssertOK().AssertProp("modules.0.code", module.Code)
}

func TestAdministratorsAssignReservationsToAModuleInABatch(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	admin := client.Create(factories.User.State(factories.Admin))
	staff := client.Create(factories.User.State(factories.Staff))
	student := client.Create(factories.User)
	product := kit(t, client, 3)
	module := client.Create(factories.Module)
	start := client.Now().Add(time.Hour)

	var codes []string
	for i := range 3 {
		client.ActingAs(&student).PostJSON("/material/reservations",
			materialBody(start.Add(time.Duration(i)*time.Hour), start.Add(time.Duration(i+1)*time.Hour), line(product, 1)))
		codes = append(codes, latestReservation(t, client, student).Code)
	}

	assignment := map[string]any{"codes": codes[:2], "module_id": module.ID}
	client.ActingAs(&staff).PostJSON("/admin/module-assignments", assignment).AssertForbidden()
	client.ActingAs(&admin).From("/").PostJSON("/admin/module-assignments", assignment).AssertRedirectBack()

	client.AssertDatabaseHas("reservations", db.Values{"code": codes[0], "module_id": module.ID})
	client.AssertDatabaseHas("reservations", db.Values{"code": codes[1], "module_id": module.ID})
	client.AssertDatabaseHas("reservations", db.Values{"code": codes[2], "module_id": nil})

	client.ActingAs(&admin).Get("/?tab=all&module=none").AssertOK().
		AssertProp("reservations.0.code", codes[2]).
		AssertPropMissing("reservations.1")

	client.ActingAs(&admin).From("/").PostJSON("/admin/module-assignments", map[string]any{"codes": codes[:1], "module_id": nil})
	client.AssertDatabaseHas("reservations", db.Values{"code": codes[0], "module_id": nil})
}

func TestAdministratorsKeepTheModuleList(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	teacher := client.Create(factories.User.State(factories.Teacher))

	client.ActingAs(&teacher).Get("/admin/modules").AssertForbidden()

	client.ActingAs(&admin).From("/admin/modules").PostJSON("/admin/modules", map[string]any{"code": "IKO 4.5", "active": true}).
		AssertRedirectBack()
	client.ActingAs(&admin).From("/admin/modules").PostJSON("/admin/modules", map[string]any{"code": "IKO 4.5", "active": true}).
		AssertInvalid("code")

	client.ActingAs(&admin).Get("/admin/modules").AssertOK().
		AssertInertia("Admin/Modules").
		AssertProp("modules.0.code", "IKO 4.5").
		AssertProp("modules.0.reservations", 0)
}

func TestAgentsAssignModulesThroughTheAPI(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	token := "mlg_admin_token"
	admin := client.Create(factories.User.State(factories.Admin), func(u *models.User) { u.APIToken = new(apitokens.Hash(token)) })
	product := kit(t, client, 1)
	module := client.Create(factories.Module)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&admin).PostJSON("/material/reservations", materialBody(start, start.Add(time.Hour), line(product, 1)))
	reservation := latestReservation(t, client, admin)

	client.WithToken(token).GetJSON("/api/modules").AssertOK().AssertJSONPath("data.0.code", module.Code)
	client.WithToken(token).
		PostJSON("/api/reservations/module", map[string]any{"codes": []string{reservation.Code}, "module_id": module.ID}).
		AssertOK().
		AssertJSONPath("data.updated", 1)
}
