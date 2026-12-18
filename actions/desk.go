package actions

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Scan is what the desk learns from one barcode: a reservation, an item, or both.
type Scan struct {
	Reservation *models.Reservation `json:"reservation"`
	Item        *models.Item        `json:"item"`
}

// Lookup resolves a scanned code to a reservation (by its code) or an item (by its label code),
// along with the reservation that currently holds or next needs the item.
func Lookup(ctx context.Context, code string) (Scan, error) {
	code = strings.TrimPrefix(strings.TrimSpace(code), "#")

	reservation, err := LoadReservation(ctx, strings.ToLower(code))
	if err == nil {
		return Scan{Reservation: reservation}, nil
	}
	if !db.IsNotFound(err) {
		return Scan{}, err
	}

	item, err := model.Query[models.Item]().With("product").WhereEq("code", strings.ToUpper(code)).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return Scan{}, problem("code", "Kode ezezaguna.")
		}

		return Scan{}, err
	}

	scan := Scan{Item: &item}

	for _, status := range []models.ReservationStatus{models.StatusCheckedOut, models.StatusApproved} {
		query := model.Query[models.Reservation]()
		if status == models.StatusApproved {
			query = query.WhereGe("ends_at", date.Now(ctx))
		}

		holder, err := query.
			WhereEq("status", status).
			WhereHas("items", func(q *model.Builder[models.ReservationItem]) *model.Builder[models.ReservationItem] {
				return q.WhereEq("item_id", item.ID).WhereNull("returned_at")
			}).
			OrderBy("starts_at").
			First(ctx)
		if db.IsNotFound(err) {
			continue
		}
		if err != nil {
			return Scan{}, err
		}

		scan.Reservation, err = LoadReservation(ctx, holder.Code)
		if err != nil {
			return Scan{}, err
		}

		break
	}

	return scan, nil
}

func LoadReservation(ctx context.Context, code string) (*models.Reservation, error) {
	reservation, err := model.Query[models.Reservation]().
		With("user", "space", "reviewer", "items.item.product", "module", "members").
		WhereEq("code", code).
		First(ctx)
	if err != nil {
		return nil, err
	}

	return &reservation, nil
}

// CheckOut hands the reservation's material to its owner.
func CheckOut(ctx context.Context, reservation *models.Reservation) error {
	if reservation.Kind != models.KindMaterial || reservation.Status != models.StatusApproved {
		return problem("code", "Onartutako erreserben materiala bakarrik eman daiteke.")
	}

	now := date.Now(ctx)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		changed, err := model.Query[models.Reservation]().
			WhereEq("id", reservation.ID).
			WhereEq("kind", models.KindMaterial).
			WhereEq("status", models.StatusApproved).
			Update(ctx, db.Values{"status": models.StatusCheckedOut, "checked_out_at": now})
		if err != nil {
			return err
		}
		if changed == 0 {
			return problem("code", "Onartutako erreserben materiala bakarrik eman daiteke.")
		}

		_, err = model.Query[models.ReservationItem]().
			WhereEq("reservation_id", reservation.ID).
			Update(ctx, db.Values{"checked_out_at": now})

		return err
	})
	if err != nil {
		return err
	}

	reservation.Status = models.StatusCheckedOut
	reservation.CheckedOutAt = &now

	return notifyOwner(ctx, reservation, "reservation.checked_out", nil)
}

// ReturnItem records one unit coming back; the reservation closes once every unit is back.
// byHand is for a unit checked in without scanning because its label would not read: the
// unit is then flagged so the label gets replaced.
func ReturnItem(ctx context.Context, reservation *models.Reservation, itemID int64, byHand bool) error {
	if reservation.Status != models.StatusCheckedOut {
		return problem("code", "Erreserba honek ez du mailegatutako materialik.")
	}

	now := date.Now(ctx)
	closed := false

	err := db.Transaction(ctx, func(ctx context.Context) error {
		active, err := model.Query[models.Reservation]().
			WhereEq("id", reservation.ID).
			WhereEq("status", models.StatusCheckedOut).
			Exists(ctx)
		if err != nil {
			return err
		}
		if !active {
			return problem("code", "Erreserba honek ez du mailegatutako materialik.")
		}

		changed, err := model.Query[models.ReservationItem]().
			WhereEq("reservation_id", reservation.ID).
			WhereEq("item_id", itemID).
			WhereNull("returned_at").
			Update(ctx, db.Values{"returned_at": now, "returned_by_hand": byHand})
		if err != nil {
			return err
		}
		if changed == 0 {
			return problem("code", "Unitate hau ez da erreserbakoa edo dagoeneko itzuli da.")
		}
		if byHand {
			if _, err := model.Query[models.Item]().WhereEq("id", itemID).Update(ctx, db.Values{"label_damaged_at": now}); err != nil {
				return err
			}
		}

		pending, err := model.Query[models.ReservationItem]().
			WhereEq("reservation_id", reservation.ID).
			WhereNull("returned_at").
			Exists(ctx)
		if err != nil || pending {
			return err
		}

		closedCount, err := model.Query[models.Reservation]().
			WhereEq("id", reservation.ID).
			WhereEq("status", models.StatusCheckedOut).
			Update(ctx, db.Values{"status": models.StatusReturned, "returned_at": now})
		if err != nil {
			return err
		}
		closed = closedCount > 0

		return nil
	})
	if err != nil || !closed {
		return err
	}

	reservation.Status = models.StatusReturned
	reservation.ReturnedAt = &now

	return notifyOwner(ctx, reservation, "reservation.returned", nil)
}

// ReturnAll closes a loan in one go, for when the desk checks the whole kit at once.
func ReturnAll(ctx context.Context, reservation *models.Reservation) error {
	if reservation.Status != models.StatusCheckedOut {
		return problem("code", "Erreserba honek ez du mailegatutako materialik.")
	}

	now := date.Now(ctx)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		changed, err := model.Query[models.Reservation]().
			WhereEq("id", reservation.ID).
			WhereEq("status", models.StatusCheckedOut).
			Update(ctx, db.Values{"status": models.StatusReturned, "returned_at": now})
		if err != nil {
			return err
		}
		if changed == 0 {
			return problem("code", "Erreserba honek ez du mailegatutako materialik.")
		}

		_, err = model.Query[models.ReservationItem]().
			WhereEq("reservation_id", reservation.ID).
			WhereNull("returned_at").
			Update(ctx, db.Values{"returned_at": now})

		return err
	})
	if err != nil {
		return err
	}

	reservation.Status = models.StatusReturned
	reservation.ReturnedAt = &now

	return notifyOwner(ctx, reservation, "reservation.returned", nil)
}

// SwapItem replaces an assigned unit with another free unit of the same product,
// for when the desk hands over a different camera than the one the system picked.
func SwapItem(ctx context.Context, reservation *models.Reservation, replacement *models.Item) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		currentRes, err := model.Find[models.Reservation](ctx, reservation.ID)
		if err != nil {
			return err
		}
		if currentRes.Status != models.StatusApproved {
			return problem("code", "Unitateak eman aurretik bakarrik alda daitezke.")
		}

		currentRep, err := model.Find[models.Item](ctx, replacement.ID)
		if err != nil {
			return err
		}
		if currentRep.Status != models.ItemAvailable {
			return problem("code", "Unitate hau ez dago erabilgarri.")
		}

		lines, err := model.Query[models.ReservationItem]().With("item").WhereEq("reservation_id", currentRes.ID).Get(ctx)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(lines, func(line models.ReservationItem) bool { return line.ItemID == currentRep.ID }) {
			return nil
		}

		sameProduct := func(line models.ReservationItem) bool {
			return line.Item != nil && line.Item.ProductID == currentRep.ProductID
		}
		// Swap out a unit nobody has fetched yet before touching one already on the shelf.
		idx := slices.IndexFunc(lines, func(line models.ReservationItem) bool { return sameProduct(line) && line.PreparedAt == nil })
		if idx < 0 {
			idx = slices.IndexFunc(lines, sameProduct)
		}
		if idx < 0 {
			return problem("code", "Erreserbak ez du material mota hau.")
		}

		bookings, err := ItemBookings(ctx, []int64{currentRep.ProductID}, currentRes.StartsAt, currentRes.EndsAt)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(bookings, func(b Booking) bool { return b.ItemID == currentRep.ID }) {
			return problem("code", "Unitate hau erreserbatuta dago ordutegi horretan.")
		}

		// Scanning a unit at the desk means it is in hand, so it counts as prepared.
		return model.Update(ctx, &lines[idx], db.Values{"item_id": currentRep.ID, "prepared_at": date.Now(ctx)})
	})
}
