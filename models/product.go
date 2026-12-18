package models

import (
	"time"

	"go.laravel.com/db"
)

type Product struct {
	ID               int64             `json:"id"`
	Name             string            `json:"name"`
	Category         string            `json:"category"`
	Description      *string           `json:"description"`
	Components       db.JSON[[]string] `json:"components"`
	RequiresApproval bool              `json:"requires_approval"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`

	Items      []Item `json:"items,omitzero" model:"has_many"`
	ItemsCount *int   `json:"items_count,omitzero" model:"count"`
}
