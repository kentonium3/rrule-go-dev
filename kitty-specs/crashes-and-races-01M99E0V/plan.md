# Implementation Plan: Crashes and races: year-0 DTSTART panic and concurrent iteration

**Branch**: `kitty/mission-crashes-and-races-01M99E0V` → `fix/crashes-and-races` | **Date**: 2026-12-07 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/crashes-and-races-01M99E0V/spec.md`; brief `docs/issues/10-crashes-and-races.md`

## Summary

Two root-cause fixes in the iterator, for patch release v1.11.1. The plan uses no new mechanism and
changes no exported API.

- **Year 0 (#27).** The per-year tables are rebuilt only when the year differs from the last one
  built, and "last year built" starts at 0. So a year-0 start never builds them. The fix records
  explicitly whether the tables have been built. With that, MONTHLY and WEEKLY stop panicking, and
  YEARLY stops skipping year 0.
- **Races (#28).** `Set.Iterator` sorts copies of the RDATE and EXDATE lists, not the set's own
  slices. The RRule iterator stops writing the occurrence count into an unexported field that
  nothing reads, and the field is removed. Iterating then never writes to the rule or the set.

- **Zero instant (added 2026-12-07 by post-plan review 1).** Two iterator-local "no previous
  occurrence" checks used Go's zero time as a sentinel, which duplicates an occurrence at
  0001-01-01T00:00:00Z. They become explicit flags (R-8). Go's zero instant given as UNTIL or as a
  set's DTSTART stays a documented known limit (R-7).

Decisions, rationale and rejected alternatives are in [research.md](research.md) (R-1 to R-8). Review
dispositions are in [reviews/post-plan-review-1.md](reviews/post-plan-review-1.md).

## Technical Context

**Language/Version**: Go. The `go.mod` minimum stays `go 1.16`. Development uses Go 1.27, and the Go 1.16.15 toolchain runs the minimum-version check.
**Primary Dependencies**: standard library only; no new dependencies
**Storage**: N/A
**Testing**:
- `go test ./...`, `go test -race ./...`, `go vet ./...` and `gofmt -l .`.
- Table and concurrency tests, each shown red on v1.11.0 first.
- The year-0 reference comparison (R-2), and the existing fuzz targets extended to year-0 starts.
- A golden comparison against v1.11.0 that reuses the `docs/repro/09-parser-conformance/` driver (R-5).
- Interleaved iteration benchmarks.
**Target Platform**: library consumers on any Go-supported OS; CI runs Linux, macOS and Windows
**Project Type**: single Go library package (`github.com/kentonium3/rrule-go`)
**Performance Goals**: Set and RRule iteration benchmarks regress by at most 10% against v1.11.0 (NFR-002)
**Constraints**: C-001 to C-004 in the spec; RRULE-001 to RRULE-004 in the charter
**Scale/Scope**: `rrule.go` (year-table rebuild, iterator finish, the removed field) and `rruleset.go` (`Iterator`), plus tests, package documentation, the changelog and the golden harness

## Charter Check

- **RRULE-001 (compatibility and minimal fixes):**
  - RFC 5545 is normative, and Go's calendar decides year 0 (C-002) ✔.
  - No exported change ✔. The removed field is unexported, and no code reads it (R-3).
  - Behaviour changes only where input panics (year 0), where output is wrong (YEARLY skipping
    year 0), or where iteration mutated shared state (set order) ✔.
  - Everything else is byte-identical to v1.11.0 by golden comparison ✔.
  - No dependencies ✔. Go 1.16 ✔. Patch release v1.11.1 ✔.
- **RRULE-002 (test-first, independent review):**
  - Every new test is red on v1.11.0 first ✔.
  - The full gate set and the fuzz targets run ✔.
  - Implementer `claude-opus-5-5`; reviewer Codex `gpt-6.1-sol`, a different vendor ✔.
- **RRULE-003 (public workspace):** no private material; no public action without Kent's sign-off ✔.
- **RRULE-004 (scope):**
  - The scope is #27 and #28 ✔.
  - The golden comparison may differ only for year-0 starts and for set order after an iteration ✔.
  - Parse acceptance is unchanged, which the golden comparison's accept/reject outcomes prove ✔.

No violations, so Complexity Tracking is empty.

## Design

### D-1 Year-table rebuild (FR-001, FR-002)

The year-table record gains an unexported `built` flag. The year branch of the rebuild runs when the
tables are not yet built or the year has changed. The month branch already compares against a zero
month, which never matches a real month, so it needs no change (R-1). The fix is smaller than a
sentinel year, because years from `NewRRule` can be any `int` (R-1 lists the alternatives).

### D-1a Iterator-local "no previous occurrence" flags (FR-002; R-8, added by post-plan review 1)

`Set.Iterator`'s deduplication and `rIterator`'s order check (`iterator.last`) each gain a local
`haveLast` boolean in place of `IsZero()`. A test crosses year 0 into year 1 at the zero instant,
through the Set and the RRule paths, and is red on v1.11.0. `docs/limitations.md` records R-7.

### D-2 Set iteration works on copies (FR-004, FR-005)

`Set.Iterator` copies `rdate` and `exdate` into fresh slices and sorts the copies. The occurrences it
yields are unchanged, because the same values are sorted the same way. The getters, `Recurrence` and
`String()` then always see the caller's order. The copy costs one allocation per list per iteration
(R-4).

### D-3 RRule iteration does not write to the rule (FR-003)

`rIterator.finish` stops assigning `iterator.ii.rrule.len`, and the unexported `RRule.len` field is
deleted (R-3). R-6 records an audit of every other write reachable from `newIterator`. Its result:
no other write to the `RRule`, or to slices it shares, happens during iteration.

### D-4 Documentation (FR-006, FR-007)

- **Package docs** (`doc.go` or the package comment) gain a short "Concurrency" paragraph, mirrored
  in `docs/usage.md`.
  - Concurrent iteration (`Iterator`, `All`, `Between`, `Before`, `After`) of an `RRule` or `Set`
    that no goroutine modifies is safe.
  - Calling a setter (`DTStart`, `Until`, `RDate`, `ExDate`, `SetRDates`, `SetExDates`, `RRule`)
    while it is iterated needs the caller's own synchronisation.
- **`docs/limitations.md`** drops any entry the fixes make obsolete.
- **`CHANGELOG.md` Unreleased, under Fixed:** one entry for #27, naming the YEARLY change, and one
  for #28, naming the set-order change.

### Test plan (red first)

- **`rrule_year0_test.go`:**
  - The brief's four rows give exact expected dates (MONTHLY 0000-01-01/02-01/03-01; WEEKLY three
    consecutive Saturdays from 0000-01-01; YEARLY 0000, 0001, 0002; DAILY unchanged).
  - A reference comparison (R-2) over every FREQ crossed with representative BY parts, BYSETPOS
    and a numbered BYDAY. UTC only, with no BYEASTER, and any UNTIL translated too. Each rule runs
    from year 0 and from year 2000, over the first 64 occurrences or until it ends. The reference
    results, moved back 2000 years, must equal the year-0 results.
  - BYEASTER from year 0 is checked against hand-computed dates.
  - The year-9999 horizon gets its own tests.
  - Post-plan review 1, finding 3.
  - The same rows are built with `NewRRule` as well as parsed.
  - A run from year 0 into year 1 and beyond checks that the tables rebuild at each year change.
- **Fuzz:** `rrule_fuzz_test.go`'s iterator target also starts some cases in year 0, and the
  reference property from R-2 is added as a fuzz assertion. It runs for 60 seconds.
- **`rrule_concurrency_test.go`:**
  - One `RRule` and one `Set` (RRULE, out-of-order RDATEs, EXDATEs) are each iterated by eight
    goroutines through every iteration method.
  - The workers start together behind a barrier, against fresh unsorted dates.
  - Expected results come from a separately constructed fixture, never from the shared one (a
    preliminary call would sort the shared dates and hide the race).
  - The tests also cover a Set without an RRULE, a shared RRule iterated directly alongside the Set,
    and two Sets sharing one RRule.
  - Post-plan review 1, finding 5.
  - The suite runs under `-race` in CI. Red on v1.11.0 means the race detector fails it.
- **Set order:** `GetRDate`, `GetExDate`, `Recurrence` and `String()` are recorded as cloned snapshots
  (the getters return the backing slices, so a saved view would be sorted along with them) before and after
  `All()`, `Between()` and a partly consumed `Iterator()`, and must be equal. This is red on v1.11.0
  without the race detector.
- **Mutation-free:** an `RRule`'s exported state (`String()`, `OrigOptions`, `Options`) is the same
  before and after an iteration that reaches COUNT.

### Golden comparison (NFR-001)

`docs/repro/10-crashes-and-races/` reuses the 09 driver unchanged (R-5).

- **Builds:** the `pcdefault` and `pclenient` builds run against the v1.11.0 module source (the
  baseline) and against the candidate tree.
- **Corpora:** the four existing corpora, plus a new `corpus-year0.json`. It holds the year-0 rows,
  expected to differ and listed in `overrides.json` with the reason. It also holds near-year-0
  controls (years 1, 4 and 400, and a year-399 to year-400 crossing), expected identical.
- **Set order after iteration:** this cannot appear in the driver output, because the driver records
  `String()` before iterating. The set-order unit tests cover it instead. R-5 explains why the
  driver is not changed for it.
- **Pass rule:** every row is identical in both modes except the listed year-0 rows. For those,
  each field has its own expectation (post-plan review 1, finding 4):
  - parse success, `String()` and `Nonconforming` are unchanged;
  - `Error` may disappear only where v1.11.0 panicked or failed on that row;
  - the occurrences and `Exhausted` match the R-2 reference.
- **Sensitivity checks:** doctored outputs (a changed occurrence, a changed `String()`, a flipped
  accept/reject, an unlisted year-0 difference, and an overridden row with a changed `String()` or
  `Nonconforming`) must each be detected.

### Benchmarks (NFR-002)

The existing `BenchmarkIterator`, plus a new `BenchmarkSetIterator` (a set with 50 RDATEs, 10
EXDATEs and a daily RRULE). Both run interleaved against a v1.11.0 copy, as the parser-conformance
mission did, and the median of 10 runs is compared.

## Project Structure

### Documentation (this mission)

```
kitty-specs/crashes-and-races-01M99E0V/
├── spec.md
├── plan.md            # this file
├── research.md        # R-1 to R-6
├── data-model.md      # the state iteration may and may not touch
├── quickstart.md      # what callers can rely on
└── tasks.md           # /spec-kitty.tasks output
```

### Source Code (repository root)

```
rrule.go                      # D-1 year-table flag; D-3 finish() and the RRule.len removal
rruleset.go                   # D-2 Set.Iterator sorts copies
doc.go / package comment      # D-4 concurrency guarantee
rrule_year0_test.go           # new: year-0 tables and the reference comparison
rrule_concurrency_test.go     # new: race and set-order tests
rrule_fuzz_test.go            # year-0 starts and the reference property
rrule_test.go                 # BenchmarkSetIterator
docs/usage.md, docs/limitations.md, CHANGELOG.md
docs/repro/10-crashes-and-races/   # golden comparison: README, corpus-year0.json, overrides.json, main.go
```

**Structure Decision**: single Go package at the repository root, as in every earlier mission.

## Complexity Tracking

None.

## Implementation Concern Map

### IC-01 — Year-0 iteration (#27)

D-1 and D-1a, the R-7 limitation entry, the year-0 tests and fuzzing, the golden year-0 corpus and its overrides, and the #27 changelog
entry. It touches the year-table rebuild and the `iterator.last` check in `rrule.go`, and the
deduplication check in `Set.Iterator`.

### IC-02 — Iteration does not mutate (#28)

D-2, D-3, the concurrency and set-order tests, `BenchmarkSetIterator`, the concurrency
documentation and the #28 changelog entry. It touches `rruleset.go` and the iterator's `finish` in
`rrule.go`.

The two concerns edit different lines of `rrule.go` and of `Set.Iterator`, so they can proceed in
parallel. The second to land merges the first. The
golden comparison runs on the combined result in whichever work package lands last.
