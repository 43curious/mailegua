package actions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
	"app/services"
)

type message struct {
	Title, Body string
}

var messages = map[string]message{
	"reservation.created": {
		"Erreserba baieztatuta :code",
		"Zure erreserba (:when) baieztatuta dago.",
	},
	"reservation.pending": {
		"Erreserba onarpenaren zain :code",
		"Zure erreserbak (:when) administratzaile baten onarpena behar du. Jakinaraziko dizugu.",
	},
	"reservation.awaiting_review": {
		"Erreserba berria berrikusteko :code",
		":user-k erreserba bat egin du (:when) eta zure onarpena behar du.",
	},
	"reservation.approved": {
		"Erreserba onartuta :code",
		"Zure erreserba (:when) onartu da.",
	},
	"reservation.rejected": {
		"Erreserba ukatuta :code",
		"Zure erreserba (:when) ukatu da. :note",
	},
	"reservation.updated": {
		"Erreserba aldatuta :code",
		"Administratzaile batek zure erreserba aldatu du (:when).",
	},
	"reservation.cancelled": {
		"Erreserba bertan behera :code",
		"Erreserba (:when) bertan behera geratu da.",
	},
	"reservation.checked_out": {
		"Materiala jasota :code",
		"Materiala jaso duzu. Itzuli :end baino lehen.",
	},
	"reservation.returned": {
		"Materiala itzulita :code",
		"Eskerrik asko! Materiala itzulita dago.",
	},
	"reservation.reminder": {
		"Gogorarazlea :code",
		"Zure erreserba laster hasiko da (:when).",
	},
	"reservation.overdue": {
		"Itzulketa berandu :code",
		"Materiala :end itzuli behar zen. Mesedez, itzuli lehenbailehen.",
	},
}

// NotifyReservation records an in-app notification for the user and queues the matching email.
func NotifyReservation(ctx context.Context, user *models.User, kind string, reservation *models.Reservation, extra map[string]string) error {
	tmpl, ok := messages[kind]
	if !ok {
		return fmt.Errorf("unknown notification %q", kind)
	}

	tz := services.From(ctx).Timezone
	values := map[string]string{
		":code": "#" + reservation.Code,
		":when": formatRange(reservation.StartsAt, reservation.EndsAt, tz),
		":end":  reservation.EndsAt.In(tz).Format("2006-01-02 15:04"),
		":note": "",
	}
	for key, value := range extra {
		values[key] = value
	}

	rendered := message{Title: fill(tmpl.Title, values), Body: fill(tmpl.Body, values)}
	path := "/reservations/" + reservation.Code

	notification := models.Notification{
		UserID: user.ID,
		Type:   kind,
		Data: db.NewJSON(map[string]any{
			"code":     reservation.Code,
			"title_eu": rendered.Title,
			"body_eu":  rendered.Body,
		}),
		URL: &path,
	}
	if err := model.Create(ctx, &notification); err != nil {
		return fmt.Errorf("store notification: %w", err)
	}

	return mail.To(user).Queue(ctx, mails.Notice{
		Title: rendered.Title,
		Body:  rendered.Body,
		URL:   config.From(ctx).App.URL + path,
	})
}

// NotifyReviewers tells every administrator that a reservation waits for their approval.
func NotifyReviewers(ctx context.Context, reservation *models.Reservation, requester *models.User) error {
	admins, err := model.Query[models.User]().WhereEq("role", models.RoleAdmin).Get(ctx)
	if err != nil {
		return err
	}

	for _, admin := range admins {
		if err := NotifyReservation(ctx, &admin, "reservation.awaiting_review", reservation, map[string]string{":user": requester.Name}); err != nil {
			return err
		}
	}

	return nil
}

func formatRange(start, end time.Time, tz *time.Location) string {
	return start.In(tz).Format("2006-01-02 15:04") + " → " + end.In(tz).Format("2006-01-02 15:04")
}

func fill(text string, values map[string]string) string {
	pairs := make([]string, 0, len(values)*2)
	for key, value := range values {
		pairs = append(pairs, key, value)
	}

	return strings.TrimSpace(strings.NewReplacer(pairs...).Replace(text))
}
