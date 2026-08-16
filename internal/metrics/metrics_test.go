package metrics

import (
	"errors"
	"math"
	"strings"
	"testing"

	"fleet-mpg/internal/parse"
)

// TestConsumptionCompute expects 40 liters over 500 km to be 8.0 L/100km.
func TestConsumptionCompute(t *testing.T) {
	logs := []parse.FuelLog{
		{VehicleID: "V001", Liters: 25, Kilometers: 300},
		{VehicleID: "V001", Liters: 15, Kilometers: 200},
	}

	got, err := Consumption(logs)
	if err != nil {
		t.Fatalf("Consumption returned error: %v", err)
	}
	if math.Abs(got-8.0) > 1e-9 {
		t.Errorf("Consumption = %v, want 8", got)
	}
}

// TestConsumptionNoDistance expects logs without positive distance to report
// ErrNoDistance and a zero rate.
func TestConsumptionNoDistance(t *testing.T) {
	logs := []parse.FuelLog{
		{VehicleID: "V001", Liters: 30, Kilometers: 0},
	}

	got, err := Consumption(logs)
	if err == nil {
		t.Fatalf("Consumption returned nil error, want error; got = %v", got)
	}
	if !errors.Is(err, ErrNoDistance) {
		t.Errorf("err = %v, want ErrNoDistance", err)
	}
	if !strings.Contains(err.Error(), "no distance") {
		t.Errorf("err = %q, want it to contain %q", err.Error(), "no distance")
	}
	if got != 0 {
		t.Errorf("Consumption = %v, want 0 on error", got)
	}
}

// TestPerVehicleNilLogs expects nil logs to produce an empty, non-nil map and no
// error.
func TestPerVehicleNilLogs(t *testing.T) {
	vehicles := []parse.Vehicle{{ID: "V001", Odo: 1000}}

	got, err := PerVehicle(vehicles, nil)
	if err != nil {
		t.Fatalf("PerVehicle returned error: %v", err)
	}
	if got == nil {
		t.Fatal("PerVehicle returned nil map, want empty map")
	}
	if len(got) != 0 {
		t.Errorf("len(got) = %d, want 0", len(got))
	}
}

// TestPerVehicleGrouping expects each vehicle's own logs to be aggregated
// separately into its own L/100km rate.
func TestPerVehicleGrouping(t *testing.T) {
	vehicles := []parse.Vehicle{{ID: "V001"}, {ID: "V002"}}
	logs := []parse.FuelLog{
		{VehicleID: "V001", Liters: 20, Kilometers: 200},
		{VehicleID: "V002", Liters: 30, Kilometers: 200},
		{VehicleID: "V001", Liters: 20, Kilometers: 300},
	}

	got, err := PerVehicle(vehicles, logs)
	if err != nil {
		t.Fatalf("PerVehicle returned error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
	if math.Abs(got["V001"]-8.0) > 1e-9 {
		t.Errorf("got[\"V001\"] = %v, want 8", got["V001"])
	}
	if math.Abs(got["V002"]-15.0) > 1e-9 {
		t.Errorf("got[\"V002\"] = %v, want 15", got["V002"])
	}
}

// TestPerVehicleUnknownVehicle expects a log for an id missing from vehicles to
// be reported as "unknown vehicle: V999".
func TestPerVehicleUnknownVehicle(t *testing.T) {
	vehicles := []parse.Vehicle{{ID: "V001"}}
	logs := []parse.FuelLog{
		{VehicleID: "V999", Liters: 10, Kilometers: 100},
	}

	got, err := PerVehicle(vehicles, logs)
	if err == nil {
		t.Fatalf("PerVehicle returned nil error, want error; got = %v", got)
	}
	if got != nil {
		t.Errorf("got = %v, want nil map on error", got)
	}
	if err.Error() != "unknown vehicle: V999" {
		t.Errorf("err = %q, want %q", err.Error(), "unknown vehicle: V999")
	}
}

// TestTotalCost expects the cost fields to be summed.
func TestTotalCost(t *testing.T) {
	logs := []parse.FuelLog{
		{Cost: 10.25},
		{Cost: 4.75},
	}

	if got := TotalCost(logs); math.Abs(got-15.0) > 1e-9 {
		t.Errorf("TotalCost = %v, want 15", got)
	}
}
