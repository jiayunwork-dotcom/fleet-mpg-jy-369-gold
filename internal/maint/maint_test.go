package maint

import (
	"errors"
	"strings"
	"testing"

	"fleet-mpg/internal/parse"
)

// TestOverdueTrue expects a vehicle driven past its last service plus the
// interval to be reported overdue with a reason mentioning "overdue".
func TestOverdueTrue(t *testing.T) {
	v := parse.Vehicle{ID: "V001", Odo: 99500}
	logs := []parse.MaintLog{
		{VehicleID: "V001", Date: "2023-11-15", Type: "oil_change", Mileage: 88200},
		{VehicleID: "V002", Date: "2023-12-01", Type: "oil_change", Mileage: 95000},
	}

	overdue, reason, err := Overdue(v, logs, 10000, v.Odo)
	if err != nil {
		t.Fatalf("Overdue returned error: %v", err)
	}
	if !overdue {
		t.Errorf("overdue = false, want true (last service 88200 + 10000 < 99500)")
	}
	if !strings.Contains(reason, "overdue") {
		t.Errorf("reason = %q, want it to contain %q", reason, "overdue")
	}
}

// TestOverdueFalseWithinInterval expects a vehicle still inside its interval to
// be reported as not overdue.
func TestOverdueFalseWithinInterval(t *testing.T) {
	v := parse.Vehicle{ID: "V001", Odo: 182500}
	logs := []parse.MaintLog{
		{VehicleID: "V001", Date: "2023-12-02", Type: "brake_pads", Mileage: 176400},
	}

	overdue, reason, err := Overdue(v, logs, 10000, v.Odo)
	if err != nil {
		t.Fatalf("Overdue returned error: %v", err)
	}
	if overdue {
		t.Errorf("overdue = true, want false (176400 + 10000 >= 182500)")
	}
	if !strings.Contains(reason, "ok") {
		t.Errorf("reason = %q, want it to contain %q", reason, "ok")
	}
}

// TestOverdueNoHistory expects a vehicle without maintenance logs to be not
// overdue, with the no-history reason and no error.
func TestOverdueNoHistory(t *testing.T) {
	v := parse.Vehicle{ID: "V003", Odo: 54300}

	overdue, reason, err := Overdue(v, nil, 10000, v.Odo)
	if err != nil {
		t.Fatalf("Overdue returned error: %v", err)
	}
	if overdue {
		t.Errorf("overdue = true, want false")
	}
	if reason != NoHistoryReason {
		t.Errorf("reason = %q, want %q", reason, NoHistoryReason)
	}
}

// TestNextDue expects the next service odometer to be the latest maintenance
// mileage plus the interval.
func TestNextDue(t *testing.T) {
	v := parse.Vehicle{ID: "V001", Odo: 182500}
	logs := []parse.MaintLog{
		{VehicleID: "V001", Date: "2023-09-12", Type: "oil_change", Mileage: 168000},
		{VehicleID: "V001", Date: "2023-12-02", Type: "brake_pads", Mileage: 176400},
	}

	got, err := NextDue(v, logs, 10000)
	if err != nil {
		t.Fatalf("NextDue returned error: %v", err)
	}
	if got != 186400 {
		t.Errorf("NextDue = %v, want 186400", got)
	}
}

// TestNextDueNoHistory expects the interval to be counted from the current
// odometer when there is no maintenance history.
func TestNextDueNoHistory(t *testing.T) {
	v := parse.Vehicle{ID: "V003", Odo: 54300}

	got, err := NextDue(v, nil, 10000)
	if err != nil {
		t.Fatalf("NextDue returned error: %v", err)
	}
	if got != 64300 {
		t.Errorf("NextDue = %v, want 64300", got)
	}
}

// TestOverdueInvalidInterval expects a non-positive interval to be rejected.
func TestOverdueInvalidInterval(t *testing.T) {
	v := parse.Vehicle{ID: "V001", Odo: 1000}

	overdue, reason, err := Overdue(v, nil, 0, v.Odo)
	if err == nil {
		t.Fatal("Overdue returned nil error, want error")
	}
	if !errors.Is(err, ErrInvalidInterval) {
		t.Errorf("err = %v, want ErrInvalidInterval", err)
	}
	if overdue {
		t.Errorf("overdue = true, want false on error")
	}
	if reason != "" {
		t.Errorf("reason = %q, want empty on error", reason)
	}
}
