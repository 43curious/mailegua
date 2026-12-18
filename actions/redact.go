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

// RedactScan hides admin-only item fields on both the scanned item and its reservation.
func RedactScan(viewer *models.User, scan *Scan) {
	if scan == nil {
		return
	}
	Redact(viewer, scan.Reservation)
	if scan.Item != nil {
		visible := scan.Item.ForViewer(viewer)
		scan.Item = &visible
	}
}
