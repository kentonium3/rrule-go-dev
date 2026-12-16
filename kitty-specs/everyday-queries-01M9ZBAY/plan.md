# Implementation Plan: Next N, count and membership

**Branch**: `kitty/mission-everyday-queries-01M9ZBAY` (lands in `feat/everyday-queries`) | **Date**: 2026-12-16 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/everyday-queries-01M9ZBAY/spec.md`; brief
`docs/issues/16-everyday-queries.md`.

## Summary

Three exported methods on each of `*RRule` and `*Set`, plus one exported sentinel error:
`AfterN` (next N after a time, #42), `Count` (occurrences of a finite schedule, #43, with
`ErrUnbounded` for a schedule that is not provably finite) and `Contains` (membership, #44). Each
is a thin wrapper over the type's existing `Iterator()` and a new private helper in `util.go`
beside `all`, `between`, `before` and `after`, which stay untouched. No shared iteration code
changes, so every existing method and output stays byte-identical to v1.12.2. The rest of the
mission is evidence: red/green tests, a differential of each method against its composition on
v1.12.2 code, and benchmarks.

Engineering alignment: the requirement set was confirmed by the rrule-library lead on 2026-12-16.
The exported surface below (names, signatures, doc comments, the unbounded-count answer) was
signed off by the lead on 2026-12-16 (C-002), after the post-plan review, with three changes now
applied: `AfterN`'s doc says "Times are compared at second precision, as After does."; its
initial capacity is capped at 64 with a test for a large n; `Count`'s doc says "iterate and count"
without naming M1's method. The lead also confirmed that the set methods inherit
`Set.Iterator`'s DATE EXDATE matching exactly, as `All` does.

## Technical Context

**Language/Version**: Go; `go.mod` says `go 1.16`. Checked with Go 1.16.15 and the machine's Go 1.27.
**Primary Dependencies**: standard library only (`time`, `errors`); no new dependency.
**Storage**: N/A
**Testing**: `go test` (new tests fail to compile, so are red, on v1.12.2 code; behavioural red
for the composition pitfalls is shown in the differential), `-race`, `go vet`, `gofmt -l .`;
`FuzzIterate` and `FuzzIterateZoned` 60 s each; golden comparator
`docs/repro/12-calendar-text-interop`; a new differential `docs/repro/16-everyday-queries`
against the published v1.12.2 module; benchmarks compared with benchstat.
**Target Platform**: any Go platform; measured on linux/amd64.
**Project Type**: single Go library.
**Performance Goals**: `AfterN` costs one walk (NFR-001); `Contains` within 1.1× of
`After(t, true)`; `Count` keeps no occurrences (NFR-002).
**Constraints**: additive only (C-001); exported surface signed off by the lead (C-002); Go 1.16.
**Scale/Scope**: about 60 lines of library code in `util.go`, `rrule.go` and `rruleset.go`;
tests, a repro program, benchmarks and docs.

## Charter Check

- RRULE-001 (compatibility; exported additions need justification and a minor release): seven
  exported identifiers are added, each justified in D-1 to D-4; v1.13.0 is the planned minor
  release. Nothing existing changes. PASS; the lead signed off the API on 2026-12-16.
- RRULE-002 (test-first, independent review): tests are written first and fail on v1.12.2 code;
  Codex reviews (C-004); the lead's same-model review is recorded as degraded. PASS.
- RRULE-003 / AGENTS.md hard rules 1-2: no public action; no private material in committed files.
  PASS.
- RRULE-004 (scope): #42, #43, #44 only; M1's context variants and M4's copy stay out; no
  refactor of code M1 edits; M3 and M4 merges are serialized by the lead. PASS.
- Guardrail 5: no mechanism for exotic cases. The 32-bit `int` overflow of `Count` past 2³¹
  occurrences is a stated known limit (R-5), not engineered around.

## Design

### D-1 Next N after a time: `AfterN` (FR-001, #42)

```go
// AfterN returns up to n occurrences after dt, in order, from one walk.
// The inc keyword defines what happens if dt is an occurrence: with inc == true it is the
// first one returned. Fewer than n are returned when the rule ends first, and none when
// n <= 0. Times are compared at second precision, as After does.
func (r *RRule) AfterN(dt time.Time, n int, inc bool) []time.Time

// AfterN returns up to n occurrences of the set after dt, as RRule.AfterN does.
func (set *Set) AfterN(dt time.Time, n int, inc bool) []time.Time
```

Both return `[]time.Time{}` for `n <= 0` **before constructing an iterator**: `Set.Iterator`
already pulls the rule's first occurrence when it is built, which for a sparse rule can be a long
scan. Otherwise they call a private `afterN(next Next, dt time.Time, n int, inc bool) []time.Time`
in `util.go`, which skips values that `after` would skip (the same test: `inc && !v.Before(dt) ||
!inc && v.After(dt)`), then appends that value and the following ones until it has n or the
iterator ends. It does not preallocate n (a caller may pass a very large n, such as
`math.MaxInt32`); its initial capacity is `min(n, 64)`, and a test checks a large n.

Justification: the name pairs with `After` and reads as "After, N times"; the parameter order
keeps `inc` last, as in `After` and `Between`. python-dateutil's `xafter(dt, count, inc)` is the
behavioural model. Alternatives: `NextN` (no link to `After`'s `inc`), an iterator-returning
`AfterIterator` (the existing `Iterator()` plus a skip already offers that, and it does not
answer "give me N").

### D-2 Count: `Count` and `ErrUnbounded` (FR-002, FR-003, FR-004, #43)

```go
// ErrUnbounded is returned by Count for a schedule with no COUNT or UNTIL, whose
// occurrences continue to the default horizon, about 290 years after DTSTART.
var ErrUnbounded = errors.New("schedule has no COUNT or UNTIL")

// Count returns the number of occurrences of the rule without keeping them. The rule must
// have COUNT or UNTIL; otherwise Count returns 0 and ErrUnbounded at once. Count walks
// every occurrence, so a rule such as FREQ=SECONDLY with a distant UNTIL takes as long as
// iterating it. To count under a deadline, iterate and count.
func (r *RRule) Count() (int, error)

// Count returns the number of occurrences of the set, as All returns them: RDATEs added,
// EXDATEs removed and each instant once (RFC 5545 section 3.8.5.3). A set whose RRULE has
// no COUNT or UNTIL returns 0 and ErrUnbounded at once; a set with no RRULE is finite.
// Like RRule.Count, it walks every occurrence.
func (set *Set) Count() (int, error)
```

Finite (provably) is decided from the state the iterator reads, not from the exported
`OrigOptions`, which a caller can assign without rebuilding the rule: a private method
`func (r *RRule) bounded() bool` returns `r.count > 0 || r.until != r.dtstart.Add(time.Duration(1<<63-1))`.
`buildRRule` sets `until` to exactly that default when no UNTIL is given; an explicit UNTIL is
truncated to whole seconds while the default keeps a 0.854775807 s fraction, so the two can never
be equal (research R-2). `buildRRule` clamps a negative COUNT to 0. A rule that can never occur
(`empty`, BYSECOND=60 only) follows the same test: with COUNT or UNTIL it counts 0; without,
`ErrUnbounded`. A set is finite when `set.rrule` is nil or its rule is bounded. Both `Count`
methods check this **before constructing an iterator**. Private helper
`countOccurrences(next Next) int` in `util.go`.

The doc comment says "iterate and count" without naming M1's `IteratorContext`: whichever of M1
and M3 merges second adds the name, so neither PR depends on the other (the lead, 2026-12-16).

Justification: a `(int, error)` result makes the unbounded case impossible to ignore silently,
and the sentinel lets callers branch with `errors.Is`. Alternatives: return -1 (easy to misuse as
a count); require a bound argument (pushes a horizon choice onto every caller, and the finite
case needs none); count to the default horizon (the slow walk #43 exists to avoid).

### D-3 Membership: `Contains` (FR-005, #44)

```go
// Contains reports whether dt is an occurrence of the rule. Instants are compared at
// second precision, in any location; a time with a sub-second part is never an occurrence.
// The walk stops at the first occurrence at or after dt.
func (r *RRule) Contains(dt time.Time) bool

// Contains reports whether dt is an occurrence of the set, as All returns them: an RRULE
// occurrence or an RDATE that no EXDATE removes. A DATE EXDATE removes an occurrence whose
// date, in the location it is given in, is that date.
func (set *Set) Contains(dt time.Time) bool
```

Private helper `isOccurrence(next Next, dt time.Time) bool` (`contains` is taken by an existing
`[]int` helper in `util.go`): walk until `!v.Before(dt)`, return
`v.Equal(dt)`; return false when the iterator ends. Unlike `After(t, true).Equal(t)` it never
confuses "none" with the zero time (spec FR-005).

Justification: the name matches Go's `strings.Contains` and `bytes.Contains` and python-dateutil's
`__contains__`. Alternatives: `IsOccurrence` (clear but unusual in Go), `Includes`. On `Set` the
doc comment states that membership means the recurrence set, not the RDATE list.

### D-4 Why each export is needed (AGENTS.md rule 3)

| Identifier | Need it serves | Why not existing API |
|------------|----------------|-----------------------|
| `RRule.AfterN`, `Set.AfterN` | agenda views (#42) | N `After` calls walk N times; a hand loop over `Iterator()` repeats the `inc` logic |
| `RRule.Count`, `Set.Count` | "k of n", series finished (#43) | `len(All())` keeps every occurrence and walks to the default horizon when unbounded |
| `ErrUnbounded` | branch on the unbounded case with `errors.Is` | an unexported error forces string matching |
| `RRule.Contains`, `Set.Contains` | validation, exception checks (#44) | `After(t, true).Equal(t)` is wrong for the zero time with nothing after it |

### D-5 No change to existing code paths (FR-006, C-001)

The new helpers are added below `after` in `util.go`; the methods are added after `After` in
`rrule.go` and `rruleset.go`. `rIterator`, `Set.Iterator`, `all`, `between`, `before` and
`after` are not edited. Comparator 12 and the existing tests prove the ratchet.

## Test and evidence plan

1. **Unit tests** (`rrule_query_test.go`), written first; they do not compile on v1.12.2 code
   (red) and pass after:
   - `AfterN`: inc true/false at an occurrence and between occurrences; n = 0, −1, 1, larger
     than the remaining; a COUNT rule ending early; a set with RDATE, EXDATE and a duplicate.
   - `AfterN` and `Count` refuse before iterating: `AfterN(t, 0, …)` and `Count()` on an
     unbounded set whose rule's first occurrence needs a long scan return within 50 ms.
     *Superseded 2026-12-16 in WP01 review: the limit is 2 s, and the rule is SECONDLY with
     BYSETPOS=2 (reviews/WP01.md).*
   - `Count` across construction paths and transitions, each checked against `len(All())` or
     `ErrUnbounded` through the public methods: `NewRRule` and parsed text (both modes); COUNT;
     UNTIL as UTC, floating and DATE; COUNT+UNTIL in both termination orders (lenient), with
     UNTIL decades away stopping at COUNT (a time limit, and `countOccurrences` on a counting
     `Next`); lenient COUNT=0 and negative COUNT (unbounded); `Until(t)` adding a bound and
     `Until(time.Time{})` removing it; `DTStart(…)` after `Until`; a direct assignment to
     `OrigOptions.Count` or `OrigOptions.Until` without rebuilding (no effect, as for
     iteration); an `empty` rule with and without a bound; a rule attached to a set and then
     changed through the same pointer; an empty set; an RDATE-only set; a set whose RDATE
     duplicates an occurrence.
   - `Contains`: an occurrence in DTSTART's location and in another location; one second off;
     sub-second; before DTSTART; after the last; the zero time on an empty set (false, where
     `After(t, true).Equal(t)` says true) and on a set holding the zero time as an RDATE (true);
     RDATE and EXDATE on the same instant (false); RRULE occurrence also an RDATE (true, counted
     once); DATE EXDATE on a civil date (false for each rule occurrence on it); the same instant
     as a rule occurrence on the EXDATE's date and as an RDATE written on the next date in UTC
     (true, as `All` yields it, counted once); a DST-gap occurrence at its shifted instant
     (true); both fold instants.
   - One walk: `afterN` and `isOccurrence` on a counting `Next` call it exactly as many times as
     the index of their last needed value plus one; each exported method builds one iterator
     (code review and the benchmark's allocs/op).
2. **Differential** (`docs/repro/16-everyday-queries`, `//go:build ignore`): a driver built
   against the published v1.12.2 module computes the compositions (successive iterator values
   from the first `After(t, inc)` value; `len(All())`; iterator membership), and a driver built
   against the candidate computes `AfterN`, `Count` and `Contains`; the runner compares them.
   Cases: rules and sets in America/New_York, America/Sao_Paulo, Pacific/Apia,
   Australia/Lord_Howe and UTC, with DST gaps and folds, EXDATE (DATE and DATE-TIME), RDATE,
   RDATE/EXDATE on one instant, RDATE duplicating a rule occurrence, an equal instant given as a
   rule occurrence and as an RDATE on another civil date with a DATE EXDATE on one of them, COUNT
   and UNTIL edges; query times at each occurrence, ±1 s, before DTSTART, after the end, and
   sub-second; n in {0, 1, 3, remaining, remaining+5}; both inc values. `Count`'s refusal is an
   options policy, tested as such: every schedule without COUNT or UNTIL must give
   `ErrUnbounded` whatever its baseline runtime (a sparse YEARLY rule or the `empty` rule ends
   quickly on v1.12.2 and is still refused); one dense rule shows the walk it avoids.
   Groups are method × form (`AfterN`, `Count`, `Contains` × rule, set) plus the zones. Positive
   controls, one mutant per method, each of which must make its own method's comparison fail in
   every one of its groups: `afterN` with `inc` inverted; `countOccurrences` adding one for a
   non-empty schedule; `isOccurrence` true for the next occurrence. A fourth mutant accepts an
   unbounded schedule and must fail the refusal check.
3. **Benchmarks** (`BenchmarkQueries`, `-count=10`, benchstat; schedules: a DAILY rule in
   America/New_York and a set with RDATEs and EXDATEs, t at the 500th occurrence):
   `AfterN(t, 50, false)` against a hand loop over `Iterator()` that skips to t and appends 50
   values to a slice of the same preallocation (the matched workload for the 1.2× bound) and
   against 50 chained `After` calls (the tenfold bound); `Contains(t)` against
   `After(t, true)`; `Count()` against a drain of `Iterator()` that discards values, at 100 and
   10,000 occurrences (allocs/op equal, NFR-002), and `len(All())` for contrast.
4. **Gates**: comparator 12; `go test`, `-race`, `vet`, `gofmt`; Go 1.16.15; fuzz 60 s each.
5. **Docs**: CHANGELOG Unreleased "Added". The `docs/features.json` rows describe released
   v1.12.2 and have no "unreleased" state, so they change at release time (R-6); the brief
   records the exact row edits.

## Project Structure

### Documentation (this mission)

```
kitty-specs/everyday-queries-01M9ZBAY/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/api.md
└── tasks.md            # /spec-kitty.tasks
```

### Source Code (repository root)

```
util.go                         # afterN, count, contains helpers
rrule.go                        # RRule.AfterN, Count, Contains; ErrUnbounded
rruleset.go                     # Set.AfterN, Count, Contains
rrule_query_test.go             # unit tests and benchmarks
docs/repro/16-everyday-queries/ # differential (runner, two drivers)
docs/issues/16-everyday-queries.md
# Superseded 2026-12-16 in implementation: the helpers are afterN, countOccurrences and
# isOccurrence (research R-1's rename), the benchmarks are in rrule_query_bench_test.go, and the
# drivers are driver/common.go with baseline.go or candidate.go (reviews/WP02.md).
CHANGELOG.md, docs/features.json, docs/features.md
```

**Structure Decision**: the single-package library layout already in use; no new package.

## Complexity Tracking

None. Seven exported identifiers, each justified in D-4.

## Implementation Concern Map

### IC-01 — Library methods and unit tests

`afterN`, `count`, `contains`; the six methods and `ErrUnbounded`; `rrule_query_test.go`
(red first). FR-001 to FR-006.

### IC-02 — Evidence and documentation

The differential with its positive control, the benchmarks, the gates, CHANGELOG and the
features rows. NFR-001 to NFR-003, C-006. Depends on IC-01's API.
