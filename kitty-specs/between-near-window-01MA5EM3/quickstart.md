# Quickstart: Start queries near their window

```go
r, _ := rrule.NewRRule(rrule.ROption{Freq: rrule.HOURLY,
	Dtstart: time.Date(2006, 1, 1, 9, 0, 0, 0, time.UTC)})
from := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
r.Between(from, from.AddDate(0, 1, 0), true)
// Same 720 occurrences as v1.13.0. About 20 ms before, about 0.1 ms after.
```

## Verify

```sh
go test ./... && go test -race ./... && go vet ./... && gofmt -l .
go test -run=^$ -fuzz=FuzzIterate -fuzztime=60s             # charter RRULE-002
go test -run=^$ -fuzz=FuzzNearQueries -fuzztime=60s          # WP02 fuzz target
go test -run=^$ -bench=Near -count=6 -benchmem               # NFR-001, benchstat against v1.13.0
go test -run=^$ -bench=. -count=10 -benchmem                 # NFR-002, stable toolchain (research R-5)
# Comparator 12 against v1.13.0, strict mode: only the 7 listed v1.14.0 differences
go run ./docs/repro/12-calendar-text-interop/main.go -strict -baseline-version v1.13.0 -baseline-tree "$BASE_V1130" -work "$WORK"
go run ./docs/repro/12-calendar-text-interop/main.go -baseline-tree "$BASE_V1111" -work "$WORK"
go1.16.15 test ./...                                          # legacy offsetFloor path
GOARCH=386 go test ./...
```
