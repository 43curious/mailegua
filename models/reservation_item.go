package models

import "time"

type ReservationItem struct {
	ID            int64      `json:"id"`
	ReservationID int64      `json:"reservation_id"`
	ItemID        int64      `json:"item_id"`
	PreparedAt    *time.Time `json:"prepared_at"`
	CheckedOutAt  *time.Time `json:"checked_out_at"`
	ReturnedAt    *time.Time `json:"returned_at"`
	// ReturnedByHand is true when the desk checked the unit in without scanning it.
	ReturnedByHand bool      `json:"returned_by_hand" db:",default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Item        *Item        `json:"item,omitzero" model:"belongs_to"`
	Reservation *Reservation `json:"reservation,omitzero" model:"belongs_to"`
}
