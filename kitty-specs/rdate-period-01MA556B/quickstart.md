# Quickstart: RDATE values of type PERIOD

```go
set, err := rrule.Parser{}.RRuleSet(`DTSTART:20260101T090000Z
RRULE:FREQ=WEEKLY;COUNT=2
RDATE;VALUE=PERIOD:20260110T090000Z/PT1H`)
// err == nil (v1.13.0: "RDATE: unsupported VALUE=PERIOD")
set.All()
// [2026-01-01 09:00 UTC, 2026-01-08 09:00 UTC, 2026-01-10 09:00 UTC]
set.String()
// DTSTART:20260101T090000Z
// RRULE:FREQ=WEEKLY;COUNT=2
// RDATE;VALUE=PERIOD:20260110T090000Z/PT1H
```

## Verify

```sh
go test ./... && go test -race ./... && go vet ./... && gofmt -l .
go test -run=^$ -fuzz=FuzzIterate -fuzztime=60s            # charter RRULE-002
go test -run=^$ -fuzz=FuzzParsePeriod -fuzztime=60s
go test -run=^$ -fuzz=FuzzParseContentLines -fuzztime=60s
go run ./docs/repro/21-rdate-period/main.go          # fails on v1.13.0, passes after
# Comparator 12, established mode: v1.11.1 baseline plus overrides (cl-e2-rdate updated, R-8a)
go run ./docs/repro/12-calendar-text-interop/main.go -baseline-tree "$BASE_V1111" -work "$WORK"
# Comparator 12, strict mode: v1.13.0 baseline, matching adapters, listed differences only (R-8)
go run ./docs/repro/12-calendar-text-interop/main.go -strict -baseline-version v1.13.0 -baseline-tree "$BASE_V1130" -work "$WORK"
go test -run=^$ -bench='Parse|SetIterator|SetClone|ParseZonedDates' -count=10 -benchmem   # benchstat against v1.13.0
GOTOOLCHAIN=local ~/.local/share/mise/installs/go/1.16.15/bin/go test ./...
GOARCH=386 go test ./...
```
