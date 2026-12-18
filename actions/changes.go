package actions

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

// ReservationChange is everything an administrator may change on an existing reservation:
// who it is for, when, and which units or which space it holds.
type ReservationChange struct {
	UserID    int64     `json:"user_id"`
	MemberIDs []int64   `json:"member_ids"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	ModuleID  *int64    `json:"module_id"`
	Notes     *string   `json:"notes"`
	// ItemIDs is the full set of units a material reservation holds afterwards.
	ItemIDs []int64 `json:"item_ids"`
	SpaceID *int64  `json:"space_id"`
}

func (f *ReservationChange) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, model.Exists[models.User]()),
		rule.Field(&f.MemberIDs, rule.Max(50), rule.Each(model.Exists[models.User]())),
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.EndsAt, rule.Required, rule.After(&f.StartsAt)),
		rule.Field(&f.ModuleID, model.Exists[models.Module]()),
		rule.Field(&f.Notes, rule.Max(1000)),
		rule.Field(&f.ItemIDs, rule.Max(50), rule.Each(rule.Distinct)),
		rule.Field(&f.SpaceID, model.Exists[models.Space]()),
	)
}

// UpdateReservation applies an administrator's change, checking that the new units or
// space are free for the new times. Material already handed out keeps its units.
func UpdateReservation(ctx context.Context, reservation *models.Reservation, change *ReservationChange) error {
	if change.EndsAt.Sub(change.StartsAt) > MaxReservationLength {
		return problem("ends_at", "Erreserba batek ezin du 21 egun baino gehiago iraun.")
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Find[models.Reservation](ctx, reservation.ID)
		if err != nil {
			return err
		}
		if !slices.Contains(models.BlockingStatuses, current.Status) {
			return problem("status", "Indarrean dauden erreserbak bakarrik alda daitezke.")
		}
		if !change.StartsAt.Equal(current.StartsAt) && change.StartsAt.Before(date.Now(ctx).Add(-15*time.Minute)) {
			return problem("starts_at", "Ezin da iraganean erreserbatu.")
		}

		values := db.Values{
			"user_id":   change.UserID,
			"starts_at": change.StartsAt.UTC(),
			"ends_at":   change.EndsAt.UTC(),
			"module_id": change.ModuleID,
			"notes":     change.Notes,
		}

		switch current.Kind {
		case models.KindMaterial:
			lines, err := model.Query[models.ReservationItem]().WhereEq("reservation_id", current.ID).Get(ctx)
			if err != nil {
				return err
			}
			if err := changeUnits(ctx, &current, lines, change); err != nil {
				return err
			}
		case models.KindSpace:
			var spaceID int64
			if change.SpaceID != nil {
				spaceID = *change.SpaceID
			} else if current.SpaceID != nil {
				spaceID = *current.SpaceID
			} else {
				return problem("space_id", "Aukeratu espazio bat.")
			}
			if current.SpaceID == nil || spaceID != *current.SpaceID {
				space, err := model.Find[models.Space](ctx, spaceID)
				if err != nil {
					return err
				}
				if !space.Active {
					return problem("space_id", "Espazio hau ezin da erreserbatu.")
				}
			}
			if err := checkSpaceFree(ctx, &current, spaceID, change.StartsAt, change.EndsAt); err != nil {
				return err
			}
			values["space_id"] = spaceID
		}

		if err := model.Update(ctx, &current, values); err != nil {
			return err
		}

		members := slices.DeleteFunc(slices.Clone(change.MemberIDs), func(id int64) bool { return id == change.UserID })
		if _, err := model.Sync(ctx, &current, "members", members); err != nil {
			return err
		}

		*reservation = current

		return nil
	})
	if err != nil {
		return err
	}

	return notifyOwner(ctx, reservation, "reservation.updated", nil)
}

func changeUnits(ctx context.Context, reservation *models.Reservation, lines []models.ReservationItem, change *ReservationChange) error {
	current := make([]int64, len(lines))
	for i, line := range lines {
		current[i] = line.ItemID
	}

	wanted := change.ItemIDs
	if len(wanted) == 0 {
		return problem("item_ids", "Material-erreserba batek gutxienez unitate bat behar du.")
	}

	sameUnits := len(wanted) == len(current) && !slices.ContainsFunc(wanted, func(id int64) bool { return !slices.Contains(current, id) })
	if reservation.Status == models.StatusCheckedOut && !sameUnits {
		return problem("item_ids", "Materiala jada emanda dago: ezin dira unitateak aldatu.")
	}

	items, err := model.Query[models.Item]().FindMany(ctx, wanted)
	if err != nil {
		return err
	}
	if len(items) != len(wanted) {
		return problem("item_ids", "Unitateetako bat ez dago.")
	}

	productIDs := []int64{}
	for _, item := range items {
		if item.Status != models.ItemAvailable && !slices.Contains(current, item.ID) {
			return problem("item_ids", "Unitateetako bat ez dago erabilgarri.")
		}
		if !slices.Contains(productIDs, item.ProductID) {
			productIDs = append(productIDs, item.ProductID)
		}
	}

	bookings, err := ItemBookings(ctx, productIDs, change.StartsAt, change.EndsAt)
	if err != nil {
		return err
	}
	for _, booking := range bookings {
		if booking.ReservationID != reservation.ID && slices.Contains(wanted, booking.ItemID) {
			return problem("item_ids", "Unitateetako bat erreserbatuta dago ordutegi horretan.")
		}
	}

	if _, err := model.Query[models.ReservationItem]().
		WhereEq("reservation_id", reservation.ID).
		WhereNotIn("item_id", wanted).
		Delete(ctx); err != nil {
		return err
	}

	added := []models.ReservationItem{}
	for _, id := range wanted {
		if !slices.Contains(current, id) {
			added = append(added, models.ReservationItem{ReservationID: reservation.ID, ItemID: id})
		}
	}
	if len(added) == 0 {
		return nil
	}

	return model.CreateMany(ctx, added)
}

func checkSpaceFree(ctx context.Context, reservation *models.Reservation, spaceID int64, from, to time.Time) error {
	bookings, err := SpaceBookings(ctx, spaceID, from, to)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(bookings, func(b Booking) bool { return b.ReservationID != reservation.ID }) {
		return problem("starts_at", "Espazioa erreserbatuta dago ordutegi horretan.")
	}

	return nil
}

// Person is how the people pickers list a user.
type Person struct {
	ID    int64       `json:"id"`
	Name  string      `json:"name"`
	Email string      `json:"email"`
	Role  models.Role `json:"role"`
}

func People(ctx context.Context) ([]Person, error) {
	return db.Select[Person](ctx, `select id, name, email, role from users order by name`)
}

// UnitChoice is a unit an administrator may move a reservation to, and whether something
// else holds it in the times being edited: another reservation (Holder says whose) or repairs.
type UnitChoice struct {
	ID        int64  `json:"id"`
	ProductID int64  `json:"product_id"`
	Product   string `json:"product"`
	Label     string `json:"label"`
	Code      string `json:"code"`
	Busy      bool   `json:"busy"`
	Holder    string `json:"holder"`
}

// SpaceChoice is a room the reservation may move to, and who else has it in the edited times.
type SpaceChoice struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Kind     string  `json:"kind"`
	Location *string `json:"location"`
	Capacity int     `json:"capacity"`
	Busy     bool    `json:"busy"`
	Holder   string  `json:"holder"`
}

// ProductChoice is a product the administrator may add units of.
type ProductChoice struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

type EditOptions struct {
	People   []Person        `json:"people"`
	Modules  []models.Module `json:"modules"`
	Spaces   []SpaceChoice   `json:"spaces"`
	Units    []UnitChoice    `json:"units"`
	Products []ProductChoice `json:"products"`
}

// EditChoices gathers what the reassignment form offers for one reservation, with what is
// free between from and to: the times the administrator is moving it to. The units are those
// of the products it already holds, plus the products in extra the administrator is adding.
func EditChoices(ctx context.Context, reservation *models.Reservation, from, to time.Time, extra []int64) (EditOptions, error) {
	options := EditOptions{Spaces: []SpaceChoice{}, Units: []UnitChoice{}, Products: []ProductChoice{}}
	var err error

	if options.People, err = People(ctx); err != nil {
		return options, err
	}
	if options.Modules, err = model.Query[models.Module]().OrderBy("code").Get(ctx); err != nil {
		return options, err
	}

	if reservation.Kind == models.KindSpace {
		options.Spaces, err = spaceChoices(ctx, reservation, from, to)

		return options, err
	}

	if options.Products, err = db.Select[ProductChoice](ctx, `select id, name, category from products order by name`); err != nil {
		return options, err
	}

	productIDs := []int64{}
	for _, line := range reservation.Items {
		if line.Item != nil && !slices.Contains(productIDs, line.Item.ProductID) {
			productIDs = append(productIDs, line.Item.ProductID)
		}
	}
	for _, id := range extra {
		if !slices.Contains(productIDs, id) {
			productIDs = append(productIDs, id)
		}
	}
	if len(productIDs) == 0 {
		return options, nil
	}

	products, err := model.Query[models.Product]().FindMany(ctx, productIDs)
	if err != nil {
		return options, err
	}
	availability, err := Availability(ctx, products, from, to)
	if err != nil {
		return options, err
	}

	for _, entry := range availability {
		for _, item := range entry.Items {
			choice := UnitChoice{
				ID: item.ID, ProductID: entry.Product.ID, Product: entry.Product.Name,
				Label: item.Label, Code: item.Code, Busy: item.Status != models.ItemAvailable,
			}
			if i := slices.IndexFunc(item.Bookings, func(b Booking) bool { return b.ReservationID != reservation.ID }); i >= 0 {
				choice.Busy, choice.Holder = true, item.Bookings[i].Holder
			}
			options.Units = append(options.Units, choice)
		}
	}

	return options, nil
}

func spaceChoices(ctx context.Context, reservation *models.Reservation, from, to time.Time) ([]SpaceChoice, error) {
	spaces, err := model.Query[models.Space]().
		WhereGroup(func(q *model.Builder[models.Space]) *model.Builder[models.Space] {
			return q.WhereEq("active", true).OrWhereEq("id", reservation.SpaceID)
		}).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	spaceIDs := make([]int64, len(spaces))
	for i, space := range spaces {
		spaceIDs[i] = space.ID
	}
	allBookings, err := SpacesBookings(ctx, spaceIDs, from, to)
	if err != nil {
		return nil, err
	}
	bySpace := map[int64][]Booking{}
	for _, booking := range allBookings {
		bySpace[booking.SpaceID] = append(bySpace[booking.SpaceID], booking)
	}

	choices := make([]SpaceChoice, 0, len(spaces))
	for _, space := range spaces {
		bookings := bySpace[space.ID]
		choice := SpaceChoice{ID: space.ID, Name: space.Name, Kind: space.Kind, Location: space.Location, Capacity: space.Capacity}
		if i := slices.IndexFunc(bookings, func(b Booking) bool { return b.ReservationID != reservation.ID }); i >= 0 {
			choice.Busy, choice.Holder = true, bookings[i].Holder
		}
		choices = append(choices, choice)
	}

	return choices, nil
}
