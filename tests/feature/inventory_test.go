package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheImporterCreatesAndUpdatesUnits(t *testing.T) {
	client := tests.New(t)

	csv := "product;category;number;code;serial_number;purchased_on;components\n" +
		"Kamara prof. 2;Kamerak;1;KP201;SN1;2022-05-12;Tapa|Bateria|Motxila\n" +
		"Kamara prof. 2;Kamerak;;;;;\n" +
		"Kamara prof. 2;Kamerak;1;KP201;SN1-B;;Tapa\n" +
		"Kamara prof. 2;Kamerak;3;;;12/05/2022;\n"

	result, err := actions.ImportInventory(client.Context(), strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}

	if result.Created != 2 || result.Updated != 1 || len(result.Errors) != 1 {
		t.Fatalf("unexpected result %+v", result)
	}

	client.AssertDatabaseHas("items", db.Values{"code": "KP201", "serial_number": "SN1-B"})
	client.AssertDatabaseHas("items", db.Values{"number": 2})
	client.AssertDatabaseCount("products", 1)
}

func TestOnlyStaffSeeTheInventory(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.User)
	staff := client.Create(factories.User.State(factories.Staff))

	client.ActingAs(&student).Get("/admin/products").AssertForbidden()
	client.ActingAs(&staff).Get("/admin/products").AssertOK().AssertInertia("Admin/Inventory")
}

func TestEachProductHasItsOwnPageWhereUnitsCarryDifferentComponents(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.User)
	staff := client.Create(factories.User.State(factories.Staff))

	client.ActingAs(&staff).
		PostJSON("/admin/products", map[string]any{"name": "LED panela", "category": "Argiak", "components": []string{"Difusorea"}}).
		AssertRedirectContains("/edit")

	product, err := model.Query[models.Product]().WhereEq("name", "LED panela").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	units := []map[string]any{
		{"number": 1, "components": []string{"Difusorea", "Difusorea", "Adaptadorea"}},
		{"number": 2, "components": []string{"Difusorea"}},
	}
	for _, unit := range units {
		unit["product_id"], unit["status"] = product.ID, "available"
		client.ActingAs(&staff).PostJSON("/admin/items", unit)
	}

	url := path("/admin/products/%d/edit", product.ID)
	client.ActingAs(&student).Get(url).AssertForbidden()
	client.ActingAs(&staff).Get(url).AssertOK().
		AssertInertia("Admin/Product").
		AssertProp("categories.0", "Argiak").
		AssertProp("product.items.0.components.2", "Adaptadorea").
		AssertPropMissing("product.items.1.components.1")
}

func TestAUnitWithReservationsIsRetiredInsteadOfDeleted(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	student := client.Create(factories.User)
	staff := client.Create(factories.User.State(factories.Staff))
	product := kit(t, client, 2)
	units := itemsOf(t, client, product)
	start := client.Now().Add(time.Hour)

	client.ActingAs(&student).PostJSON("/material/reservations", materialBody(start, start.Add(time.Hour), map[string]any{
		"product_id": product.ID, "quantity": 1, "item_ids": []int64{units[0].ID},
	}))

	client.ActingAs(&staff).Get(path("/admin/products/%d/edit", product.ID)).AssertOK().
		AssertProp(fmt.Sprintf("bookings.%d", units[0].ID), 1).
		AssertPropMissing(fmt.Sprintf("bookings.%d", units[1].ID))

	client.ActingAs(&staff).Delete(path("/admin/items/%d", units[0].ID))
	client.ActingAs(&staff).Delete(path("/admin/items/%d", units[1].ID))
	client.AssertDatabaseHas("items", db.Values{"id": units[0].ID, "status": "retired"})
	client.AssertDatabaseMissing("items", db.Values{"id": units[1].ID})
}
