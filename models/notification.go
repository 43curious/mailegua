package models

import (
	"slices"
	"time"

	"go.laravel.com/db"
)

type Notification struct {
	ID        int64                   `json:"id"`
	UserID    int64                   `json:"user_id"`
	Type      string                  `json:"type"`
	Data      db.JSON[map[string]any] `json:"data"`
	URL       *string                 `json:"url"`
	ReadAt    *time.Time              `json:"read_at"`
	CreatedAt time.Time               `json:"created_at"`
	UpdatedAt time.Time               `json:"updated_at"`
}

// NotificationFilters sorts notification types into the inbox's filters. Every type not
// listed here falls under "other".
var NotificationFilters = map[string][]string{
	"overdue":   {"reservation.overdue"},
	"approvals": {"reservation.pending", "reservation.awaiting_review", "reservation.approved", "reservation.rejected"},
}

// NotificationFilter names the filter a notification type falls under.
func NotificationFilter(kind string) string {
	for filter, kinds := range NotificationFilters {
		if slices.Contains(kinds, kind) {
			return filter
		}
	}

	return "other"
}
