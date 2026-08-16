package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRunNoArgs expects a run without flags to exit with code 2, print usage to
// stderr and write nothing to stdout.
func TestRunNoArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(nil, &stdout, &stderr)
	if code != 2 {
		t.Errorf("code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage: fleet-mpg") {
		t.Errorf("stderr = %q, want it to contain %q", stderr.String(), "usage: fleet-mpg")
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
}

// TestRunMissingFile expects an unreadable input path to exit with code 2.
func TestRunMissingFile(t *testing.T) {
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer

	args := []string{
		"-vehicles", filepath.Join(dir, "missing.csv"),
		"-fuel", "example/fuel.csv",
		"-maint", "example/maint.csv",
	}
	if code := run(args, &stdout, &stderr); code != 2 {
		t.Errorf("code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "error:") {
		t.Errorf("stderr = %q, want it to contain %q", stderr.String(), "error:")
	}
}

// TestRunBadData expects invalid CSV data to exit with code 1 and report the
// invalid field.
func TestRunBadData(t *testing.T) {
	dir := t.TempDir()
	fuel := filepath.Join(dir, "fuel.csv")
	content := "vehicle_id,date,liters,cost,kilometers\nV001,2024-01-05,-1,10,100\n"
	if err := os.WriteFile(fuel, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	var stdout, stderr bytes.Buffer

	args := []string{
		"-vehicles", "example/vehicles.csv",
		"-fuel", fuel,
		"-maint", "example/maint.csv",
	}
	if code := run(args, &stdout, &stderr); code != 1 {
		t.Errorf("code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "invalid liters") {
		t.Errorf("stderr = %q, want it to contain %q", stderr.String(), "invalid liters")
	}
}

// TestRunExample expects the bundled sample CSVs to produce a successful report
// containing the fleet consumption and the per-vehicle sections.
func TestRunExample(t *testing.T) {
	var stdout, stderr bytes.Buffer

	args := []string{
		"-vehicles", "example/vehicles.csv",
		"-fuel", "example/fuel.csv",
		"-maint", "example/maint.csv",
	}
	code := run(args, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, want 0; stderr = %q", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{
		"vehicles: 3",
		"fuel logs: 7",
		"maintenance logs: 3",
		"fleet consumption:",
		"V001 Toyota Hiace",
		"V002 Ford Transit",
		"V003 Mercedes Sprinter",
		"no maintenance history",
		"next due: 186400 km",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout missing %q; got:\n%s", want, out)
		}
	}
}
