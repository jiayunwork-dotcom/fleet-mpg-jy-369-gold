// Package maint evaluates maintenance due-status for fleet vehicles.
package maint

import (
	"errors"
	"fmt"

	"fleet-mpg/internal/parse"
)

// ErrInvalidInterval is returned when the service interval is not positive.
var ErrInvalidInterval = errors.New("invalid interval")

// NoHistoryReason is the reason reported when a vehicle has no maintenance logs.
const NoHistoryReason = "no maintenance history"

// latestMileage returns the highest maintenance mileage recorded for the given
// vehicle id and whether any log was found.
func latestMileage(id string, logs []parse.MaintLog) (float64, bool) {
	var latest float64
	found := false
	for _, l := range logs {
		if l.VehicleID != id {
			continue
		}
		if !found || l.Mileage > latest {
			latest = l.Mileage
			found = true
		}
	}
	return latest, found
}

// Overdue reports whether the vehicle is past its service interval at nowOdo.
// A vehicle without maintenance history is not overdue and reports
// NoHistoryReason. The interval must be positive.
func Overdue(v parse.Vehicle, logs []parse.MaintLog, intervalKm float64, nowOdo float64) (bool, string, error) {
	if intervalKm <= 0 {
		return false, "", fmt.Errorf("%w: %g", ErrInvalidInterval, intervalKm)
	}
	latest, found := latestMileage(v.ID, logs)
	if !found {
		return false, NoHistoryReason, nil
	}
	due := latest + intervalKm
	if due < nowOdo {
		reason := fmt.Sprintf("overdue: last service at %.0f km, due at %.0f km, now %.0f km", latest, due, nowOdo)
		return true, reason, nil
	}
	reason := fmt.Sprintf("ok: last service at %.0f km, next due at %.0f km, now %.0f km", latest, due, nowOdo)
	return false, reason, nil
}

// NextDue returns the odometer reading at which the next service is due. With no
// maintenance history the interval is counted from the vehicle's current
// odometer. The interval must be positive.
func NextDue(v parse.Vehicle, logs []parse.MaintLog, intervalKm float64) (float64, error) {
	if intervalKm <= 0 {
		return 0, fmt.Errorf("%w: %g", ErrInvalidInterval, intervalKm)
	}
	latest, found := latestMileage(v.ID, logs)
	if !found {
		return v.Odo + intervalKm, nil
	}
	return latest + intervalKm, nil
}
