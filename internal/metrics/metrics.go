// Package metrics computes fuel-consumption metrics from parsed fuel logs.
package metrics

import (
	"errors"
	"fmt"

	"fleet-mpg/internal/parse"
)

// ErrNoDistance is returned when the logs carry no positive distance and a
// consumption rate cannot be computed.
var ErrNoDistance = errors.New("no distance")

// Consumption returns the average fuel consumption in liters per 100 km for the
// given logs. It returns ErrNoDistance when the total distance is not positive.
func Consumption(logs []parse.FuelLog) (float64, error) {
	var totalLiters, totalKm float64
	for _, l := range logs {
		totalLiters += l.Liters
		totalKm += l.Kilometers
	}
	if totalKm <= 0 {
		return 0, ErrNoDistance
	}
	return totalLiters / totalKm * 100, nil
}

// PerVehicle groups the fuel logs by vehicle id and returns the consumption in
// liters per 100 km for every vehicle that has logs. A log referencing an id
// that is not in vehicles is an error. Nil logs yield an empty map and no error.
func PerVehicle(vehicles []parse.Vehicle, logs []parse.FuelLog) (map[string]float64, error) {
	out := make(map[string]float64)
	if logs == nil {
		return out, nil
	}
	known := make(map[string]bool, len(vehicles))
	for _, v := range vehicles {
		known[v.ID] = true
	}
	order := make([]string, 0, len(vehicles))
	grouped := make(map[string][]parse.FuelLog)
	for _, l := range logs {
		if !known[l.VehicleID] {
			return nil, fmt.Errorf("unknown vehicle: %s", l.VehicleID)
		}
		if _, seen := grouped[l.VehicleID]; !seen {
			order = append(order, l.VehicleID)
		}
		grouped[l.VehicleID] = append(grouped[l.VehicleID], l)
	}
	for _, id := range order {
		rate, err := Consumption(grouped[id])
		if err != nil {
			return nil, fmt.Errorf("vehicle %s: %w", id, err)
		}
		out[id] = rate
	}
	return out, nil
}

// TotalCost returns the sum of the cost field across the given logs.
func TotalCost(logs []parse.FuelLog) float64 {
	var total float64
	for _, l := range logs {
		total += l.Cost
	}
	return total
}
