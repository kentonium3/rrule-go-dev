# Implementation Plan: Stop an evaluation in progress

**Branch**: `kitty/mission-stop-evaluation-01M9ZB9X` (lands in `feat/cancellation`) | **Date**: 2026-12-16 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/stop-evaluation-01M9ZB9X/spec.md`; brief
`docs/issues/17-cancellation.md`.

## Summary

Add `IteratorContext` and `BetweenContext` to `*RRule` and `*Set`. The rule iterator gains one pointer to
an optional cancellation state, so its allocation size class is unchanged. Generation charges
weighted work units and polls `ctx.Done()` once a unit budget is spent. Each `Next` follows one
linearization rule: known exhaustion wins, then a check on entry, then one before delivering a value.
A stop latches, discards every buffered instant and returns false for good. Natural exhaustion
latches with a nil error. Duplicate BY values are deduplicated privately, so no single step is
unbounded. The existing methods pass a nil state and take one nil check per charge, and their output
is unchanged.

Engineering alignment: the rrule-library lead made the design decisions below on 2026-12-16, with
Kent's delegation of requirement and design confirmation to the lead and the independent review
protocol. The post-plan Codex review is the independent check.

## Technical Context

**Language/Version**: Go; `go.mod` says `go 1.16`. Checked with Go 1.16.15 and the machine's Go 1.27.
**Primary Dependencies**: standard library only (`context`, `time`, `sort`); no new dependency.
**Storage**: N/A
**Testing**: `go test` (red first: the tests reference the new methods, so they fail to build on the
unfixed code; behavioural red uses a stub that ignores the context), `-race` with concurrent callers,
`go vet`, `gofmt -l .`; `FuzzIterate` and `FuzzIterateZoned` 60 s each; golden comparator
`docs/repro/12-calendar-text-interop`; a differential of the context calls against `Iterator` and
`Between` over random rules and sets; benchmarks compared with benchstat (`-count=10`).
**Target Platform**: any Go platform; measured on linux/amd64.
**Project Type**: single Go library.
**Performance Goals**: stop latency within 10 ms (NFR-001); existing calls within 2% of v1.12.2
(NFR-002); an uncancelled `IteratorContext` within 5% of `Iterator()` (NFR-003).
**Constraints**: additive API (C-001); golden comparator against v1.12.2 with no listed differences
(C-002).
**Scale/Scope**: `rrule.go` and `rruleset.go`, about 120 lines of library code; tests, a differential
program and benchmarks.

## Charter Check

- RRULE-001 (compatibility, minimal change): four exported methods, justified in
  `contracts/api.md`; no existing signature changes; golden baseline v1.12.2. PASS.
- RRULE-002 (test-first, independent review): tests fail first; Codex reviews (C-004). The
  implementer is the lead, so no same-model review counts as independent. PASS.
- RRULE-003 / AGENTS.md rules 1-2: no public action; no private material in committed files. PASS.
- RRULE-004 (scope): M1, #38 only. Additions are exported and justified; M3 and M4 are separate. PASS.
- Guardrail 5: the poll is the smallest mechanism that meets the need. No budget API, and no
  context variants nobody uses.

## Design

Revised 2026-12-16 after the post-plan Codex review (reviews/post-plan.md). The first design polled
by step count, kept stop state on `rIterator`, and left Set construction, pending drains and the
exhaustion boundary unspecified.

### D-1 Stop state, outcome and linearization (FR-001, FR-002, FR-003, FR-006)

`rIterator` gains a pointer `sig *stopSignal`, nil for `Iterator()`, and a `bool` `ended`. Today the
struct is 688 bytes on linux/amd64, in the 704-byte allocation class. The two fields keep it within
704 bytes, in the same class, so legacy iterators allocate exactly as before. The benchmarks check `B/op`.

```go
// stopSignal is shared by a Set and its rule's iterator: detection and the stopped outcome only.
type stopSignal struct {
	ctx     context.Context
	done    <-chan struct{} // ctx.Done(); never nil here (Background goes through a no-signal path)
	units   int             // weighted work since the last budget poll
	stopped bool
	err     error
	hook    func(site string, forced bool) // tests only: called at each real poll
}
```

Natural exhaustion is **local** to each iterator: `ended` on the rule iterator, and `ended` in the
Set's closure. A rule that runs out never marks the Set as ended. (Round 2, finding 1: sharing one
terminal state let a COUNT=1 rule's end suppress a later RDATE.) The pointer field on `rIterator` is
`sig *stopSignal`, plus a `bool` for `ended` that fits existing padding. WP01 asserts the size
class.

`IteratorContext(ctx)`:
- A nil `ctx` panics.
- If `ctx.Done()` is nil (`Background`, `TODO`), it returns the plain iterator with an error
  function that always returns nil. This is the no-signal path.
- Otherwise it builds the iterator with a `stopSignal`. Its `next` is `nextContext`.

**Precedence at construction (round 2, finding 6):** if `ctx` is already done when
`IteratorContext` or `BetweenContext` is called, the result is the context's error, even for an
empty schedule (FR-006). After construction, D-1's rule applies.

`nextContext` applies one linearization rule, which the contract states:
1. If `sig.stopped` or the local `ended` is set, return false.
2. **Known exhaustion wins.** If the generator has finished and `remain` is empty, set the local
   `ended` and return false with a nil error, whatever `ctx` says. This covers COUNT=1 after its
   occurrence.
3. Run `generate`. Weighted budget polls inside it may set `sig.stopped`. Return false if one did.
4. Pop. If nothing was popped, the generator has finished, so set `ended` and return false (nil).
5. **Delivery check** (a forced poll). If `done` is closed, `stop()` discards the value and returns
   false.

There is no separate entry poll. The delivery check alone provides the linearization: a call returns
a value only if its last check found `ctx` not done, and the budget polls bound the time before
that check. This leaves one non-blocking receive per delivered occurrence, the minimum the rule
allows (round 2, finding 8). A rule iterator nested in a Set skips its own delivery check; the Set
does it once per value it returns. `stop()` sets `sig.stopped`,
`sig.err = ctx.Err()` and `finished`, and clears `pending`, `remain.storage` and `remain.backup`.
`errFn` returns `sig.err`. It is read from the iterating goroutine after `Next` returns false,
so it needs no synchronization. The doc comment says so.

### D-2 Weighted work accounting (FR-005, NFR-001)

`charge(n int) bool` adds `n` units. When the total passes `pollUnits` (initially 4,096), it resets
and polls `done`. It returns true when stopped. It is a no-op returning false when `sig` is nil,
which is one nil check per call on the legacy path. A unit is roughly one candidate time built, one
day tested, or one value emitted:

| Site | Charge |
| --- | --- |
| `prepare`: day-set filter | `len(dayset)` |
| `prepare`: BYSETPOS ranking | the segments and gap-window entries built |
| `fillTimeSet` call sites (sub-daily `advance`, `newIterator`) | `len(timeset)` |
| `expand`: each candidate offered | 1 |
| `advance`: each sub-daily attempt | 1 |
| `iterInfo.rebuild` (year or month masks) | `yearlen` |
| `release` and `exhaust`: each pending instant emitted | 1 |

A charge that reports a stop returns through the existing "ended" path. For `release` and `exhaust`,
a stop leaves the remaining pending instants unemitted; `stop()` clears them.

(Update 2026-12-16, tasks: data-model.md and this section now use `stopSignal` and `sig`
throughout; the earlier `cancelState` name is retired.)

Two remaining finite steps are measured rather than charged, and recorded in research R-2 and R-8:
- BYSETPOS selection: up to 732 distinct positions after dedupe, with `appendSelected`'s linear
  search and the segment walk. WP01 measures the worst aggregate: every signed position, a dense
  YEARLY timeset, and a zone with gaps. If it exceeds 1 ms, a charge per position is added
  (round 2, finding 5).
- Cursor normalization for huge intervals: the `daysIn` loop, bounded by the calendar horizon at
  about 96,000 months. WP01 measures it with DAILY INTERVAL=2900000 and records it. If it exceeds
  1 ms, the loop charges per month (round 2, finding 4).

The bound between polls is then `pollUnits` units, plus at most one unit's largest single step.
Research R-3 measures the cost of a unit on the slowest forms and sets `pollUnits` so that this stays
under 1 ms, leaving the rest of the 10 ms budget for scheduling.

### D-3 Bounded steps: duplicate BY values (FR-009)

Validation bounds each BY value but not the list length. Only BYHOUR, BYMINUTE and BYSECOND are
deduplicated today. `buildRRule` will deduplicate the private evaluation lists too, keeping
first-seen order: `bymonth`, `byyearday`, `byweekno`, `byeaster`, `bysetpos`, `bymonthday`,
`bynmonthday`, `byweekday` and `bynweekday`. It uses the existing `uniqueInts`, plus an equivalent
for `Weekday` values. Every use of these lists is a membership test, a mask fill, or a BYSETPOS
selection that already merges equal instants (`appendSelected`). Codex round 2 checked every use
site and found the transformation sound.

BYEASTER is the one unvalidated list, so distinct offsets are unbounded: a million offsets
`1000000,1000001,…` is accepted (round 2, finding 2). An offset applies in some year only if
`-eyday ≤ offset < yearlen+7-eyday`, and Easter's day of year lies between 81 and 116. So any offset
outside −116 to 373 never applies in any year. `buildRRule` drops those from the private list. If
that empties a non-empty list, it keeps a single out-of-range sentinel, so the BYEASTER filter still
rejects every day, exactly as the original list did. So a duplicate never changes an
occurrence, and `String()` reads `OrigOptions`, which is untouched. This applies to `Iterator()`
too. Output is unchanged, and the cost of duplicate-heavy rules drops. The differential and the
golden comparator check both.

### D-4 Set iterator (FR-001, FR-002, FR-005, FR-006)

`Set.Iterator()` calls a private `set.iterator(sig *stopSignal)` with `sig == nil`. Its loop body is
unchanged apart from `charge` calls, which are no-ops when `sig` is nil. `Set.IteratorContext(ctx)`
follows D-1's no-signal shortcut, then:
1. Checks `done` before any setup. An already-done context yields nothing, with `ctx.Err()`.
2. Creates the `stopSignal` before priming. The rule's iterator shares it, so a stop anywhere is
   seen everywhere, but each iterator keeps its own `ended`.
3. Copies, classifies (DATE EXDATE into the civil-date map) and sorts RDATE and EXDATE. This
   one-time preprocessing is linear or n log n in the caller's lists and is not polled (NFR-001's
   stated exclusion, R-7). It then polls once.
4. Primes the rule's first occurrence through the shared latch. A stop during priming returns an
   iterator that yields nothing, with `ctx.Err()`.
5. The closure follows D-1's rule:
   - known exhaustion first: `rlist` is empty;
   - then a forced poll; **(correction, lead, 2026-12-16, post-merge review: this contradicts D-1's "no separate entry poll", and the code follows D-1. A call that finds the set has run out reports a natural end with a nil error, even if `ctx` was cancelled before it, because every value was returned. `TestSetIteratorContextEndFoundAfterCancel` pins this.)**
   - one `charge(1)` per merge turn and per EXDATE advance;
   - after each child `Next`, if the latch is stopped, discard the saved candidate and return false;
   - a delivery check before returning a value.
   A child's false is treated as exhaustion only when the latch is not stopped.

### D-5 BetweenContext (FR-004)

`BetweenContext` checks `done` first. An already-done context returns an empty slice and
`ctx.Err()` without building anything. Otherwise it runs a context-aware copy of `between` over
`IteratorContext`, and returns the collected slice with `errFn()`. The doc comment says the slice
is not a complete answer when the error is non-nil, and that appending to the result is not
interrupted (NFR-001's exclusion).

### D-6 Evidence

- **Deterministic poll coverage** (`rrule_context_test.go`). The hook reports each poll's site and
  whether it was a forced delivery check or a budget poll. For each workload class, the test cancels
  at the first **budget** poll reported from the named internal site, and fails if that site is never
  reached (round 2, finding 7). The workload classes are:
  - a sparse period loop;
  - a dense expansion;
  - a sub-daily attempt loop;
  - timeset rebuilding (HOURLY with every minute and second, BYMONTH=12);
  - a pending drain at the Pacific/Apia 2011-12-30 gap;
  - BYSETPOS ranking;
  - duplicate-heavy BY lists;
  - the Set's merge and EXDATE loops;
  - Set priming.

  Each test asserts that `Next` returns false with `context.Canceled`, and that no more than one
  `pollUnits` budget of units ran after the cancelling poll, counted through the same hook. An
  uncancelled control on the same workload must keep producing occurrences or reach its natural end.
  No wall-clock assertion is needed.
- **Linearization tests:**
  - COUNT=1 after its occurrence, then cancel: nil.
  - Drain to the end, then cancel: nil.
  - Cancel between two `Next` calls with a value buffered: false, `Canceled`.
  - An already-done context: nothing, `Canceled`.
  - An empty rule with an already-done context at construction: `Canceled` (FR-006 precedence).
  - An empty rule iterated to its end, then cancelled: nil.
  - A COUNT=1 rule and a later RDATE in a Set, with an uncancelled `WithCancel`: both values are
    returned (round 2, finding 1).
  - A Set whose rule is stopped mid-search: false, with the stop error, not exhaustion.
- **Latency measurement** (`TestContextStopLatency`, opt-in under `-run` with an environment flag).
  It measures cancel-to-return on the benchmark rules, 20 runs each, with GOMAXPROCS ≥ 2 on an idle
  machine. It reports the maximum and p95 against 10 ms. The brief records the numbers and the
  machine. CI does not assert a wall-clock bound.
- **Differential** (`docs/repro/17-cancellation/`): random rules and sets from a fixed seed. These
  include DST gaps and folds, COUNT, UNTIL, BYSETPOS, duplicate BY values, RDATE, and DATE and
  DATE-TIME EXDATE.
  - Each runs under three contexts: `Background`, an uncancelled `WithCancel`, and `WithDeadline`
    an hour away. `IteratorContext` drained, and `BetweenContext` on random windows, must equal
    `Iterator` and `Between` on the current code.
  - Separately, `Iterator` must equal the published v1.12.2 module on the same rules, which covers
    D-3.
  - Coverage counts must show at least 90% of cases accepted and non-empty.
  - Targeted mutants, each of which must be detected:
    1. the Set does not pass its latch to the rule;
    2. a child false is taken as exhaustion while stopped;
    3. no delivery check;
    4. `stop()` keeps `remain`;
    5. the error is relabelled after the end;
    6. the dedupe drops a value.
- **Benchmarks** (`rrule_context_bench_test.go`), with `-benchmem`:
  - short UTC rules and an RDATE-only Set, including construction;
  - a sparse sub-daily rule;
  - a far `Between` window on a dense rule;
  - the New York DAILY BYSETPOS rule;
  - the advisory's dense rule;
  - the submitter's two rules.

  Each runs as `Iterator` against v1.12.2's code (NFR-002, with equal B/op and allocs/op), and as an
  uncancelled `WithCancel` `IteratorContext` against `Iterator` (NFR-003). **WP01 runs the NFR-003
  benchmark first**, on the cheapest dense rule and on short construction-inclusive calls, before
  the rest of the work (round 2, finding 8). If one receive per delivered occurrence exceeds 5%,
  WP01 stops and the lead decides between relaxing the per-value delivery check and widening
  NFR-003. That decision is recorded here before any further code.

  **Decision record (lead, 2026-12-16, WP01 T001).** Measured on linux/amd64, 32 cores, shared
  machine, `-count=12` medians, uncancelled `WithCancel` against `Iterator`:

  | Workload | Iterator | IteratorContext | Change | allocs/op |
  | --- | --- | --- | --- | --- |
  | `FREQ=SECONDLY;COUNT=100000` UTC, drained | 9.30 ms | 9.51 ms | +2.3% | 5 → 6 |
  | `FREQ=HOURLY;COUNT=24` New York, with construction | 4.43 µs | 4.66 µs | +5.1% | 31 → 32 |
  | `FREQ=DAILY;COUNT=10` UTC, with construction | 1.30 µs | 1.41 µs | +8.2% | 4 → 5 |

  Removing the delivery check brings DAILY×10 to +0.6%, so the check is about 8 ns per value; the
  rest is one allocation (iterator and signal allocated together) and the construction poll.
  Relaxing the check would let a dense rule return up to one budget of buffered values (up to
  4,096) after cancellation, which breaks FR-002. Go 1.16 offers nothing cheaper than a
  non-blocking receive. So the check stays, and NFR-003 is narrowed: at most 5% when draining, and
  on short calls with construction (about 30 values or fewer) at most 10% or 150 ns per call,
  whichever is larger. This affects only callers who opt in to `IteratorContext`; NFR-002 for
  existing calls is unchanged.

  **Second decision record (lead, 2026-12-16, WP03 T016).** This supplements the record above; it
  does not replace it. The full benchmark set (`rrule_context_bench_test.go`, `-count=10`,
  interleaved builds, same machine) gave these results:
  - **Sparse searches:** 1–2% (sparse MINUTELY +1.0%, submitter SECONDLY +1.9%).
  - **Charge path:** the first measurement had sparse MINUTELY at +8.9%, because each per-unit
    charge was a function call. WP03 now writes the count inline at every site inside iteration,
    so a search loop calls out once per budget, and sparse MINUTELY is down to +1.0%.
  - **What remains:** a fixed cost per call and the per-value delivery check.

  | Workload | Values | Iterator | IteratorContext | Change |
  | --- | --- | --- | --- | --- |
  | weekly, 30 values, with construction | 30 | 3.69 µs | 4.26 µs | +566 ns (+15%) |
  | RDATE-only Set, 20 values | 20 | 998 ns | 1153 ns | +154 ns (+15%) |
  | HOURLY×24 New York | 24 | 4.64 µs | 5.02 µs | +380 ns (+8%) |
  | DAILY BYSETPOS New York | 200 | 38.7 µs | 40.9 µs | +2.3 µs (+5.9%) |
  | advisory dense, 100k values | 100,000 | 5.15 ms | 5.41 ms | +2.7 ns/value (+5.2%) |
  | far `BetweenContext`, about 88k values walked | ~88,000 | 6.82 ms | 7.28 ms | +5.2 ns/value (+6.7%) |
  | SECONDLY 100k | 100,000 | 9.30 ms | 9.53 ms | ~ (not significant) |

  Expressed as a percentage, the bound depends on how cheap each value is, which is what the cost
  mechanism determines. So NFR-003 is restated in the mechanism's terms. Against `Iterator()`, an
  uncancelled `IteratorContext` costs at most:
  - **about 300 ns per call** (construction: one larger allocation, the signal, the start poll);
  - **plus 10 ns per value delivered** or walked, which is the FR-002 delivery check;
  - **plus 5%** on searches that deliver nothing.

  Every measured workload meets this. It affects only callers who opt in. NFR-002 for existing
  calls holds: geomean +0.6% over the mission base, with equal bytes and allocations. The +9 to 11%
  on New York DAILY BYSETPOS against v1.12.2 is inherited from the mission base (#46) and tracked as
  kentonium3/rrule-go#50.

  **NFR-002 exception (lead, 2026-12-16, after the Codex WP03 review, finding 3).** This records an
  exception; it does not restate NFR-002, which remains ≤2% for existing methods. Two results exceed
  the bound:
  1. **Far `Between` on dense HOURLY, +2.4% over the mission base.** Measured `-count=20`
     interleaved, p=0.000. That is about 1.8 ns per value walked: the nil check at each charge site
     inside iteration, which FR-005 needs.
  2. **New York DAILY BYSETPOS, +9 to 11% against v1.12.2.** M1 adds nothing to it (n=20, p=0.58).
     It comes from the mission base (#46).

  Every other benchmark is within noise of the mission base, the geomean is +0.6%, and bytes and
  allocations per operation are equal.

  **Rulings:**
  - **For M1:** NFR-002 is judged on M1's own delta against the mission base. Result 1 is accepted as
    a recorded exception, because it is small in absolute terms and needed to satisfy FR-005.
  - **For the release:** result 2 is outside M1. It is a v1.13.0 release-gate item, tracked as
    kentonium3/rrule-go#50 on the 1.13.0 milestone. Kent decides at release whether to fix it or
    accept it.
- **Golden comparator 12:** PASS against v1.12.2.

## Project Structure

### Documentation (this mission)

```
kitty-specs/stop-evaluation-01M9ZB9X/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── contracts/api.md
├── checklists/requirements.md
└── tasks.md, tasks/ (from /spec-kitty.tasks)
```

### Source Code (repository root)

```
rrule.go                       # D-1, D-2: rIterator stop state, poll, RRule.IteratorContext/BetweenContext
rruleset.go                    # D-3, D-4: set.iterator(ctx), Set.IteratorContext/BetweenContext
rrule_context_test.go          # acceptance tests
rrule_context_bench_test.go    # NFR benchmarks
docs/repro/17-cancellation/    # differential and its README
docs/issues/17-cancellation.md # brief; verification record added at the end
CHANGELOG.md                   # Unreleased "Added"
```

**Structure Decision**: single Go package, as every earlier mission.

## Complexity Tracking

No charter violations to justify.

## Implementation Concern Map

### IC-01 — Rule iterator stop, accounting and dedupe

D-1, D-2 and D-3 in `rrule.go`, with `RRule.IteratorContext` and `RRule.BetweenContext`, the
deterministic poll-coverage and linearization tests for rules, and R-3's unit costs. Requirements:
FR-001 to FR-006 and FR-009 for `RRule`, and NFR-001.

### IC-02 — Set iterator, differential, benchmarks and record

D-4 and D-5 on `Set`, D-5 on `RRule`, the differential with its positive control, the benchmarks for
NFR-002 and NFR-003, the CHANGELOG entry, the brief's verification record and the feature-row edits
for the release step. Requirements: FR-001 to FR-008 for `Set`, and NFR-002 to NFR-004. Depends on
IC-01.
