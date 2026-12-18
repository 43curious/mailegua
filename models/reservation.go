package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
)

type ReservationKind string

const (
	KindMaterial ReservationKind = "material"
	KindSpace    ReservationKind = "space"
)

type ReservationStatus string

const (
	StatusPending    ReservationStatus = "pending"
	StatusApproved   ReservationStatus = "approved"
	StatusRejected   ReservationStatus = "rejected"
	StatusCancelled  ReservationStatus = "cancelled"
	StatusCheckedOut ReservationStatus = "checked_out"
	StatusReturned   ReservationStatus = "returned"
)

// BlockingStatuses hold their items or space so nobody else can book them...
var BlockingStatuses = []ReservationStatus{StatusPending, StatusApproved, StatusCheckedOut}

const ApprovalThreshold = 72 * time.Hour

type Reservation struct {
	ID                int64             `json:"id"`
	Code              string            `json:"code"`
	Kind              ReservationKind   `json:"kind"`
	UserID            int64             `json:"user_id"`
	SpaceID           *int64            `json:"space_id"`
	StartsAt          time.Time         `json:"starts_at"`
	EndsAt            time.Time         `json:"ends_at"`
	Status            ReservationStatus `json:"status"`
	ModuleID          *int64            `json:"module_id"`
	Notes             *string           `json:"notes"`
	ReviewedBy        *int64            `json:"reviewed_by"`
	ReviewedAt        *time.Time        `json:"reviewed_at"`
	ReviewNote        *string           `json:"review_note"`
	CheckedOutAt      *time.Time        `json:"checked_out_at"`
	ReturnedAt        *time.Time        `json:"returned_at"`
	RemindedAt        *time.Time        `json:"-"`
	OverdueNotifiedAt *time.Time        `json:"-"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`

	User     *User             `json:"user,omitzero" model:"belongs_to"`
	Space    *Space            `json:"space,omitzero" model:"belongs_to"`
	Module   *Module           `json:"module,omitzero" model:"belongs_to"`
	Reviewer *User             `json:"reviewer,omitzero" model:"belongs_to,foreign_key=reviewed_by"`
	Items    []ReservationItem `json:"items,omitzero" model:"has_many"`
	Members  []User            `json:"members,omitzero" model:"belongs_to_many,table=reservation_members,parent_column=reservation_id,related_column=user_id"`
}

func (Reservation) RouteKeyName() string { return "code" }

func (r Reservation) Duration() time.Duration {
	return r.EndsAt.Sub(r.StartsAt)
}

func (r Reservation) IsOverdue(now time.Time) bool {
	return r.Status == StatusCheckedOut && now.After(r.EndsAt)
}

func (r Reservation) IsCancellable(now time.Time) bool {
	switch r.Status {
	case StatusPending:
		return true
	case StatusApproved:
		if r.Kind == KindSpace {
			return now.Before(r.EndsAt)
		}

		return now.Before(r.StartsAt)
	default:
		return false
	}
}

// MemberClause matches the reservations a user shares as a member of a group.
const MemberClause = "exists (select 1 from reservation_members m where m.reservation_id = reservations.id and m.user_id = ?)"

func ViewReservation(reservation *Reservation) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.ID == reservation.UserID || user.HasRole(RoleAdmin, RoleStaff, RoleIntern) {
			return nil
		}

		member, err := model.Query[Reservation]().WhereEq("id", reservation.ID).WhereRaw(MemberClause, user.ID).Exists(ctx)
		if err != nil {
			return err
		}

		return auth.Allow(member)
	}
}

func CancelReservation(reservation *Reservation) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if !reservation.IsCancellable(date.Now(ctx)) {
			return auth.Deny("Erreserba hau ezin da dagoeneko bertan behera utzi.")
		}

		return auth.Allow(user.ID == reservation.UserID || user.IsAdmin())
	}
}
