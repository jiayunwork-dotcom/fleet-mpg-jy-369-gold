// Command fleet-mpg analyzes fleet fuel efficiency and maintenance due-status
// from three CSV inputs.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"

	"fleet-mpg/internal/maint"
	"fleet-mpg/internal/metrics"
	"fleet-mpg/internal/parse"
)

const defaultIntervalKm = 10000

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// inputError marks a problem with the command line or with opening an input
// file, which exits with status 2 rather than 1.
type inputError struct {
	err error
}

func (e *inputError) Error() string { return e.err.Error() }
func (e *inputError) Unwrap() error { return e.err }

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: fleet-mpg -vehicles <vehicles.csv> -fuel <fuel.csv> -maint <maint.csv> [-interval <km>]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  -vehicles  CSV of vehicle_id,make,model,odo_mileage")
	fmt.Fprintln(w, "  -fuel      CSV of vehicle_id,date,liters,cost,kilometers")
	fmt.Fprintln(w, "  -maint     CSV of vehicle_id,date,type,mileage")
	fmt.Fprintf(w, "  -interval  service interval in km (default %d)\n", defaultIntervalKm)
}

// run parses the flags, produces the report and returns the process exit code:
// 0 on success, 2 for bad usage or unreadable input, 1 for bad data.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("fleet-mpg", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { usage(stderr) }

	vehiclesPath := fs.String("vehicles", "", "path to vehicles CSV")
	fuelPath := fs.String("fuel", "", "path to fuel CSV")
	maintPath := fs.String("maint", "", "path to maintenance CSV")
	intervalKm := fs.Float64("interval", defaultIntervalKm, "service interval in km")

	if err := fs.Parse(args); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintf(stderr, "error: %v\n", err)
		}
		usage(stderr)
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "error: unexpected argument %q\n", fs.Arg(0))
		usage(stderr)
		return 2
	}
	if *vehiclesPath == "" || *fuelPath == "" || *maintPath == "" {
		fmt.Fprintln(stderr, "error: -vehicles, -fuel and -maint are all required")
		usage(stderr)
		return 2
	}
	if *intervalKm <= 0 {
		fmt.Fprintf(stderr, "error: -interval must be positive, got %g\n", *intervalKm)
		usage(stderr)
		return 2
	}

	if err := report(stdout, *vehiclesPath, *fuelPath, *maintPath, *intervalKm); err != nil {
		var ie *inputError
		if errors.As(err, &ie) {
			fmt.Fprintf(stderr, "error: %v\n", ie.err)
			usage(stderr)
			return 2
		}
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

// report loads the three inputs and writes the analysis to w.
func report(w io.Writer, vehiclesPath, fuelPath, maintPath string, intervalKm float64) error {
	vehicles, err := loadVehicles(vehiclesPath)
	if err != nil {
		return err
	}
	fuelLogs, err := loadFuelLogs(fuelPath)
	if err != nil {
		return err
	}
	maintLogs, err := loadMaintLogs(maintPath)
	if err != nil {
		return err
	}
	if len(vehicles) == 0 {
		return errors.New("no vehicles in " + vehiclesPath)
	}

	perVehicle, err := metrics.PerVehicle(vehicles, fuelLogs)
	if err != nil {
		return err
	}
	overall, err := metrics.Consumption(fuelLogs)
	if err != nil {
		return err
	}

	fmt.Fprintf(w, "vehicles: %d\n", len(vehicles))
	fmt.Fprintf(w, "fuel logs: %d\n", len(fuelLogs))
	fmt.Fprintf(w, "maintenance logs: %d\n", len(maintLogs))
	fmt.Fprintf(w, "fleet consumption: %.2f L/100km\n", overall)
	fmt.Fprintf(w, "fuel cost: %.2f\n", metrics.TotalCost(fuelLogs))
	fmt.Fprintf(w, "service interval: %.0f km\n", intervalKm)
	fmt.Fprintln(w)

	sorted := make([]parse.Vehicle, len(vehicles))
	copy(sorted, vehicles)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })

	for _, v := range sorted {
		fmt.Fprintf(w, "%s %s %s\n", v.ID, v.Make, v.Model)
		fmt.Fprintf(w, "  odometer: %.0f km\n", v.Odo)
		if rate, ok := perVehicle[v.ID]; ok {
			fmt.Fprintf(w, "  consumption: %.2f L/100km\n", rate)
		} else {
			fmt.Fprintln(w, "  consumption: n/a (no fuel logs)")
		}
		overdue, reason, err := maint.Overdue(v, maintLogs, intervalKm, v.Odo)
		if err != nil {
			return err
		}
		next, err := maint.NextDue(v, maintLogs, intervalKm)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "  overdue: %t (%s)\n", overdue, reason)
		fmt.Fprintf(w, "  next due: %.0f km\n", next)
	}
	return nil
}

func loadVehicles(path string) ([]parse.Vehicle, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, &inputError{err: err}
	}
	defer f.Close()
	return parse.ParseVehicles(f)
}

func loadFuelLogs(path string) ([]parse.FuelLog, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, &inputError{err: err}
	}
	defer f.Close()
	return parse.ParseFuelLogs(f)
}

func loadMaintLogs(path string) ([]parse.MaintLog, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, &inputError{err: err}
	}
	defer f.Close()
	return parse.ParseMaintLogs(f)
}
