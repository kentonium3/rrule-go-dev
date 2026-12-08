# 10-crashes-and-races: golden comparison against v1.11.0

Public issues: [kentonium3/rrule-go#27](https://github.com/kentonium3/rrule-go/issues/27)
(a year-0 DTSTART panics or skips year 0) and
[kentonium3/rrule-go#28](https://github.com/kentonium3/rrule-go/issues/28)
(iteration mutates a shared rule or set).

`main.go` checks that the change alters only the year-0 rows it lists, compared with the
published v1.11.0, in both parsing modes: every other row of every corpus gives the same
`String()`, error, occurrences and exhaustion.

## Files

- `main.go`: the comparator (`//go:build ignore`). It reuses the 09 driver unchanged
  (`../09-parser-conformance/driver/`), built with `parse_default.go` and with
  `parse_lenient.go`. The driver runs each row in its own process and records a panic as the
  row's error, so v1.11.0's panicking rows are compared like any other.
- `corpus-year0.json`: year-0 rules for each frequency, BYDAY, a leap day, BYEASTER, a set
  whose RRULE and RDATE meet at 0001-01-01T00:00:00Z, the same with EXDATE, a dates-only set
  with two RDATEs at that instant, and controls that start in years 1, 4, 399, 400 and 2000.
- `overrides.json`: the rows expected to change. Each names its reason and the exact
  occurrences, written by hand from the same rule started in year 2000 (BYEASTER from the
  computus in `rrule_year0_test.go`).

## Rules

- A row not in `overrides.json` must be byte-identical to v1.11.0.
- A listed row must keep `String()` and `nonconforming`; its error may only disappear (where
  v1.11.0 panicked); its occurrences and exhaustion must equal the override; and it must
  differ from v1.11.0.
- Every override must be used in both modes.
- Sensitivity: seven doctored copies of the candidate output (an inherited row's occurrence,
  `String()` and error; the unlisted `y0-daily` row; a listed row's `String()`,
  `nonconforming` and occurrence) must each be detected.

## Run

From the candidate tree's root:

```bash
BASE=$(mktemp -d); WORK=$(mktemp -d)
SRC=$(GOWORK=off GOFLAGS=-mod=mod go mod download -json github.com/kentonium3/rrule-go@v1.11.0 \
  | sed -n 's/^[[:space:]]*"Dir": "\(.*\)",$/\1/p')
cp -R "$SRC/." "$BASE" && chmod -R u+w "$BASE"   # the module cache is read-only
go run ./docs/repro/10-crashes-and-races/main.go -baseline-tree "$BASE" -work "$WORK"
```

It prints one line per corpus and mode, then the sensitivity results, and ends with
`RESULT: PASS` or exits non-zero.
