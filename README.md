# fleet-mpg

Fleet fuel-efficiency and maintenance due-status analyzer. Reads three CSV files
and prints fleet-wide consumption plus a per-vehicle report. Standard library
only, no external dependencies.

## Usage

```
go run . -vehicles example/vehicles.csv -fuel example/fuel.csv -maint example/maint.csv
```

Flags:

| Flag | Meaning |
| --- | --- |
| `-vehicles` | CSV of `vehicle_id,make,model,odo_mileage` |
| `-fuel` | CSV of `vehicle_id,date,liters,cost,kilometers` |
| `-maint` | CSV of `vehicle_id,date,type,mileage` |
| `-interval` | service interval in km (default `10000`) |

A header row is optional in every input file.

## Input format

`fuel.csv` holds one row per fill-up; `kilometers` is the distance driven since
the previous fill-up. `maint.csv` holds one row per maintenance event, recorded
at the odometer reading of that event.

## Output

```
vehicles: 3
fuel logs: 7
maintenance logs: 3
fleet consumption: 11.19 L/100km
fuel cost: 462.20
service interval: 10000 km

V001 Toyota Hiace
  odometer: 182500 km
  consumption: 11.99 L/100km
  overdue: false (ok: last service at 176400 km, next due at 186400 km, now 182500 km)
  next due: 186400 km
```

## Metrics

- Consumption is liters per 100 km: `totalLiters / totalKm * 100`.
- A vehicle is overdue when `lastServiceMileage + interval < currentOdometer`.
- With no maintenance history a vehicle is not overdue and the next service is
  due `interval` km after its current odometer reading.

## Exit codes

| Code | Condition |
| --- | --- |
| `0` | report printed |
| `1` | bad data (invalid numbers, unknown vehicle, no distance) |
| `2` | bad usage or unreadable input file |

## Development

```
go vet ./...
go build ./...
go test ./...
```

## Layout

```
main.go                     CLI wiring
internal/parse              CSV decoding into Vehicle / FuelLog / MaintLog
internal/metrics            consumption metrics
internal/maint              maintenance due-status
example/                    sample CSV inputs
```

## License

MIT, see [LICENSE](LICENSE).
