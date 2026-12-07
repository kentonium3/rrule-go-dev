# Implementation Plan: DST gap instances per RFC 5545 Erratum 4271

**Branch**: `kitty/mission-dst-gap-erratum-4271-01M97QDR` → `fix/dst-gap-erratum-4271` → PR to `main` (not merged) | **Date**: 2026-12-07 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/dst-gap-erratum-4271-01M97QDR/spec.md`; brief `docs/issues/08-dst-gap-erratum.md`.

## Summary

v1.9.0 treats a candidate whose local time falls in a spring-forward gap as invalid and skips it.
Under verified RFC 5545 Erratum 4271, that candidate is a real instance: it resolves with the UTC
offset before the gap (§3.3.5) and counts. The change belongs at the one place v1.9.0 decides
"gap ⇒ invalid": civil-candidate resolution. Making gap candidates valid creates two new
obligations that v1.9.0 never had to meet:

1. **Order.** A shifted instance can resolve later than nominal candidates the iterator produces
   after it. Lord Howe's 30-minute gap with `MINUTELY;INTERVAL=20` produces 02:30, 02:50, then
   02:40, and `emit()` drops anything not later than the last instant. python-dateutil 4.0.0
   returns that sequence out of order (research R-4). Kent's decision DM-01M97QWP32QK3GBFT2HNVMPYD4
   is to add a small pending buffer of shifted instants, released in instant order before any later
   instant, across period boundaries.
2. **Duplicates.** A shifted instance can coincide with a nominal one. §3.8.5.3 says to ignore the
   duplicate. For BYSETPOS, Kent's decision DM-01M97QFM33KZ2FC3GK7DQRRS7K is to remove duplicates
   before ranking.

The rank-space special case for a DTSTART inside a gap (`anchorCollision` and the anchor branch of
`dayRanks`) becomes an instance of period-wide duplicate removal and is deleted. The `civilCandidate`
anchor shortcut stays, because it also keeps an explicitly supplied later-fold DTSTART
authoritative (post-plan review 1, finding 2).

## Technical Context

**Language/Version**: Go; module minimum `go 1.16` (unchanged). Developed with go1.25.14; the fuzz target is `go1.18`+ as today.
**Primary Dependencies**: Go standard library only (`time`, `sort`). No new dependencies.
**Storage**: N/A
**Testing**: `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .`, `go test -run=^$ -fuzz=FuzzIterate -fuzztime=60s`, plus a Go 1.16 toolchain run of `go test ./...` as the previous mission did. Red-first regression tests in `rrule_dst_test.go`. Zoned fuzz target `FuzzIterateZoned` with a reference oracle. Golden comparison by the mission comparator in `docs/repro/08-dst-gap/` (reusing the `05-07-backlog` driver) against baseline v1.9.0.
**Target Platform**: Library consumers on any Go platform. CI covers Linux, macOS and Windows, with Go 1.16 and stable.
**Project Type**: single (Go library at the repository root)
**Performance Goals**: `BenchmarkIterator` and `BenchmarkDSTAnnualBysetpos` within 10% of v1.9.0 (NFR-003). Non-gap days keep the existing fast path, and the BYSETPOS path never expands the day × time product on regular days.
**Constraints**: No exported API change (C-001); RFC 5545 plus verified errata are normative (C-003); byte-identical output outside gap instances (NFR-001).
**Scale/Scope**: About 6 production functions touched in `civil_time.go` and `rrule.go`, plus test-only oracle and fuzz code; one work package.

## Charter Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Directive | Status | How the plan satisfies it |
|---|---|---|
| RRULE-001 Compatibility and minimal fixes | Pass | No exported identifier changes. The behaviour change is limited to gap instances, as RRULE-004 and Erratum 4271 require. Golden comparison against v1.9.0 with each difference categorised. No dependencies. The fix lands at the root cause (gap resolution) and deletes the gap-anchor ranking special case (`anchorCollision`) that period-wide deduplication replaces. Go 1.16 minimum kept. The change is recorded in the spec and the changelog. |
| RRULE-002 Test-first verification and independent review | Pass | Every regression test fails on v1.9.0 first (red evidence saved). Full gate set including 60 s of FuzzIterate. The implementer and reviewer are different models, recorded with the date. |
| RRULE-003 Public workspace, coordinated release | Pass | Work stays in this repository. No public action; the port to kentonium3/rrule-go is a separate, Kent-gated step (`docs/runbooks/changelog-flow.md`). LICENSE and README notice untouched. |
| RRULE-004 Scope and operational discipline | Pass | Scope is #14 only, one work package, target v1.10.0. Full arc including the independent post-plan review before tasks. D-3 applied: the mission-branch anomaly at create (spec-kitty/spec-kitty#7909) was diagnosed, matched to the registry workaround and recorded in research R-6. |

Post-design re-check: still passes. Design adds no exported identifiers and no dependencies.

## Design

### D-1 Gap resolution (FR-001, FR-002)

`civilDay.resolve(clock)` keeps its contract for existing and repeated times: it picks the first
occurrence. For a clock inside `[gapStart, gapEnd)` it returns the instant
`midnight + clock − before` (the pre-gap offset). This is the same formula `civilFields.explicit`
already uses for a gap DTSTART. It also reports `shifted = true`. The method no longer returns
"invalid" for a gap; invalid dates such as February 30 never reach it, because the day mask
filters them (FR-007 unchanged). `explicit` reuses the same branch.

### D-2 Pending buffer for shifted instances (FR-003, FR-005; decision DM-01M97QWP32QK3GBFT2HNVMPYD4)

*Revised after post-plan review 1, findings 1 and 4.*

`rIterator` gains a small sorted slice `pending []time.Time` and an `offer(res, shifted)` step in
front of the existing `emit`:

- **A shifted instance** is inserted into `pending` in order, unless the same instant is already
  pending.
- **A nominal instance** first releases, through `emit`, every pending instant earlier than itself.
  A pending instant equal to it is dropped as a duplicate. Then the nominal instance goes to `emit`.
- **Release frontier, at the end of each generation period.** *(Tightened after review 2, finding
  1.)* Once generation has advanced its cursor to the period it will actually produce next, after
  INTERVAL, clock-filter jumps, date carry and year normalisation, it computes that period's
  unfiltered start `S`:
  - YEARLY: January 1 00:00:00.
  - MONTHLY: day 1 00:00:00.
  - WEEKLY: the WKST-aligned first day 00:00:00, as reached by the existing `INTERVAL*7 − offset`
    advance.
  - DAILY: the day at 00:00:00.
  - HOURLY: the hour, truncated to minute and second 0.
  - MINUTELY: the minute, truncated to second 0.
  - SECONDLY: the second.

  Truncation matters, because BYMINUTE/BYSECOND can expand to values earlier than the cursor's
  retained minute and second. Then `L = S (read as UTC wall time) − max(before, after)` of `S`'s
  `civilDay` profile, and every pending instant `< L` is released.

  **Why `L` is a lower bound.** Every later candidate has nominal time `n ≥ S`. Its instant is
  `n − off(n)`, where `off(n)` is the offset the existing resolution picks. The profile samples
  offsets at the endpoints `S`'s civil midnight −24 h and +48 h (`civil_time.go` `newCivilDay`),
  and with at most one transition in that window it covers every offset in force from 24 h before
  to 48 h after `S`'s day. For `n` inside that window,
  `off(n) ≤ max(before, after)`, and therefore `n − off(n) ≥ S − max(before, after) = L`. For `n`
  beyond the window, `n ≥ S + 24 h`, and any offset change after the window happens at a later
  physical instant, so the resolved instant cannot precede instants resolved inside the window.
  This holds for negative offsets: New York's maximum of −04:00 gives `L = S + 4 h`. It also holds
  for Apia's −10 → +14 jump: the maximum is +14, which is conservative. The bound relies on the
  same modern-zone assumptions the existing profile already states: transitions more than 72 h
  apart, offsets within ±24 h, jumps of at most one day (Apia's whole-day skip is the supported maximum).

  Computing `L` for the actual next period, not a skipped intermediate one, is what makes pending
  storage limited to one gap window. A rule whose BY-filters exclude every nominal candidate still
  releases period by period, so COUNT and UNTIL keep working. The cost is one profile lookup per
  period, made only while `pending` is non-empty.

**Termination contract.** One helper finishes the iterator, with a reason, and finishing is
irreversible:

- *COUNT exhausted* (inside `emit`): finish immediately and discard `pending`. `r.len` is the
  emitted total.
- *UNTIL passed* (inside `emit`): finish and discard `pending`. Pending instants are released in
  ascending order, so all remaining ones are later than UNTIL too.
- *Generation exhausted* (the `MAXYEAR` and interval-bound returns, the UTC period-after-UNTIL
  check): drain `pending` in order through `emit`, which may itself stop at COUNT or UNTIL, then
  finish. `r.len` is set after draining.

After finishing, `next()` keeps returning false, and `All`, `Between`, `After`, `Before` and the
set iterator see one consistent end.

`emit` stays the single place that applies DTSTART, UNTIL, COUNT and ascending uniqueness, so COUNT
counts in instant order and UNTIL compares the shifted instant (spec edge cases). The first nominal
instant after a gap releases the pending instants; otherwise the period frontier does. Its size is
bounded by the rule's candidates inside one gap: up to gap-seconds ÷ INTERVAL for `SECONDLY`,
which is 3,600 for a one-hour gap, and far fewer for coarser frequencies. Iteration over a rule
with no gap days never touches the buffer.

### D-3 BYSETPOS on distinct instants (FR-004; decision DM-01M97QFM33KZ2FC3GK7DQRRS7K)

*Revised after post-plan review 1, finding 3.*

`dayRanks` today removes gap clocks as "holes" from a day's rank space. The new rule ranks the
period's distinct instants, with duplicates removed before positions are computed:

1. **Regular days** keep the arithmetic fast path: `len(timeset)` ranks, resolved on demand.
2. **Gap days**, and every selected day **in the same period** whose resolved instant range overlaps
   a gap day's shifted range, are merged into one explicit segment. The segment is a sorted,
   duplicate-free list of resolved instants. *(Corrected after review 2, finding 3.)* Overlap is
   decided from resolved instant ranges, whatever the jump length. That catches a one-hour gap at
   the end of a day overlapping the next day's early hours (America/Nuuk: 2024-03-30 23:30 shifted
   and 2024-03-31 00:30 are both `01:30Z`) as well as Apia's whole-day skip. Days filtered out by
   BY-rules, and days in adjacent periods, are never added to a segment.
3. The period's rank space is the sequence of segments, arithmetic and explicit, in instant order.
   Its total is computed after merging, so positive, negative and mixed positions all see only
   distinct instants.

Selected instants are fed through `offer` with their shifted flag, so ordering across periods is
covered too. The existing `timeContains` check on the selected set stays as a guard but is no
longer what implements the duplicate rule.

### D-4 Narrow the DTSTART-anchor special case

*Revised after post-plan review 1, finding 2.*

**Keep** the `civilCandidate` anchor shortcut. It is how an explicitly supplied DTSTART stays
authoritative, including a later-fold instant (`TestDSTAuthoritativeLaterFold`). When the anchor's
clock is inside the day's gap, the shortcut's result equals D-1's resolution and is flagged
`shifted`.

**Delete** `anchorCollision` and the anchor-retention branch of `dayRanks`. They exist only to
stop a gap anchor from occupying a rank that a resolved instant already holds, and D-3's
period-wide deduplication now does that for every shifted instance. `TestDSTAuthoritativeLaterFold`
and `TestDSTGapAnchorCrossDayRanks` keep their expectations, because deduplication restores their
cardinality. Some existing tests encode the v1.9.0 skip and must change: see the *Existing-test
expectation audit* below.

### D-5 Unchanged by design

- Repeated (fall-back) local times: first occurrence, unless the explicit DTSTART is the later
  fold (FR-006).
- Invalid dates (FR-007).
- DTSTART interpretation, plus floating and UTC rules (FR-008). With UTC there is no gap, so the
  profile has `before == after` and the fast path is unchanged.
- `String()`.
- `RRuleSet` merge logic: it consumes ascending per-rule iterators, which D-2 guarantees.

```mermaid
flowchart LR
  C[candidate clock on day] --> R{civilDay.resolve}
  R -->|exists / repeated| N[nominal instant]
  R -->|in gap| S[shifted instant<br/>pre-gap offset]
  S --> P[(pending, sorted, unique)]
  N --> F[release pending < N] --> E[emit: DTSTART/UNTIL/COUNT/ascending-unique]
  P --> F
  X[generation exhausted] --> F2[drain pending in order] --> E
  Y[COUNT or UNTIL reached in emit] --> D[discard pending; finish]
  B[period end] --> W[release pending < L] --> E
```

### Test plan (red first)

New tests go in `rrule_dst_test.go` and drive the public API (`All`, `Iterator`, `Between`, `After`,
`Before`, `RRuleSet`, `StrToRRule`). Each one is first run against v1.9.0 and its failure recorded.

| Group | Cases | Requirements |
|---|---|---|
| T-1 #14 table | NY DAILY/WEEKLY/MONTHLY at 02:30; Sydney DAILY 02:30; the 09:00 control | FR-001, FR-002 |
| T-2 Collisions | NY HOURLY from 00:00 (equal to v1.9.0, kept as a guard); Lord Howe HOURLY (02:30 +11 appears); NY `BYHOUR=2,3;BYMINUTE=30` with BYSETPOS=1 (03:30) and BYSETPOS=2 (no instance that day) and BYSETPOS=-1 | FR-003, FR-004 |
| T-3 Order | Lord Howe `MINUTELY;INTERVAL=20` from 02:00 → 02:30, 02:40, 02:50, 03:00; Santiago and Beirut midnight gaps, DAILY at 00:30 and HOURLY from the previous 22:00; assert strictly ascending with no repeats over long runs in every test zone | FR-003, FR-005, SC-003 |
| T-4 Paths | UNTIL just before / at / after a shifted instant; `Between`/`After`/`Before` straddling it; iterator vs `All`; `RRuleSet` with an RDATE equal to the shifted instant (appears once) and an EXDATE equal to it (removed) | FR-005 |
| T-5 Controls | Sydney fall-back DAILY 02:30 (AEDT first); `BYMONTHDAY=30` across February; floating and UTC rules on the same dates; gap DTSTART (anchor equivalence, D-4) | FR-006, FR-007, FR-008 |

| T-6 Sparse and dense gap-only selectors (review finding 1) | NY `YEARLY;BYMONTH=3;BYDAY=2SU;BYHOUR=2;BYMINUTE=30;COUNT=1` from 2027-03-01 → 2027-03-14 03:30 EDT, returned within a bounded time; the same with `BYMINUTE=0..59;BYSECOND=0..59;COUNT=5`; a test-only hook asserts peak `pending` length ≤ the gap window | FR-001, FR-002, NFR-002 |
| T-7 Termination (review finding 4) | Lord Howe `MINUTELY;INTERVAL=20;COUNT=2` and `COUNT=3` from 02:00 (COUNT ends during a pending release and during a nominal emission); UNTIL equal to a pending instant; MAXYEAR or interval-bound exit with instants pending; `next()` after exhaustion stays false; `All()` called twice gives the same result | FR-002, FR-005 |
| T-8 BYSETPOS across days (review finding 3) | Apia 2011-12-30 skip with `BYSETPOS=3`, `-3`, `1,-1`, and `2,-2` for YEARLY, MONTHLY and WEEKLY; NY and Lord Howe gap days with negative positions | FR-004 |
| T-10 Frontier (review 2, finding 1) | Gap-only selectors with INTERVAL=2/3 (YEARLY, MONTHLY), WEEKLY with `WKST=SU` and `WKST=TH`, HOURLY/MINUTELY with expanded `BYMINUTE`/`BYSECOND` lists below DTSTART's minute and second; assert exact output and the bounded peak `pending` length | FR-001, FR-005 |
| T-11 Cross-midnight segment (review 2, finding 3) | America/Nuuk `MONTHLY;BYMONTHDAY=30,31;BYHOUR=0,23;BYMINUTE=30` with `BYSETPOS=3`, `-3`, `1,-1`; the same dates as WEEKLY (`BYDAY=SA,SU`) and YEARLY (`BYMONTH=3`) | FR-003, FR-004 |
| T-9 Dense SECONDLY | NY `SECONDLY;INTERVAL=7` across the full 02:00 gap (7 does not divide 3600), with the expected sequence and length checked exactly | FR-001, FR-003, SC-003 |

**Reference oracle and zoned fuzzing (review finding 5).** A test-only brute-force expander,
independent of the iterator, works in four steps *(global ordering added after review 2, finding
5)*:

1. For each frequency period, resolve every candidate by direct offset arithmetic, sort it,
   de-duplicate it and apply BYSETPOS.
2. Collect the selected instants of every period up to a horizon that runs at least 48 hours of
   nominal time past the last instant needed. Stopping after COUNT candidates is not enough,
   because a later period can contain an earlier instant.
3. Sort and de-duplicate the collected instants globally.
4. Apply DTSTART, UNTIL and COUNT.

Tests T-1 to T-11 assert exact sequences and lengths against hand-written expectations and
also against the oracle. A new `FuzzIterateZoned` (`go1.18` build tag, like `FuzzIterate`) picks a
zone from New York, Sydney, Lord Howe, Santiago, Beirut and Apia, picks a DTSTART near a
transition, and builds a bounded rule (frequency, INTERVAL, small BY-lists, BYSETPOS, COUNT). It
asserts no panic, termination within a time bound, strictly ascending and unique results, and
equality with the oracle. Gates run it for 60 seconds alongside `FuzzIterate`.
`BenchmarkDSTAnnualBysetposZoned` (New York, dense annual BYSETPOS) joins the NFR-003 comparison.

Non-vacuity: each control in T-5 shares its fixture with a T-1/T-2 case that changes, so a probe
that cannot see gaps cannot pass. D-1 and D-2 are proven half by half: reverting D-2 alone must
turn T-3 red, and reverting D-1 alone must turn T-1 red.

### Existing-test expectation audit (review 2, findings 2 and 7)

Existing tests that encode v1.9.0's skip must change with the approved semantics. The implementer
records, for each one, the old expectation, the new expectation and the reason, in the WP review
record. Each new expectation is derived from the RFC rule and confirmed by the reference oracle,
not copied from the new implementation's output.

| Test | Expected change (Codex's derivation, to be confirmed) |
|---|---|
| `TestDSTGapAnchorPeriodControls/FilteredResolvedDayRetainsAnchor` | Both 2011-12-30 Apia gap candidates now exist and BYMONTHDAY=30 excludes Dec 31: `19:00Z`, `20:00Z` (Dec 30), then `2012-01-29T19:00Z` |
| `TestDSTSydney/DailyGap` | Includes `2022-10-01T16:30Z`; the last COUNT-limited result moves |
| `TestDSTAllFrequencies/{YEARLY,MONTHLY,WEEKLY,DAILY}Gap` | Sep 30 16:30Z, Oct 1 16:30Z, Oct 2 15:30Z |
| `TestDSTPublicQueries` | Shared sequence and its query/UNTIL assertions include the shifted Oct 2 instance |
| `TestDSTEveryFrequencyEveryZone` | Coarse-frequency NYGap, SydneyGap and LordHoweGap cases; LordHoweGap HOURLY/MINUTELY/SECONDLY second result `2023-09-30T15:45Z` (02:15 → 02:45) |

Expected unchanged, and kept as controls: `TestDSTAuthoritativeLaterFold`,
`TestDSTGapAnchorCrossDayRanks`, `TestDSTGapAnchorPeriodControls/LaterDailyPeriodKeepsNormalRanks`,
the New York and Sydney sub-daily gap cases (their shifted instances collide with later nominal
candidates), and every fall-back, UTC and floating case. Any other existing test whose expectation
changes is a finding that stops implementation until it is explained.

### Golden comparison (NFR-001)

*Revised after post-plan review 1, finding 6.*

**Baseline.** This repository's `main` at `21cc96e`; its library files are byte-identical to public
`v1.9.0`. Export it with `git archive` into a temporary directory. Both trees declare the same
module path, so build the existing driver `docs/repro/05-07-backlog/golden/main.go` in each tree.
Don't reuse the inherited comparator's pinned historical hashes. New mission-local tooling in
`docs/repro/08-dst-gap/` (a `//go:build ignore` program) does the comparison.

1. **Sampling.** Reuse `corpus-dst.json` and `corpus-forms.json`, and add `corpus-gap.json` for
   New York, Sydney, Lord Howe, Santiago, Beirut and Apia. Place each fixture so its transition
   and any COUNT exhaustion fall inside the sample, or give it a longer sample (64, or until
   exhaustion). *(Review 2, finding 6.)* Where exhaustion matters, sample both trees through
   exhaustion, so that a one-longer revised sequence (New York DAILY 02:30, March 1 to 16, 2027:
   15 results in the baseline, 16 revised) is not reported as an exhaustion difference. Record corpus counts and provenance.
2. **Field-specific acceptance.** For every row, `String()`, error status and exhaustion must be
   byte-equal; there is no exception for any category. Occurrences may differ only where each
   differing occurrence is explained individually as one of:
   - (a) a gap instance now included, identified by the nominal clock being inside that day's gap;
   - (b) a COUNT, UNTIL or BYSETPOS consequence of (a) in the same row;
   - (c) an ordering repair.

   Rows with no gap day in their sampled span must be identical.
3. **Sensitivity checks.** The comparator is run on three doctored copies of the candidate output.
   Each must fail:
   - one non-gap occurrence altered;
   - one `String()` altered;
   - one gap row reverted to the baseline value while its row is marked as changing.
4. **Report.** Unchanged and changed row counts, and every explained occurrence, saved under
   `kitty-specs/dst-gap-erratum-4271-01M97QDR/evidence/`.

## Project Structure

### Documentation (this mission)

```
kitty-specs/dst-gap-erratum-4271-01M97QDR/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── checklists/requirements.md
├── decisions/                 # DM-01M97QFM… (BYSETPOS), DM-01M97QWP… (ordering)
├── reviews/                   # post-plan review, WP review records
├── evidence/                  # red/green runs, golden diff, gate logs
└── tasks.md, tasks/           # /spec-kitty.tasks output
```

### Source Code (repository root)

```
civil_time.go        # D-1 gap resolution; D-3 gap-day rank list; D-4 deletions
rrule.go             # D-2 pending buffer in rIterator/generate/emit; D-3 BYSETPOS wiring
rrule_dst_test.go    # T-1 … T-11 regression tests, existing-test audit, zoned benchmark
rrule_dst_oracle_test.go  # new: test-only reference oracle
rrule_fuzz_test.go   # FuzzIterateZoned
docs/repro/08-dst-gap/    # new: mission comparator and corpus-gap.json
CHANGELOG.md         # Unreleased consumer entry (C-004)
docs/timezones.md, docs/design.md  # user docs that describe the v1.9.0 skip ("Generated gaps and folds")
```

**Structure Decision**: Single Go library at the repository root. Production changes stay within the two
files that own civil-time resolution and generation. New files are test-only
(`rrule_dst_oracle_test.go`) or `//go:build ignore` tooling (`docs/repro/08-dst-gap/`), plus
mission records.

No external interface is defined; `meta.json` records `contracts: none` with its rationale. The
exported Go API is the contract, and C-001 preserves it.

## Complexity Tracking

No charter violations to justify.

## Implementation Concern Map

### IC-01 — Gap instances resolve, order and count per Erratum 4271

- Purpose: implement D-1 to D-4 at civil-candidate resolution and the iterator's release path.
  Delete the anchor special case. Pin D-5.
- Requirements: FR-001 … FR-008; NFR-001 … NFR-003; SC-001 … SC-004; C-001 … C-006.
- Surfaces: `civil_time.go`, `rrule.go`, `rrule_dst_test.go`, `rrule_dst_oracle_test.go`,
  `rrule_fuzz_test.go`, `docs/repro/08-dst-gap/`, `CHANGELOG.md`, `docs/timezones.md`, `docs/design.md`.
- Evidence: red runs on v1.9.0; green runs; half-by-half reverts (D-1, D-2 order, D-2 frontier, D-3);
  field-specific golden comparison with sensitivity checks; FuzzIterate and FuzzIterateZoned for 60 s each,
  race, vet, gofmt and the Go 1.16 run; benchmark comparison including the zoned benchmark.
- Review: post-plan reviews 1 and 2 (Codex, 2026-12-07), dispositions in `reviews/post-plan-review-1.md`
  and `reviews/post-plan-review-2.md`.
- Single concern: the four design parts share one resolution result and one release path, so
  splitting them would create competing partial designs. This is one work package, as RRULE-004
  states.
