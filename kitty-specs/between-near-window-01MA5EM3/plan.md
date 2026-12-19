# Implementation Plan: Start queries near their window

**Branch**: `feat/between-near-window` (planning on `kitty/mission-between-near-window-01MA5EM3`) | **Date**: 2026-12-18 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/between-near-window-01MA5EM3/spec.md`

## Summary

`RRule` and `Set` `Between`, `After`, `AfterN` and `Contains` start their iterator at a period near the query instant x, instead of at DTSTART, when the rule is eligible (research R-1, conditions E1 to E6).

**The period.** It is the last INTERVAL-aligned period whose civil start is at or before `x − max(0, −minOffset(W))`. Here `minOffset(W)` is the smallest UTC offset the location has between DTSTART's year and x. It is found exactly:
- `time.UTC` costs nothing to check.
- Fixed zones and tzdata zones are walked with `Time.ZoneBounds` from Go 1.19, with a cap on the number of segments.
- Before Go 1.19, only `time.UTC` is positioned.

**Why the results are identical.** A Lemma proves that every value a skipped period could produce is before x. The only state carried across periods is the COUNT counter, the pending gap instants and the last emitted instant. COUNT is excluded, and the other two only affect values before x. So both iterators produce the same values at and after x.

**Sets.** A Set also needs condition S1 (R-2, R-8): no RDATE at or after x has a `Location()` other than the rule's. It is checked by a scan of the RDATEs, with no probes; otherwise the Set uses the full walk. Without it, the merge's tie-break could depend on history.

**What is unchanged.** The generation code (`prepare`, `expand`, `advance`, `emit`, `offer`, `release`) is untouched. `Iterator`, `IteratorContext`, `All`, `Count` and `Before` are unchanged. No exported identifier is added.

## Engineering Alignment

- **Seam:** iterator construction (`initIterator` gains a position-at variant) and the four query methods of `RRule` and `Set`.
- **Invariants:** five, written on `rIterator` (WP01):
  1. Cross-period state is only `count`, `pending`, `last` and `finished`.
  2. The positioning grid matches `advance` for every FREQ.
  3. Every candidate instant is a civil time minus an offset sampled within the profile window. If that window changes, W changes too.
  4. COUNT rules are never positioned.
  5. Set ties follow S1.
- **Fallback:** every condition that can't be established cheaply falls back to the full walk, which is the v1.13.0 behaviour. Correctness never depends on positioning being taken.
- **Lead decisions** (spec Decision Moment and research):
  - COUNT rules keep the full walk.
  - No exported API.
  - Go <1.19 positions UTC only (R-3).
  - NFR-002 is measured on the current stable toolchain (R-5).

## Technical Context

**Language/Version**: Go, module minimum `go 1.16`. `near_zone.go` has the `go1.19` build tag and a legacy twin. The fuzz file needs Go 1.18+. Tests run on the current stable Go and on Go 1.16.15.
**Primary Dependencies**: standard library only
**Storage**: N/A
**Testing**:
- **Standard checks:** `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .`.
- **Deterministic regressions (WP01):** each fails on the research prototype's fixed margin or on the unfixed Set merge, as the case requires. They cover:
  - Codex's −120 h case and the Set tie;
  - COUNT rules;
  - x at DTSTART, before it, and just after it;
  - x beyond 9999, INTERVAL = maxInt, and year 0 and negative years;
  - WEEKLY under each WKST, and an off-list sub-daily clock;
  - Apia 2011-12-30, Kwajalein 1993-08-21, and a parsed gap DTSTART;
  - `AfterN` with n ≤ 0.
- **More deterministic regressions (WP01, R-6):**
  - a finite zone transition at Go's zero instant, transitions at W's endpoints, a first-zone or LMT lookup, and the segment cap;
  - large sub-daily INTERVALs near MAXYEAR;
  - fractional-second x in both `inc` modes for all eight methods;
  - S1 fallback cost, DATE EXDATE ties, and pre-x duplicate history;
  - S1 fallback on Codex's sparse rule, and on a parsed set with a future `RDATE;TZID=` in the rule's zone (R-8).
- **Differential test (WP02):** a fixed seed and a fixed case count (at least 10,000 queries), sequential and reproducible under `go test`. It compares all eight public methods, `Set.After` and `Set.Contains` included, with the full walk by instant, `Location()` pointer, zone name and offset.
- **Fuzz target (WP02):** compares positioned queries with the full walk for a fuzzed rule, offset and x.
- **One-off checks recorded in the WP02 review:** a 10-minute run and the mutation table (research "Mutations").
- **Golden comparison:** comparator 12 in strict mode against v1.13.0, with exactly the 7 differences already listed for v1.14.0, plus established mode.
- **Other platforms:** Go 1.16.15 and GOARCH=386 runs.
**Target Platform**: any Go platform
**Project Type**: single Go library package at the repository root
**Performance Goals**:
- **NFR-001:** at 20 years, `Between` at least 50× for DAILY and HOURLY, Set `Between` at least 20×, and `After` at least 100× for DAILY. The research measured 86× to 2,510×.
- **NFR-002:** no existing benchmark above +10% time, and no allocs/op increase, measured on the current stable toolchain (R-5). Exact toolchains and paired runs are recorded. Two new fallback-cost benchmarks must not exceed v1.13.0 by more than 10%:
  - **S1 fallback:** an otherwise eligible rule (DAILY UTC, no COUNT, x 20 years out) with an RDATE at or after x in another location, so the scan runs and triggers the fallback.
  - **Early exit:** a COUNT rule with RDATEs in another location, covering the exit before the scan.
**Constraints**: no new exported identifiers; no new dependencies; Go 1.16 minimum; results identical to the full walk
**Scale/Scope**: about 150 lines of library code (`near.go`, `near_zone.go`, `near_zone_legacy.go`, plus edits to `rrule.go` and `rruleset.go`), with tests, a benchmark and docs

## Charter Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Directive | Check | Result |
|-----------|-------|--------|
| RRULE-001 Compatibility and minimal fixes | No signature change and no exported addition. Every query result is identical to v1.13.0's full walk: shown by the differential test, the fuzz target and comparator 12's strict mode. The change sits at iterator construction and doesn't alter generation. | Pass |
| RRULE-002 Test-first and independent review | Regressions go red, then green (C-004). The implementer is Claude Opus 5.5. Codex reviews post-plan, each WP and post-merge, with a different-model fallback, recorded with dates. | Pass |
| RRULE-003 Private development and coordinated release | Development happens in the dev repo. The public port follows the changelog-flow runbook. | Pass |
| RRULE-004 Scope and discipline | Milestone 1.14.0, #41 only. #61 is a separate issue. Commits are scoped Conventional Commits, with "Refs" and no closing keywords. | Pass |

Post-design re-check: the design adds no dependency and no exported identifier. The fallback keeps v1.13.0 behaviour wherever eligibility isn't proven. Pass.

## Project Structure

### Documentation (this mission)

```
kitty-specs/between-near-window-01MA5EM3/
├── spec.md
├── plan.md
├── research.md          # R-1..R-5, definitions, eligibility, proof, tests, benchmarks
├── data-model.md
├── quickstart.md
└── tasks.md             # /spec-kitty.tasks
```

No `contracts/`: the mission adds no interface. `meta.json` records `"contracts": "none"` with its rationale.

### Source Code (repository root)

```
near.go               # new: iteratorNear, position (E1–E6, the grid per FREQ), floorDiv
near_zone.go          # new, go1.19: offsetFloor via Time.ZoneBounds, segment cap
near_zone_legacy.go   # new, !go1.19: offsetFloor for time.UTC only
rrule.go              # initIterator → initIteratorAt(nil); four queries use iteratorNear; invariant docs
rruleset.go           # iteratorAt(sig, near) with S1 check; four queries pass the query instant
near_regress_test.go  # new (WP01): deterministic regressions
near_diff_test.go     # new (WP02): fixed-seed differential test
near_fuzz_test.go     # new (WP02, go1.18): fuzz target
near_bench_test.go    # new (WP02): NFR-001 shapes
docs/design.md, docs/limitations.md, CHANGELOG.md
```

**Structure Decision**: a single package at the repository root, as in every earlier mission.

## Implementation Concern Map

- **IC-01 Positioning core (WP01).**
  - `position` implements E1 to E6 with the closed-form period index per FREQ, rounded down to a multiple of INTERVAL. The arithmetic is overflow-safe: divide before multiplying, and WEEKLY checks `I ≤ days/7`.
  - It positions before the first `rebuild`, so the year tables are built once.
  - `offsetFloor` treats a zero segment end as "no end" only at or after Go's zero instant; before it, the query falls back (R-6).
  - `offsetFloor` is split by build tag: `ZoneBounds` from Go 1.19, UTC only before.
  - The four `RRule` queries use `iteratorNear`.
  - Regressions come first, red on the fixed-margin variant.
- **IC-02 Set positioning (WP01).**
  - `iteratorAt(sig, near)` keeps `iterator(sig)`'s behaviour for `near == nil`.
  - The rule's eligibility at x is established first. S1 is then a linear scan, with no probes: the rule is positioned only when no RDATE at or after x has a `Location()` other than the rule's. Otherwise the Set uses the full walk (R-8, superseding R-6's and R-7's probes).
  - A parsed set with a future `RDATE;TZID=` therefore falls back. `docs/limitations.md` records this.
  - The work is re-implemented on current source. No prototype file is copied whole, because the prototype predates #60's `rruleset.go` writer change.
  - The four `Set` queries pass x. The Set tie regression is red first.
- **IC-03 Invariant docs and user docs (WP01).**
  - The five invariants go on `rIterator`.
  - `docs/design.md` gets a section on positioned queries.
  - `docs/limitations.md` notes that query cost depends on the window, not the distance, except for COUNT rules, Go <1.19 zoned rules and S1 fallbacks.
  - CHANGELOG gets an Unreleased performance note, with no vendor named.
- **IC-04 Differential, fuzz and benchmark evidence (WP02, depends on WP01).**
  - The fixed-seed differential test with the research generator's coverage.
  - The fuzz target, and the NFR-001 benchmark.
  - Recorded in the WP review: the 10-minute run, the mutation table, benchstat for NFR-001 and NFR-002 on the stable toolchain, and comparator 12 in both modes.

**Work package split at tasks (lead ruling, 2026-12-18).** The tasks step splits the work into three WPs rather than the two named above, so each stays within the WP size guidance:
- **WP01:** IC-01, plus invariants 1 to 4.
- **WP02:** IC-02, invariant 5 and IC-03's user docs and CHANGELOG (depends on WP01).
- **WP03:** IC-04 (depends on WP02).

Comparator 12 moves to WP02's gates. Where a line above says WP01 or WP02, `tasks.md` and the WP files govern.

## Complexity Tracking

| Item | Why needed | Simpler alternative rejected because |
|------|-----------|--------------------------------------|
| Build-tag split of `offsetFloor` | `Time.ZoneBounds` exists only from Go 1.19, and the module minimum is 1.16 | Sampling offsets misses short segments; assuming the tzdata contract fails for `FixedZone` (Codex's counterexample) |
| Set condition S1 | Merge ties across locations depend on history before x | Ignoring them returns the wrong location (research counterexample) |

## Review record

- **Research:** a Claude Opus 5.5 research agent, 2026-12-18. Codex reviewed the first round adversarially (NO-GO on the fixed margin, GO for a mission), and the second round fixed both counterexamples (research.md).
- **Post-plan review 1:** Codex, 2026-12-18. NO-GO: a zero zone-segment end is ambiguous, and the S1 cap bounded calls, not work. Also minor findings on FR-001/FR-004 wording, evidence fixtures, and the prototype's pre-#60 baseline. All accepted and folded in (research R-6). Codex confirmed the rest of the proof sound.
- **Post-plan review 2:** Codex, 2026-12-18. NO-GO: S1 probes were not work-bounded on sparse rules. Resolved with UNTIL-clamped probes and a conservative guard (research R-7). Codex accepted the zero-end rule and the round-1 minors.
- **Post-plan review 3:** Codex, 2026-12-18. NO-GO: clamped probes can miss a tie in a custom zone (`pastUntil`'s frontier assumption), and sub-daily `attempts` searches aren't UNTIL-bounded. Resolved by dropping probes: S1 is a pointer scan, and any foreign-location RDATE at or after x means fallback (research R-8).
- **Post-plan review 4:** Codex, 2026-12-18. NO-GO only on artifact consistency: the current S1 definitions still named probes, and the fallback benchmark exited before the scan. Both fixed; R-6 and R-7 are marked superseded. Codex confirmed the scan-only design sound and found no other requirements gap.
