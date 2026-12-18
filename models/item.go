package models

import (
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type ItemStatus string

const (
	ItemAvailable   ItemStatus = "available"
	ItemMaintenance ItemStatus = "maintenance"
	ItemRetired     ItemStatus = "retired"
)

var ItemStatuses = []ItemStatus{ItemAvailable, ItemMaintenance, ItemRetired}

type Item struct {
	ID           int64             `json:"id"`
	ProductID    int64             `json:"product_id"`
	Number       int               `json:"number"`
	Code         string            `json:"code"`
	SerialNumber *string           `json:"serial_number"`
	PurchasedOn  *date.Date        `json:"purchased_on"`
	Components   db.JSON[[]string] `json:"components"`
	Status       ItemStatus        `json:"status" db:",default"`
	Notes        *string           `json:"notes"`
	// LabelDamagedAt is set when the unit came back with a label that would not scan,
	// until someone sticks a new one on.
	LabelDamagedAt *time.Time `json:"label_damaged_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Product *Product `json:"product,omitzero" model:"belongs_to"`
}

func (i Item) Label(productName string) string {
	return fmt.Sprintf("%s %02d", productName, i.Number)
}

// ForViewer hides the purchase date and serial number from everyone but administrators...
func (i Item) ForViewer(viewer *User) Item {
	if viewer != nil && viewer.IsAdmin() {
		return i
	}

	i.SerialNumber = nil
	i.PurchasedOn = nil

	return i
}
