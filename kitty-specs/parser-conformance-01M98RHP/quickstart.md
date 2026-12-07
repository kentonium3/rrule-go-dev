# Quickstart: verifying parser conformance

```go
_, err := rrule.StrToRRule("DTSTART:20270101T000000Z\nRRULE:FREQ=WEEKLY;BYMONTHDAY=5")
// err: BYMONTHDAY=5 cannot be used with FREQ=WEEKLY; choose another frequency,
//      or use BYDAY to pick weekdays (RFC 5545 section 3.3.10)
errors.Is(err, rrule.ErrNonConformingRule) // true

// Loading stored rules: fall back to lenient parsing and flag the rule for migration.
r, err := rrule.StrToRRule(stored)
if errors.Is(err, rrule.ErrNonConformingRule) {
	r, err = rrule.Parser{Lenient: true}.RRule(stored) // same result as v1.10.0
	needsMigration = err == nil // a lenient error means the text has another fault
}

// StrToROption under the default also rejects out-of-range values (BYMONTH=13) without the
// sentinel; such text could never build an RRule. To load every stored options text, fall back
// to Parser{Lenient: true}.ROption on any error.
```

Local checks: `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .`,
`go test -run=^$ -fuzz=FuzzParseConformance -fuzztime=60s`, and the golden comparison in
`docs/repro/09-parser-conformance/README.md`.
