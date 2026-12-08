# WP01 evidence: year-0 iteration (public kentonium3/rrule-go#27)

Implemented by claude-opus-5-5 (implementer-ivan), 2026-12-07.

- `red-v1110.txt`: the new tests run against the published v1.11.0 module source, with
  `rrule_year0_test.go` and `rrule_fuzz_test.go` copied in. Each is red, except:
  - `TestYear0Frequencies/*/DAILY`: DAILY was already correct on v1.11.0 (the brief's
    measured behaviour); it is a control.
  - `TestZeroInstantOccurrence/set exdate` and `/rrule hourly`: regression guards. Public UTC
    iteration never offers `rIterator.emit` the same instant twice (on v1.11.0 that happens only
    through a DST-gap shift), so these pass on v1.11.0.
  - The `rIterator.emit` sentinel (R-8) is shown red by `TestEmitZeroInstantOnce` (added after
    review 1), which calls `emit` directly with the zero instant twice: v1.11.0 counts it twice.
- `gates.txt`: `go test`, `go test -race`, `go vet`, `gofmt -l`, the changelog check, and Go
  1.16.15 test and vet. All exit 0.
- `golden.txt`: `docs/repro/10-crashes-and-races/main.go` against v1.11.0 (rerun after review 1). Only the seven listed
  year-0 rows change; all seven sensitivity doctorings are detected.
- `fuzz.txt`: `FuzzIterateYear0` for 60 s, PASS (run before review 1; the fixes after it touch
  no library code and no fuzz code).

Out-of-map edit: `rruleset.go`, the R-8 deduplication sentinel (plan D-1a), as recorded in the
WP prompt.
