package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// kit creates a product with the given number of units (numbered 01, 02, ...).
func kit(t *testing.T, client *laraveltest.Client, units int) models.Product {
	t.Helper()

	product := client.Create(factories.Product)
	client.CreateMany(units, factories.Item.For("product", product))

	return product
}

func itemsOf(t *testing.T, client *laraveltest.Client, product models.Product) []models.Item {
	t.Helper()

	items, err := model.Query[models.Item]().WhereEq("product_id", product.ID).OrderBy("number").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return items
}

func reservationLines(t *testing.T, client *laraveltest.Client, code string) []models.ReservationItem {
	t.Helper()

	reservation, err := model.Query[models.Reservation]().With("items.item").WhereEq("code", code).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return reservation.Items
}

func latestReservation(t *testing.T, client *laraveltest.Client, user models.User) models.Reservation {
	t.Helper()

	reservation, err := model.Query[models.Reservation]().WhereEq("user_id", user.ID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return reservation
}

func rfc(at time.Time) string {
	return at.UTC().Format(time.RFC3339)
}

func materialBody(start, end time.Time, lines ...map[string]any) map[string]any {
	return map[string]any{"starts_at": rfc(start), "ends_at": rfc(end), "lines": lines}
}

func line(product models.Product, quantity int) map[string]any {
	return map[string]any{"product_id": product.ID, "quantity": quantity}
}

func path(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}
