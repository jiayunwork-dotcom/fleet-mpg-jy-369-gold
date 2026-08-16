package parse

import (
	"strings"
	"testing"
)

// TestParseFuelLogsValid expects every data row to become one FuelLog with the
// header row skipped and numeric fields converted.
func TestParseFuelLogsValid(t *testing.T) {
	in := "vehicle_id,date,liters,cost,kilometers\n" +
		"V001,2024-01-05,40,55.5,500\n" +
		"V002,2024-01-06,20.5,28.25,250\n"

	logs, err := ParseFuelLogs(strings.NewReader(in))
	if err != nil {
		t.Fatalf("ParseFuelLogs returned error: %v", err)
	}
	if len(logs) != 2 {
		t.Fatalf("len(logs) = %d, want 2", len(logs))
	}
	if logs[0].VehicleID != "V001" {
		t.Errorf("logs[0].VehicleID = %q, want %q", logs[0].VehicleID, "V001")
	}
	if logs[0].Date != "2024-01-05" {
		t.Errorf("logs[0].Date = %q, want %q", logs[0].Date, "2024-01-05")
	}
	if logs[0].Liters != 40 {
		t.Errorf("logs[0].Liters = %v, want 40", logs[0].Liters)
	}
	if logs[0].Cost != 55.5 {
		t.Errorf("logs[0].Cost = %v, want 55.5", logs[0].Cost)
	}
	if logs[0].Kilometers != 500 {
		t.Errorf("logs[0].Kilometers = %v, want 500", logs[0].Kilometers)
	}
	if logs[1].VehicleID != "V002" {
		t.Errorf("logs[1].VehicleID = %q, want %q", logs[1].VehicleID, "V002")
	}
	if logs[1].Liters != 20.5 {
		t.Errorf("logs[1].Liters = %v, want 20.5", logs[1].Liters)
	}
	if logs[1].Kilometers != 250 {
		t.Errorf("logs[1].Kilometers = %v, want 250", logs[1].Kilometers)
	}
}

// TestParseFuelLogsNegativeLiters expects a negative liters value to be
// rejected with an "invalid liters" error and no records returned.
func TestParseFuelLogsNegativeLiters(t *testing.T) {
	in := "vehicle_id,date,liters,cost,kilometers\n" +
		"V001,2024-01-05,-5,55.5,500\n"

	logs, err := ParseFuelLogs(strings.NewReader(in))
	if err == nil {
		t.Fatalf("ParseFuelLogs returned nil error, want error; logs = %v", logs)
	}
	if logs != nil {
		t.Errorf("logs = %v, want nil on error", logs)
	}
	if !strings.Contains(err.Error(), "invalid liters") {
		t.Errorf("err = %q, want it to contain %q", err.Error(), "invalid liters")
	}
}

// TestParseFuelLogsNonNumericKilometers expects a non-numeric kilometers value
// to be rejected with an "invalid kilometers" error.
func TestParseFuelLogsNonNumericKilometers(t *testing.T) {
	in := "vehicle_id,date,liters,cost,kilometers\n" +
		"V001,2024-01-05,40,55.5,abc\n"

	if _, err := ParseFuelLogs(strings.NewReader(in)); err == nil {
		t.Fatal("ParseFuelLogs returned nil error, want error")
	} else if !strings.Contains(err.Error(), "invalid kilometers") {
		t.Errorf("err = %q, want it to contain %q", err.Error(), "invalid kilometers")
	}
}

// TestParseVehiclesValid expects each data row to become one Vehicle with the
// odometer parsed as a float.
func TestParseVehiclesValid(t *testing.T) {
	in := "vehicle_id,make,model,odo_mileage\n" +
		"V001,Toyota,Hiace,182500\n" +
		"V002,Ford,Transit,96400.5\n"

	vehicles, err := ParseVehicles(strings.NewReader(in))
	if err != nil {
		t.Fatalf("ParseVehicles returned error: %v", err)
	}
	if len(vehicles) != 2 {
		t.Fatalf("len(vehicles) = %d, want 2", len(vehicles))
	}
	if vehicles[0].ID != "V001" {
		t.Errorf("vehicles[0].ID = %q, want %q", vehicles[0].ID, "V001")
	}
	if vehicles[0].Make != "Toyota" {
		t.Errorf("vehicles[0].Make = %q, want %q", vehicles[0].Make, "Toyota")
	}
	if vehicles[0].Model != "Hiace" {
		t.Errorf("vehicles[0].Model = %q, want %q", vehicles[0].Model, "Hiace")
	}
	if vehicles[0].Odo != 182500 {
		t.Errorf("vehicles[0].Odo = %v, want 182500", vehicles[0].Odo)
	}
	if vehicles[1].Odo != 96400.5 {
		t.Errorf("vehicles[1].Odo = %v, want 96400.5", vehicles[1].Odo)
	}
}

// TestParseMaintLogsNegativeMileage expects a negative mileage value to be
// rejected with an "invalid mileage" error.
func TestParseMaintLogsNegativeMileage(t *testing.T) {
	in := "vehicle_id,date,type,mileage\n" +
		"V001,2023-09-12,oil_change,-1\n"

	if _, err := ParseMaintLogs(strings.NewReader(in)); err == nil {
		t.Fatal("ParseMaintLogs returned nil error, want error")
	} else if !strings.Contains(err.Error(), "invalid mileage") {
		t.Errorf("err = %q, want it to contain %q", err.Error(), "invalid mileage")
	}
}

// TestParseMaintLogsValid expects valid rows to parse and keep their type and
// mileage values.
func TestParseMaintLogsValid(t *testing.T) {
	in := "vehicle_id,date,type,mileage\n" +
		"V001,2023-09-12,oil_change,168000\n" +
		"V001,2023-12-02,brake_pads,176400\n"

	logs, err := ParseMaintLogs(strings.NewReader(in))
	if err != nil {
		t.Fatalf("ParseMaintLogs returned error: %v", err)
	}
	if len(logs) != 2 {
		t.Fatalf("len(logs) = %d, want 2", len(logs))
	}
	if logs[0].Type != "oil_change" {
		t.Errorf("logs[0].Type = %q, want %q", logs[0].Type, "oil_change")
	}
	if logs[1].Mileage != 176400 {
		t.Errorf("logs[1].Mileage = %v, want 176400", logs[1].Mileage)
	}
}

// TestParseVehiclesShortRow expects a row with too few fields to be reported as
// an invalid record.
func TestParseVehiclesShortRow(t *testing.T) {
	in := "vehicle_id,make,model,odo_mileage\n" +
		"V001,Toyota,Hiace\n"

	if _, err := ParseVehicles(strings.NewReader(in)); err == nil {
		t.Fatal("ParseVehicles returned nil error, want error")
	} else if !strings.Contains(err.Error(), "invalid vehicles record") {
		t.Errorf("err = %q, want it to contain %q", err.Error(), "invalid vehicles record")
	}
}

// TestParseVehiclesHeaderOnly expects header-only input to yield zero vehicles
// and no error.
func TestParseVehiclesHeaderOnly(t *testing.T) {
	vehicles, err := ParseVehicles(strings.NewReader("vehicle_id,make,model,odo_mileage\n"))
	if err != nil {
		t.Fatalf("ParseVehicles returned error: %v", err)
	}
	if len(vehicles) != 0 {
		t.Errorf("len(vehicles) = %d, want 0", len(vehicles))
	}
}
