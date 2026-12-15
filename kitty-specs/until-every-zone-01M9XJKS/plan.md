# Implementation Plan: UNTIL early stop in every time zone

**Branch**: `kitty/mission-until-every-zone-01M9XJKS` (lands in `fix/until-every-zone`) | **Date**: 2026-12-15 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/until-every-zone-01M9XJKS/spec.md`; brief
`docs/issues/15-until-every-zone.md`.

## Summary

`prepare()` in `rrule.go` ends iteration once a period's earliest UTC civil date is after UNTIL,
but only when DTSTART's location is the `time.UTC` pointer. The fix makes that check use
`frontier()`, the lower bound the iterator already uses to release shifted gap instants, for every
location. A cheap prefilter keeps iteration before UNTIL at its present cost. One private helper
changes. The rest of the mission is evidence that nothing a caller sees changes.

Engineering alignment: the design, the prefilter, its two-day margin and the request for a code
comment on the IANA offset span were confirmed by the rrule-library lead on 2026-12-15.

## Technical Context

**Language/Version**: Go; `go.mod` says `go 1.16`. Checked with Go 1.16.15 and the machine's Go 1.27.
**Primary Dependencies**: standard library only (`time`, `sort`); no new dependency.
**Storage**: N/A
**Testing**: `go test` (red first on unfixed code), `-race`, `go vet`, `gofmt -l .`; `FuzzIterate` and
`FuzzIterateZoned` 60 s each; golden comparator `docs/repro/12-calendar-text-interop`; a new
differential `docs/repro/15-until-every-zone` against the published v1.12.2 module; benchmarks
compared with benchstat.
**Target Platform**: any Go platform; measured on linux/amd64.
**Project Type**: single Go library.
**Performance Goals**: the #46 rule and the named-zone issue-03 rules finish in under 100 ms
(NFR-001); iteration before UNTIL within 5% of v1.12.2 (NFR-002).
**Constraints**: byte-identical occurrences and `String()` output (C-002); no exported change
(C-001).
**Scale/Scope**: one private function in `rrule.go`, about 20 lines; tests, a repro program,
benchmarks and docs.

## Charter Check

- RRULE-001 (compatibility, minimal fix): no exported identifier changes; the fix is the smallest one
  at the root cause, reusing `frontier()`. The golden baseline is v1.12.2 per AGENTS.md (the bus
  directive's v1.8.3 baseline is stale; the lead confirmed AGENTS.md wins). PASS.
- RRULE-002 (test-first, independent review): the new tests run red on unfixed code first; Codex
  reviews (C-003), and the lead's same-model review is recorded as degraded. PASS.
- RRULE-003 / AGENTS.md hard rules 1-2: no public action; the repository is public, so no private
  material goes into committed files. PASS.
- RRULE-004 (scope): #46 only; #38 and #41 stay out. PASS.
- Guardrail 5: the known limit (caller-built locations outside the profile's assumption) is stated,
  not engineered around.

## Design

### D-1 The stop (FR-001, FR-002, FR-006)

`prepare()` replaces its `time.UTC` block with:

```go
if iterator.pastUntil() {
	iterator.exhaust()
	return true
}
```

`pastUntil` reads the cursor period's civil start (the same start `frontier()` uses: January 1 for
YEARLY, day 1 for MONTHLY, the cursor's day otherwise, plus the truncated clock for HOURLY,
MINUTELY and SECONDLY), as Unix seconds read as UTC. If that start is not later than
`until − untilMargin` (two days), it returns false without building a day profile. Otherwise it
returns `frontier().After(r.until)`.

The civil start computation moves out of `frontier()` into a helper both use, so the two cannot
drift.

**Why the bound holds (research R-1).** Every candidate of this or a later period is at or after
T*, the earliest instant whose wall clock reaches S. A valid clock resolves to an instant showing
that wall. A gap clock resolves after the transition, whose wall is already past S. `frontier()`
is at most T* whenever the location's offsets stay within ±24 hours and change at most once in
72 hours, so that the day profile's two end offsets are the only ones near S. Measured on tzdata
2026f: offsets from −15:56:08 to +15:13:42, and offset changes at least 3.99 days apart (6.96 before the WP01-review correction of 2026-12-15; see research.md). The proof
does not depend on civil distance, so it holds for sub-daily periods. The comparison is strict
(`After`), so equality stops nothing. This is the condition `newCivilDay` already relies on for
resolving candidates and releasing gap instants.

**The margin.** Two days exceeds every tzdata offset (under 16 hours from UTC, and a 26-hour span
for modern offsets, −12:00 to +14:00). The prefilter only decides when to look. Skipping the exact
check can only delay the stop, so it cannot change output for any location, including exotic
ones. The code comment says so (the lead's request).

**Profile reuse (Codex post-plan finding 5).** Inside the margin, a sub-daily rule calls `pastUntil`
on every period, and `frontier()` would build a fresh day profile each time (a binary search near a
transition). `frontier()` therefore keeps its last profile in a private `rIterator` field, keyed by
date like `civilDay()`'s cache but separate from it, so the expansion's cache is never evicted. The
release path in `advance` gets the same saving. The benchmarks measure dense sub-daily iteration
both inside and outside the margin, including across a DST transition.

**Locations (FR-006, research R-2).** The iterator reads DTSTART's location, its instant, its
nominal anchor and the UNTIL instant. Floating and DATE DTSTART are evaluated in the parser's
default location. A skipped-day DTSTART (anchor on Apia's missing date) is a gap clock under R-1.
`time.UTC` takes `newCivilDay`'s short path. `time.LoadLocation("UTC")` returns `time.UTC` itself,
so it is a control. `time.FixedZone` (including `FixedZone("UTC", 0)`) has one offset, so the bound
is exact for any offset. No location needs the old path. The tests and the differential check every
form.

**Why output is unchanged.** As the brief says: when `pastUntil` is true, every remaining candidate
is after UNTIL. `emit` would have called `finish()` at the first one. Pending gap instants below
`frontier()` were already released by `advance`, and those at or above it are after UNTIL, so
`exhaust()` emits none of them and finishes. `last`, `count` and `total` end in the same state.
For UTC the stop can now come slightly earlier within a sub-daily day (the clock is added), with
the same output. `TestUntilEmptyStopsAtHorizon` pins the DAILY cursor and stays unchanged.

### D-2 Unchanged by design

- Rules without UNTIL use the default UNTIL (DTSTART + about 292 years). A zoned never-matching rule
  now stops there, as UTC rules already did, instead of at MAXYEAR. The output is the same, and a
  test pins where it stops (Codex finding 9; the spec and brief now say the same).
- `Set` iteration: each RRULE has its own iterator. Ending one does not end the set, whose RDATEs
  continue (FR-005).
- `String()`, parsing, BYSETPOS ranking and gap handling are untouched.

### Test plan (red first)

New file `rrule_until_zone_test.go`:

1. `TestUntilZoneScan` (FR-001, FR-002, NFR-001): the #46 rule in default and lenient parsing, and
   the issue-03 rules (DAILY with BYHOUR and BYSETPOS=2, and with BYSETPOS=2..366) with DTSTART in
   America/New_York, America/Sao_Paulo, Pacific/Apia and Australia/Lord_Howe, through `Iterator`,
   `All`, `Between`, `Before` and `After`, plus a `Set` holding the rule. Each runs in a child process
   with a 3 s watchdog, like `TestUntilScan`, and must finish in under 100 ms with the expected count.
   It is red on unfixed code (the watchdog kills the child).
2. `TestUntilZoneStopsAtBound` (FR-001, FR-006): drives an iterator over an empty rule in each
   location form (named zones, `FixedZone` +14:00, −12:00, +05:45 and `FixedZone("UTC", 0)`, with
   `time.UTC` and `LoadLocation("UTC")` as controls, and a floating and a DATE DTSTART parsed with
   Pacific/Apia as the default location around 2011-12-30) and asserts that it finished at the first
   period whose `frontier()` is after UNTIL. It also checks a named-zone rule without UNTIL, which
   stops at the default horizon (Codex finding 9). Red on unfixed code for the zoned and fixed-offset
   forms. The UTC controls pass on both, as intended (finding 6).
3. `TestUntilZoneSet` (FR-005): an RRULE stopping at UNTIL, an RDATE after UNTIL, and EXDATEs on both
   sides. The RDATE is returned, and the full list equals hand-written instants. Regression guard.
4. `TestUntilZoneBoundaries` (FR-003, FR-004): for YEARLY, MONTHLY, WEEKLY across a year end, DAILY,
   HOURLY, MINUTELY and SECONDLY (with BYMINUTE or BYSECOND expanding below the cursor's clock, and
   filtered INTERVAL jumps), in the four zones and at Apia's 2011-12-29 and 2011-12-31. UNTIL is at
   each period's `frontier()` instant, one second either side, and on the last occurrence (inclusive).
   Further cases: a later-fold explicit DTSTART, pending gap instants on both sides of UNTIL, and
   years 0 and 9999. Expected instants are hand-written, or come from the oracle (`dstAgree`) where
   the rule is in its subset. The oracle does not support BYWEEKNO, BYYEARDAY, BYEASTER or an
   explicit later-fold DTSTART, and its 15-hour termination margin is too short for zones beyond
   ±15 h (Codex finding 4). It is a regression guard; the differential gives the direct v1.12.2
   comparison.

The existing `rrule_until_test.go` goldens stay unchanged (FR-004).

### Differential (FR-003, SC-002)

`docs/repro/15-until-every-zone/` (`//go:build ignore`) holds a driver that prints, for a generated
case list, each rule's and set's `String()` and occurrences (with a cap and a per-case timeout). A
runner builds it against the published v1.12.2 module and against the candidate tree, and compares
them byte for byte. Cases:

- zones America/Sao_Paulo (including pre-2019 midnight transitions), Pacific/Apia (2011-12-29 to
  2011-12-31), Australia/Lord_Howe (30-minute shifts), America/New_York;
- `FixedZone` +14:00, −12:00, +05:45 and `FixedZone("UTC", 0)`; `time.UTC` and `LoadLocation("UTC")`
  as controls; floating and DATE DTSTART in a named default location; floating and DATE UNTIL;
- YEARLY, MONTHLY, WEEKLY (WKST and year-end crossing), DAILY, HOURLY, MINUTELY and SECONDLY, with
  UNTIL at each period's computed lower bound and ±1 s, on the last occurrence, and inside periods;
  a later-fold DTSTART; gap instants pending across UNTIL; years 0 and 9999;
- sets with an RDATE after UNTIL and EXDATEs on both sides;
- seeded random rules (BY parts, INTERVAL, COUNT with UNTIL in lenient mode).

Two tiers of cases (Codex finding 2):

- **Mandatory deterministic fixtures**: every case listed above, each drained completely (no cap,
  no COUNT unless the case is about COUNT), with its last occurrence and termination printed. Zero
  exclusions are allowed. Each fixture keeps matching after UNTIL, so v1.12.2 terminates.
- **Random rules** (seeded): compared on full drains where v1.12.2 terminates within the per-case
  timeout. A case that times out on v1.12.2 is exactly the class this mission changes, so it is not
  just counted (the lead's note). Where the rule is in the oracle's subset, the candidate is checked
  against `dstOracle` with the same UNTIL; the rest are rerun on v1.12.2 in the background with a
  timeout of minutes, and whatever finishes is compared. The report gives the number of cases each
  method covered and the number checked by neither.

Capped comparisons, if any, are reported separately and do not count as evidence for the stop.
Positive control: the runner builds a mutant candidate that stops one day early
(`frontier().Add(24*time.Hour).After(r.until)`) and requires differences **in each group**
(each frequency, each zone, fixed offsets, sets), not only somewhere.

### Golden comparison (NFR / O5)

`docs/repro/12-calendar-text-interop` with baseline v1.11.1 and its existing overrides, as v1.12.2
ran it (brief 14). Its overrides record the deliberate changes up to v1.12.1, so its baseline
cannot be v1.12.2 directly. The v1.12.2 byte-identity is shown by the differential above.

### Benchmarks (NFR-002)

`BenchmarkUntilZoned` in `rrule_until_zone_test.go`: DAILY, HOURLY, MINUTELY, SECONDLY and MONTHLY
rules in America/New_York, each drained over a fixed span (a) far before UNTIL, outside the margin,
(b) inside the two-day margin, and (c) across a DST transition inside the margin. The same file runs
on a worktree of `main` (v1.12.2 code) and on the candidate, `-count=10`, compared with benchstat
and pinned to one CPU. M1 can reuse it.

## Project Structure

### Documentation (this mission)

```
kitty-specs/until-every-zone-01M9XJKS/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── checklists/requirements.md
└── tasks/ (from /spec-kitty.tasks)
```

### Source Code (repository root)

```
rrule.go                          # prepare(), pastUntil(), frontier() and their shared start helper
rrule_until_zone_test.go          # new tests and benchmarks
docs/repro/15-until-every-zone/   # differential driver, runner, README
docs/issues/15-until-every-zone.md
CHANGELOG.md                      # Unreleased / Fixed
```

**Structure Decision**: the existing single-package layout; no new packages.

## Complexity Tracking

None.

## Implementation Concern Map

### IC-01 — Zone-independent stop

- **Purpose**: D-1: `pastUntil` in `prepare()` with the shared civil-start helper, the margin comment
  and the cached frontier profile.
- **Relevant requirements**: FR-001, FR-002, FR-006, NFR-001.
- **Affected surfaces**: `rrule.go`.
- **Sequencing/depends-on**: the red tests of IC-02 first.
- **Risks**: an off-by-one between the period start and frontier would drop occurrences; IC-02's
  boundary tests and IC-03's differential target exactly this.

### IC-02 — Tests and benchmarks

- **Purpose**: the test plan and benchmarks above.
- **Relevant requirements**: FR-001 to FR-006, NFR-001, NFR-002.
- **Affected surfaces**: `rrule_until_zone_test.go`.
- **Sequencing/depends-on**: none (written first, red).
- **Risks**: timing assertions on a loaded machine; the child-process watchdog pattern isolates them.

### IC-03 — Differential, comparator, changelog and brief

- **Purpose**: evidence for O5, and the user-facing record.
- **Relevant requirements**: FR-003, NFR-003, C-005.
- **Affected surfaces**: `docs/repro/15-until-every-zone/`, `CHANGELOG.md`, `docs/issues/15-until-every-zone.md`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: the baseline's slow scans need the per-case timeout and cap so the run ends.
