// Package parse reads fleet CSV inputs (vehicles, fuel logs, maintenance logs)
// into typed records.
package parse

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// Vehicle is one fleet vehicle and its current odometer reading in kilometers.
type Vehicle struct {
	ID    string
	Make  string
	Model string
	Odo   float64
}

// FuelLog is a single fill-up. Kilometers is the distance driven since the
// previous fill-up.
type FuelLog struct {
	VehicleID  string
	Date       string
	Liters     float64
	Cost       float64
	Kilometers float64
}

// MaintLog is a maintenance event performed at the given odometer reading.
type MaintLog struct {
	VehicleID string
	Date      string
	Type      string
	Mileage   float64
}

// record is a data row plus its 1-based source line, used for error messages.
type record struct {
	line   int
	fields []string
}

// readRecords decodes CSV rows, drops an optional header row and blank lines,
// and requires every remaining row to have exactly want fields.
func readRecords(r io.Reader, want int, kind string) ([]record, error) {
	if r == nil {
		return nil, fmt.Errorf("invalid %s input: nil reader", kind)
	}
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("invalid %s csv: %w", kind, err)
	}
	out := make([]record, 0, len(rows))
	for i, row := range rows {
		line := i + 1
		if i == 0 && len(row) > 0 {
			row[0] = strings.TrimPrefix(row[0], "\ufeff")
		}
		if isBlankRow(row) {
			continue
		}
		if i == 0 && strings.EqualFold(strings.TrimSpace(row[0]), "vehicle_id") {
			continue
		}
		if len(row) != want {
			return nil, fmt.Errorf("invalid %s record on line %d: got %d fields, want %d", kind, line, len(row), want)
		}
		fields := make([]string, len(row))
		for j, f := range row {
			fields[j] = strings.TrimSpace(f)
		}
		out = append(out, record{line: line, fields: fields})
	}
	return out, nil
}

func isBlankRow(row []string) bool {
	for _, f := range row {
		if strings.TrimSpace(f) != "" {
			return false
		}
	}
	return true
}

// parseNonNegative parses a numeric field that must be finite and >= 0.
func parseNonNegative(s, field string, line int) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s on line %d: %q is not a number", field, line, s)
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("invalid %s on line %d: %q is not a finite number", field, line, s)
	}
	if v < 0 {
		return 0, fmt.Errorf("invalid %s on line %d: %g is negative", field, line, v)
	}
	return v, nil
}

func requireID(s string, line int) (string, error) {
	if s == "" {
		return "", fmt.Errorf("invalid vehicle_id on line %d: empty", line)
	}
	return s, nil
}

// ParseVehicles reads rows of vehicle_id,make,model,odo_mileage.
func ParseVehicles(r io.Reader) ([]Vehicle, error) {
	recs, err := readRecords(r, 4, "vehicles")
	if err != nil {
		return nil, err
	}
	out := make([]Vehicle, 0, len(recs))
	for _, rec := range recs {
		id, err := requireID(rec.fields[0], rec.line)
		if err != nil {
			return nil, err
		}
		odo, err := parseNonNegative(rec.fields[3], "odo_mileage", rec.line)
		if err != nil {
			return nil, err
		}
		out = append(out, Vehicle{
			ID:    id,
			Make:  rec.fields[1],
			Model: rec.fields[2],
			Odo:   odo,
		})
	}
	return out, nil
}

// ParseFuelLogs reads rows of vehicle_id,date,liters,cost,kilometers.
// Non-numeric or negative liters, cost or kilometers produce an error.
func ParseFuelLogs(r io.Reader) ([]FuelLog, error) {
	recs, err := readRecords(r, 5, "fuel")
	if err != nil {
		return nil, err
	}
	out := make([]FuelLog, 0, len(recs))
	for _, rec := range recs {
		id, err := requireID(rec.fields[0], rec.line)
		if err != nil {
			return nil, err
		}
		liters, err := parseNonNegative(rec.fields[2], "liters", rec.line)
		if err != nil {
			return nil, err
		}
		cost, err := parseNonNegative(rec.fields[3], "cost", rec.line)
		if err != nil {
			return nil, err
		}
		km, err := parseNonNegative(rec.fields[4], "kilometers", rec.line)
		if err != nil {
			return nil, err
		}
		out = append(out, FuelLog{
			VehicleID:  id,
			Date:       rec.fields[1],
			Liters:     liters,
			Cost:       cost,
			Kilometers: km,
		})
	}
	return out, nil
}

// ParseMaintLogs reads rows of vehicle_id,date,type,mileage.
// Non-numeric or negative mileage produces an error.
func ParseMaintLogs(r io.Reader) ([]MaintLog, error) {
	recs, err := readRecords(r, 4, "maint")
	if err != nil {
		return nil, err
	}
	out := make([]MaintLog, 0, len(recs))
	for _, rec := range recs {
		id, err := requireID(rec.fields[0], rec.line)
		if err != nil {
			return nil, err
		}
		mileage, err := parseNonNegative(rec.fields[3], "mileage", rec.line)
		if err != nil {
			return nil, err
		}
		out = append(out, MaintLog{
			VehicleID: id,
			Date:      rec.fields[1],
			Type:      rec.fields[2],
			Mileage:   mileage,
		})
	}
	return out, nil
}
