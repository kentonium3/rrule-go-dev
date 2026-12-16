# Quickstart: Next N, count and membership

```go
r, _ := rrule.StrToRRule("DTSTART:20270104T090000Z\nRRULE:FREQ=WEEKLY;COUNT=10")

next := r.AfterN(time.Now(), 5, false) // up to 5 meetings after now

n, err := r.Count() // 10, nil
if errors.Is(err, rrule.ErrUnbounded) {
	// no COUNT or UNTIL: show "ongoing" instead of a total
}

ok := r.Contains(time.Date(2027, 1, 11, 9, 0, 0, 0, time.UTC)) // true
```

Verify: `go test -run 'Query' ./...`; the differential:
`go run ./docs/repro/16-everyday-queries/main.go -baseline-tree <v1.12.2 copy> -work <dir>`.
