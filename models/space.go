package models

import "time"

type Space struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	Kind             string    `json:"kind"`
	Location         *string   `json:"location"`
	Capacity         int       `json:"capacity" db:",default"`
	Description      *string   `json:"description"`
	RequiresApproval bool      `json:"requires_approval"`
	Active           bool      `json:"active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
