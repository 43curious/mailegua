package actions

import "app/models"

// Redact hides the purchase date and serial number of every item in the reservations
// from viewers who aren't administrators.
func Redact(viewer *models.User, reservations ...*models.Reservation) {
	for _, reservation := range reservations {
		if reservation == nil {
			continue
		}

		for i := range reservation.Items {
			if item := reservation.Items[i].Item; item != nil {
				visible := item.ForViewer(viewer)
				reservation.Items[i].Item = &visible
			}
		}
	}
}
