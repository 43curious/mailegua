package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Booking is one stretch of time during which an item or a space is taken.
type Booking struct {
	ReservationID int64                    `json:"reservation_id"`
	ItemID        int64                    `json:"item_id,omitempty"`
	SpaceID       int64                    `json:"space_id,omitempty"`
	StartsAt      time.Time                `json:"starts_at"`
	EndsAt        time.Time                `json:"ends_at"`
	Status        models.ReservationStatus `json:"status"`
	// Holder is who has it: what people booking need to see, rather than the status.
	Holder string `json:"holder"`
}

type ItemAvailability struct {
	ID       int64             `json:"id"`
	Number   int               `json:"number"`
	Code     string            `json:"code"`
	Label    string            `json:"label"`
	Status   models.ItemStatus `json:"status"`
	Free     bool              `json:"free"`
	Bookings []Booking         `json:"bookings"`
}

type ProductAvailability struct {
	Product models.Product     `json:"product"`
	Total   int                `json:"total"`
	Free    int                `json:"free"`
	Items   []ItemAvailability `json:"items"`
}

func overlappingClause(ctx context.Context, from, to time.Time) (string, []any) {
	if date.Now(ctx).UTC().After(from.UTC()) {
		return `r.status in (?, ?, ?) and r.starts_at < ? and (r.ends_at > ? or r.status = ?)`, []any{
			models.StatusPending, models.StatusApproved, models.StatusCheckedOut,
			to.UTC(), from.UTC(), models.StatusCheckedOut,
		}
	}

	return `r.status in (?, ?, ?) and r.starts_at < ? and r.ends_at > ?`, []any{
		models.StatusPending, models.StatusApproved, models.StatusCheckedOut,
		to.UTC(), from.UTC(),
	}
}

// ItemBookings lists the bookings that hold any of the product's items between from and to.
// An overdue loan holds its item until it comes back, so it counts as running until now...
func ItemBookings(ctx context.Context, productIDs []int64, from, to time.Time) ([]Booking, error) {
	if len(productIDs) == 0 {
		return nil, nil
	}

	clause, blocking := overlappingClause(ctx, from, to)
	query := fmt.Sprintf(`select r.id as reservation_id, ri.item_id, r.starts_at, r.ends_at, r.status, u.name as holder
		from reservation_items ri
		join reservations r on r.id = ri.reservation_id
		join users u on u.id = r.user_id
		join items i on i.id = ri.item_id
		where i.product_id in (%s) and ri.returned_at is null and %s
		order by r.starts_at`, placeholders(len(productIDs)), clause)

	args := make([]any, 0, len(productIDs)+len(blocking))
	for _, id := range productIDs {
		args = append(args, id)
	}
	args = append(args, blocking...)

	bookings, err := db.Select[Booking](ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("item bookings: %w", err)
	}

	return extendOverdue(ctx, bookings), nil
}

// SpaceBookings lists the bookings that hold the space between from and to.
func SpaceBookings(ctx context.Context, spaceID int64, from, to time.Time) ([]Booking, error) {
	return SpacesBookings(ctx, []int64{spaceID}, from, to)
}

// SpacesBookings lists the bookings that hold any of the spaces between from and to.
func SpacesBookings(ctx context.Context, spaceIDs []int64, from, to time.Time) ([]Booking, error) {
	if len(spaceIDs) == 0 {
		return nil, nil
	}

	clause, blocking := overlappingClause(ctx, from, to)
	query := fmt.Sprintf(`select r.id as reservation_id, r.space_id, r.starts_at, r.ends_at, r.status, u.name as holder
		from reservations r
		join users u on u.id = r.user_id
		where r.space_id in (%s) and %s
		order by r.starts_at`, placeholders(len(spaceIDs)), clause)

	args := make([]any, 0, len(spaceIDs)+len(blocking))
	for _, id := range spaceIDs {
		args = append(args, id)
	}
	args = append(args, blocking...)

	bookings, err := db.Select[Booking](ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("space bookings: %w", err)
	}

	return extendOverdue(ctx, bookings), nil
}

// Availability describes how many units of each product are free for the whole of [from, to),
// and when each unit is taken inside that window.
func Availability(ctx context.Context, products []models.Product, from, to time.Time) ([]ProductAvailability, error) {
	if len(products) == 0 {
		return []ProductAvailability{}, nil
	}

	ids := make([]int64, len(products))
	for i, product := range products {
		ids[i] = product.ID
	}

	items, err := model.Query[models.Item]().
		WhereIn("product_id", ids).
		WhereNe("status", models.ItemRetired).
		OrderByDesc("number").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	bookings, err := ItemBookings(ctx, ids, from, to)
	if err != nil {
		return nil, err
	}

	byItem := map[int64][]Booking{}
	for _, booking := range bookings {
		byItem[booking.ItemID] = append(byItem[booking.ItemID], booking)
	}

	byProduct := map[int64][]models.Item{}
	for _, item := range items {
		byProduct[item.ProductID] = append(byProduct[item.ProductID], item)
	}

	result := make([]ProductAvailability, 0, len(products))
	for _, product := range products {
		entry := ProductAvailability{Product: product, Items: []ItemAvailability{}}

		for _, item := range byProduct[product.ID] {
			free := item.Status == models.ItemAvailable && len(byItem[item.ID]) == 0
			entry.Total++
			if free {
				entry.Free++
			}

			taken := byItem[item.ID]
			if taken == nil {
				taken = []Booking{}
			}

			entry.Items = append(entry.Items, ItemAvailability{
				ID:       item.ID,
				Number:   item.Number,
				Code:     item.Code,
				Label:    item.Label(product.Name),
				Status:   item.Status,
				Free:     free,
				Bookings: taken,
			})
		}

		result = append(result, entry)
	}

	return result, nil
}

func extendOverdue(ctx context.Context, bookings []Booking) []Booking {
	now := date.Now(ctx)

	for i, booking := range bookings {
		if booking.Status == models.StatusCheckedOut && booking.EndsAt.Before(now) {
			bookings[i].EndsAt = now
		}
	}

	return bookings
}

func placeholders(n int) string {
	if n == 0 {
		return ""
	}

	out := "?"
	for range n - 1 {
		out += ", ?"
	}

	return out
}
