package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestNotificationsFilterByKind(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	for _, kind := range []string{"reservation.created", "reservation.overdue", "reservation.awaiting_review", "reservation.returned"} {
		notification := models.Notification{UserID: user.ID, Type: kind, Data: db.NewJSON(map[string]any{"title_eu": kind})}
		if err := model.Create(client.Context(), &notification); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&user).Get("/notifications").AssertOK().
		AssertProp("filters.filter", "all").
		AssertProp("counts.all", 4).
		AssertProp("counts.overdue", 1).
		AssertProp("counts.approvals", 1).
		AssertProp("counts.other", 2).
		AssertProp("notifications.3.type", "reservation.created")

	client.ActingAs(&user).Get("/notifications?filter=overdue").AssertOK().
		AssertProp("notifications.0.type", "reservation.overdue").
		AssertPropMissing("notifications.1")
	client.ActingAs(&user).Get("/notifications?filter=other").AssertOK().
		AssertProp("notifications.0.type", "reservation.returned").
		AssertProp("notifications.1.type", "reservation.created").
		AssertPropMissing("notifications.2")

	client.ActingAs(&user).Post("/notifications/read", nil)
	client.ActingAs(&user).Get("/notifications?filter=unread").AssertOK().
		AssertPropMissing("notifications.0").
		AssertProp("counts.overdue", 0)
}
