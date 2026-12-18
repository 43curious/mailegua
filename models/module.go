package models

import "time"

// Module is a course module (such as "IKO 4.5") that a reservation is made for.
type Module struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	Name      *string   `json:"name"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (m Module) Label() string {
	if m.Name == nil || *m.Name == "" {
		return m.Code
	}

	return m.Code + " · " + *m.Name
}
