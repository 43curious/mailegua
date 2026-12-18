package actions

import (
	"context"
	"crypto/rand"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

const MaxReservationLength = 21 * 24 * time.Hour

// MaterialLine asks for a quantity of one product. ItemIDs, when given, names the exact units...
type MaterialLine struct {
	ProductID int64   `json:"product_id"`
	Quantity  int     `json:"quantity"`
	ItemIDs   []int64 `json:"item_ids"`
}

func (l *MaterialLine) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.ProductID, rule.Required, model.Exists[models.Product]()),
		rule.Field(&l.Quantity, rule.Between(0, 50)),
		rule.Field(&l.ItemIDs, rule.Max(50), rule.Each(rule.Distinct)),
	)
}

// MaterialRequest is the input for a material reservation, shared by the web form, the API and MCP.
type MaterialRequest struct {
	StartsAt time.Time      `json:"starts_at"`
	EndsAt   time.Time      `json:"ends_at"`
	Lines    []MaterialLine `json:"lines"`
	ModuleID *int64         `json:"module_id"`
	Notes    *string        `json:"notes"`
	For
}

func (f *MaterialRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.EndsAt, rule.Required, rule.After(&f.StartsAt)),
		rule.Field(&f.Lines, rule.Required, rule.Max(30)),
		rule.Field(&f.ModuleID, model.Exists[models.Module]().Where("active", true)),
		rule.Field(&f.Notes, rule.Max(1000)),
		rule.Field(&f.UserID, model.Exists[models.User]()),
		rule.Field(&f.MemberIDs, rule.Max(50), rule.Each(model.Exists[models.User]())),
	)
}

// For lets an administrator reserve on someone else's behalf: UserID is the person
// responsible, and MemberIDs share the reservation as a group.
type For struct {
	UserID    *int64  `json:"user_id"`
	MemberIDs []int64 `json:"member_ids"`
}

// owner resolves who a reservation is for. Only loans staff may book for other people.
func (f For) owner(ctx context.Context, actor *models.User) (*models.User, []int64, error) {
	members := slices.DeleteFunc(slices.Clone(f.MemberIDs), func(id int64) bool { return f.UserID != nil && id == *f.UserID })
	if (f.UserID == nil || *f.UserID == actor.ID) && len(members) == 0 {
		return actor, nil, nil
	}
	if !actor.BooksForOthers() {
		return nil, nil, problem("user_id", "Mailegu zerbitzuko langileek bakarrik erreserba dezakete beste pertsona batzuentzat.")
	}
	if f.UserID == nil {
		return nil, nil, problem("user_id", "Aukeratu arduraduna.")
	}

	owner, err := model.Find[models.User](ctx, *f.UserID)
	if err != nil {
		return nil, nil, err
	}

	return &owner, members, nil
}

// SpaceRequest is the input for a classroom or studio reservation.
type SpaceRequest struct {
	SpaceID  int64     `json:"space_id"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	ModuleID *int64    `json:"module_id"`
	Notes    *string   `json:"notes"`
	For
}

func (f *SpaceRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SpaceID, rule.Required, model.Exists[models.Space]()),
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.EndsAt, rule.Required, rule.After(&f.StartsAt)),
		rule.Field(&f.ModuleID, model.Exists[models.Module]().Where("active", true)),
		rule.Field(&f.Notes, rule.Max(1000)),
		rule.Field(&f.UserID, model.Exists[models.User]()),
		rule.Field(&f.MemberIDs, rule.Max(50), rule.Each(model.Exists[models.User]())),
	)
}

// ReserveMaterial books units for every line, assigning the newest free units when the
// requester doesn't pick them, and leaves long loans pending an administrator's approval.
func ReserveMaterial(ctx context.Context, actor *models.User, req *MaterialRequest) (*models.Reservation, error) {
	if err := checkWindow(ctx, req.StartsAt, req.EndsAt); err != nil {
		return nil, err
	}
	user, members, err := req.owner(ctx, actor)
	if err != nil {
		return nil, err
	}
	if len(req.Lines) == 0 {
		return nil, problem("lines", "Aukeratu gutxienez material bat.")
	}

	reservation := models.Reservation{
		Kind:     models.KindMaterial,
		UserID:   user.ID,
		StartsAt: req.StartsAt.UTC(),
		EndsAt:   req.EndsAt.UTC(),
		ModuleID: req.ModuleID,
		Notes:    req.Notes,
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		itemIDs, needsApproval, err := assignItems(ctx, req)
		if err != nil {
			return err
		}

		reservation.Status = initialStatus(actor, reservation.Duration(), needsApproval)
		if err := createWithCode(ctx, &reservation); err != nil {
			return err
		}
		if err := addMembers(ctx, &reservation, members); err != nil {
			return err
		}

		lines := make([]models.ReservationItem, len(itemIDs))
		for i, id := range itemIDs {
			lines[i] = models.ReservationItem{ReservationID: reservation.ID, ItemID: id}
		}

		return model.CreateMany(ctx, lines)
	})
	if err != nil {
		return nil, err
	}

	return &reservation, announce(ctx, user, &reservation)
}

// ReserveSpace books a classroom or studio when nobody else holds it.
func ReserveSpace(ctx context.Context, actor *models.User, req *SpaceRequest) (*models.Reservation, error) {
	if err := checkWindow(ctx, req.StartsAt, req.EndsAt); err != nil {
		return nil, err
	}
	user, members, err := req.owner(ctx, actor)
	if err != nil {
		return nil, err
	}

	space, err := model.Find[models.Space](ctx, req.SpaceID)
	if err != nil {
		return nil, err
	}
	if !space.Active {
		return nil, problem("space_id", "Espazio hau ezin da erreserbatu.")
	}

	reservation := models.Reservation{
		Kind:     models.KindSpace,
		UserID:   user.ID,
		SpaceID:  &space.ID,
		StartsAt: req.StartsAt.UTC(),
		EndsAt:   req.EndsAt.UTC(),
		ModuleID: req.ModuleID,
		Notes:    req.Notes,
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		taken, err := SpaceBookings(ctx, space.ID, req.StartsAt, req.EndsAt)
		if err != nil {
			return err
		}
		if len(taken) > 0 {
			return problem("starts_at", "Espazioa erreserbatuta dago ordutegi horretan.")
		}

		reservation.Status = initialStatus(actor, reservation.Duration(), space.RequiresApproval)
		if err := createWithCode(ctx, &reservation); err != nil {
			return err
		}

		return addMembers(ctx, &reservation, members)
	})
	if err != nil {
		return nil, err
	}

	return &reservation, announce(ctx, user, &reservation)
}

// Review approves or rejects a reservation that waits for an administrator.
func Review(ctx context.Context, reviewer *models.User, reservation *models.Reservation, approve bool, note *string) error {
	if reservation.Status != models.StatusPending {
		return problem("status", "Zain dauden erreserbak bakarrik berrikus daitezke.")
	}

	status, kind := models.StatusRejected, "reservation.rejected"
	if approve {
		status, kind = models.StatusApproved, "reservation.approved"
	}

	now := date.Now(ctx)
	changed, err := model.Query[models.Reservation]().
		WhereEq("id", reservation.ID).
		WhereEq("status", models.StatusPending).
		Update(ctx, db.Values{
			"status":      status,
			"reviewed_by": reviewer.ID,
			"reviewed_at": now,
			"review_note": note,
		})
	if err != nil {
		return err
	}
	if changed == 0 {
		return problem("status", "Zain dauden erreserbak bakarrik berrikus daitezke.")
	}

	reservation.Status = status
	reservation.ReviewedBy = &reviewer.ID
	reservation.ReviewedAt = &now
	reservation.ReviewNote = note

	extra := map[string]string{}
	if note != nil {
		extra[":note"] = *note
	}

	return notifyOwner(ctx, reservation, kind, extra)
}

func Cancel(ctx context.Context, reservation *models.Reservation) error {
	if !reservation.IsCancellable(date.Now(ctx)) {
		return problem("status", "Erreserba hau ezin da dagoeneko bertan behera utzi.")
	}

	changed, err := model.Query[models.Reservation]().
		WhereEq("id", reservation.ID).
		WhereEq("status", reservation.Status).
		Update(ctx, db.Values{"status": models.StatusCancelled})
	if err != nil {
		return err
	}
	if changed == 0 {
		return problem("status", "Erreserba hau ezin da dagoeneko bertan behera utzi.")
	}

	reservation.Status = models.StatusCancelled

	return notifyOwner(ctx, reservation, "reservation.cancelled", nil)
}

func checkWindow(ctx context.Context, start, end time.Time) error {
	if start.IsZero() || end.IsZero() {
		return problem("starts_at", "Adierazi hasiera eta amaiera.")
	}
	if !end.After(start) {
		return problem("ends_at", "Entregak hasiera baino beranduago izan behar du.")
	}
	if start.Before(date.Now(ctx).Add(-15 * time.Minute)) {
		return problem("starts_at", "Ezin da iraganean erreserbatu.")
	}
	if end.Sub(start) > MaxReservationLength {
		return problem("ends_at", "Erreserba batek ezin du 21 egun baino gehiago iraun.")
	}

	return nil
}

func initialStatus(user *models.User, length time.Duration, needsApproval bool) models.ReservationStatus {
	if user.IsAdmin() {
		return models.StatusApproved
	}
	if needsApproval || length > models.ApprovalThreshold {
		return models.StatusPending
	}

	return models.StatusApproved
}

func assignItems(ctx context.Context, req *MaterialRequest) ([]int64, bool, error) {
	productIDs := make([]int64, 0, len(req.Lines))
	for _, line := range req.Lines {
		productIDs = append(productIDs, line.ProductID)
	}

	products, err := model.Query[models.Product]().FindMany(ctx, productIDs)
	if err != nil {
		return nil, false, err
	}

	bookings, err := ItemBookings(ctx, productIDs, req.StartsAt, req.EndsAt)
	if err != nil {
		return nil, false, err
	}
	busy := map[int64]bool{}
	for _, booking := range bookings {
		busy[booking.ItemID] = true
	}

	available, err := model.Query[models.Item]().
		WhereIn("product_id", productIDs).
		WhereEq("status", models.ItemAvailable).
		OrderByDesc("number").
		Get(ctx)
	if err != nil {
		return nil, false, err
	}
	byProduct := map[int64][]models.Item{}
	for _, item := range available {
		byProduct[item.ProductID] = append(byProduct[item.ProductID], item)
	}

	needsApproval := false
	var chosen []int64

	for i, line := range req.Lines {
		field := fmt.Sprintf("lines.%d.quantity", i)

		idx := slices.IndexFunc(products, func(p models.Product) bool { return p.ID == line.ProductID })
		if idx < 0 {
			return nil, false, problem(fmt.Sprintf("lines.%d.product_id", i), "Material hau ez dago.")
		}
		needsApproval = needsApproval || products[idx].RequiresApproval

		free := slices.DeleteFunc(slices.Clone(byProduct[line.ProductID]), func(item models.Item) bool {
			return busy[item.ID] || slices.Contains(chosen, item.ID)
		})

		if len(line.ItemIDs) > 0 {
			for _, id := range line.ItemIDs {
				if !slices.ContainsFunc(free, func(item models.Item) bool { return item.ID == id }) {
					return nil, false, problem(field, "Aukeratutako unitateetako bat ez dago erabilgarri ordutegi horretan.")
				}
				chosen = append(chosen, id)
			}

			continue
		}

		if line.Quantity < 1 {
			return nil, false, problem(field, "Kopurua gutxienez 1 izan behar da.")
		}
		if len(free) < line.Quantity {
			return nil, false, problem(field, "Ez dago behar adina unitate libre ordutegi horretan.")
		}
		for _, item := range free[:line.Quantity] {
			chosen = append(chosen, item.ID)
		}
	}

	return chosen, needsApproval, nil
}

const codeAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

func createWithCode(ctx context.Context, reservation *models.Reservation) error {
	for range 5 {
		reservation.Code = randomCode(6)

		taken, err := model.Query[models.Reservation]().WhereEq("code", reservation.Code).Exists(ctx)
		if err != nil {
			return err
		}
		if !taken {
			return model.Create(ctx, reservation)
		}
	}

	return fmt.Errorf("could not generate a unique reservation code")
}

func addMembers(ctx context.Context, reservation *models.Reservation, members []int64) error {
	if len(members) == 0 {
		return nil
	}

	_, err := model.Sync(ctx, reservation, "members", members)

	return err
}

func randomCode(length int) string {
	buf := make([]byte, length)
	_, _ = rand.Read(buf)

	for i := range buf {
		buf[i] = codeAlphabet[int(buf[i])%len(codeAlphabet)]
	}

	return string(buf)
}

func announce(ctx context.Context, user *models.User, reservation *models.Reservation) error {
	if reservation.Status == models.StatusPending {
		if err := NotifyReservation(ctx, user, "reservation.pending", reservation, nil); err != nil {
			return err
		}

		return NotifyReviewers(ctx, reservation, user)
	}

	return NotifyReservation(ctx, user, "reservation.created", reservation, nil)
}

func notifyOwner(ctx context.Context, reservation *models.Reservation, kind string, extra map[string]string) error {
	owner, err := model.Find[models.User](ctx, reservation.UserID)
	if err != nil {
		return err
	}

	return NotifyReservation(ctx, &owner, kind, reservation, extra)
}
