# Quickstart: what callers can rely on after v1.11.1

```go
// Parse once, evaluate from many goroutines: safe as long as nothing modifies the set.
set, _ := rrule.StrToRRuleSet(stored)
go func() { _ = set.Between(from, to, true) }()
go func() { _ = set.After(now, false) }()

// Iteration no longer reorders the set: the getters return what you added, in your order.
// GetRDate returns the set's own slice, so clone it to keep a snapshot.
before := append([]time.Time(nil), set.GetRDate()...)
_ = set.All()
// reflect.DeepEqual(before, set.GetRDate()) == true

// If anything modifies the set, every reader and writer must share one lock:
var mu sync.RWMutex
go func() { mu.RLock(); defer mu.RUnlock(); _ = set.Between(from, to, true) }() // hold RLock while consuming
go func() { mu.Lock(); defer mu.Unlock(); set.RDate(t) }()

// Year 0 works for every frequency.
r, _ := rrule.StrToRRule("DTSTART:00000101T000000Z\nRRULE:FREQ=MONTHLY;COUNT=3")
r.All() // 0000-01-01, 0000-02-01, 0000-03-01 (v1.11.0 panicked)
```

Local checks: `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .`, the fuzz targets,
and the golden comparison in `docs/repro/10-crashes-and-races/README.md`.
