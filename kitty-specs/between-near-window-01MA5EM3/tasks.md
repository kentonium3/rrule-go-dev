# Tasks: Start queries near their window

**Mission:** `between-near-window-01MA5EM3` · **Planning branch:** `feat/between-near-window` · **Merge target:** `feat/between-near-window`
**Inputs:** `spec.md` (FR-001 to FR-005, NFR-001 to NFR-003, C-001 to C-005, SC-001 to SC-003), `plan.md` (IC-01 to IC-04), `research.md` (R-1 to R-8, definitions, eligibility E1 to E6, proof, S1), `data-model.md` (E-1 to E-3), `quickstart.md`, and the brief `docs/issues/23-between-near-window.md`.

The research prototype was kept outside the repository and predates #60. Implement on current source and copy no prototype file whole (research R-6).

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | `RRule` regressions: Codex's −120 h case, the zero-end custom zone, COUNT, x at, before and just after DTSTART, x beyond 9999, INTERVAL = maxInt, year 0 and negative years, WEEKLY per WKST, off-list sub-daily clock, Apia 2011, Kwajalein 1993, parsed gap DTSTART, W-endpoint transitions, LMT, segment cap, sub-daily INTERVAL near MAXYEAR, `AfterN` n ≤ 0, fractional x in both `inc` modes | WP01 | |
| T002 | `offsetFloor`: `near_zone.go` (go1.19, `ZoneBounds`, zero-end rule, segment cap) and `near_zone_legacy.go` (UTC only) | WP01 | |
| T003 | `position` (E1 to E6, period grid per FREQ, overflow-safe) and `iteratorNear` in `near.go`; `initIteratorAt` in `rrule.go`, positioning before the first `rebuild` | WP01 | |
| T004 | `RRule.Between`, `After`, `AfterN` and `Contains` use `iteratorNear` | WP01 | |
| T005 | Invariant docs 1 to 4 on `rIterator` | WP01 | |
| T006 | WP01 gates | WP01 | |
| T007 | `Set` regressions: the tie across locations, a parsed future `RDATE;TZID=`, Codex's sparse-rule fallback, DATE EXDATE ties, pre-x duplicate history, an RDATE before x, PERIOD RDATE metadata, fractional x in both `inc` modes | WP02 | |
| T008 | `Set.iteratorAt(sig, near)` with the S1 scan; the four `Set` queries pass x; invariant doc 5 | WP02 | |
| T009 | Docs: `docs/design.md` section, `docs/limitations.md`, CHANGELOG performance note | WP02 | |
| T010 | WP02 gates, including comparator 12 in both modes | WP02 | |
| T011 | `near_diff_test.go`: fixed-seed, fixed-count differential test over all eight methods | WP03 | [P] |
| T012 | `near_fuzz_test.go`: `FuzzNearQueries` (go1.18) | WP03 | [P] |
| T013 | `near_bench_test.go`: NFR-001 shapes and two fallback-cost benchmarks | WP03 | [P] |
| T014 | Recorded evidence: 10-minute run, mutation table, benchstat (NFR-001, NFR-002), fuzz, Go 1.16.15, GOARCH=386 | WP03 | |

## WP01: Positioning for `RRule` queries

- **Prompt:** [tasks/WP01-rrule-positioning.md](tasks/WP01-rrule-positioning.md)
- **Priority:** P1, first. **Requirements:** FR-001, FR-003, FR-004, FR-005, C-001, C-002, C-004.
- **Goal:** `RRule` `Between`, `After`, `AfterN` and `Contains` start at the period research R-1 selects when E1 to E6 hold, and use the full walk otherwise, with identical results.
- **Independent test:** the T001 regressions pass. Each fails on a weakened variant: a fixed 3-day margin, a zero end treated as unbounded, or positioning switched off where a test asserts positioning was used.

Subtasks:

T001 `RRule` regressions (WP01)
T002 `offsetFloor` with build-tag split (WP01)
T003 `position`, `iteratorNear` and `initIteratorAt` (WP01)
T004 Wire the four `RRule` queries (WP01)
T005 Invariant docs on `rIterator` (WP01)
T006 WP01 gates (WP01)

**Dependencies:** none. **Risks:** grid drift from `advance` (invariant 2), and overflow with large INTERVAL. Both are covered by T001 and by WP03's differential test.

## WP02: Positioning for `Set` queries, and docs

- **Prompt:** [tasks/WP02-set-positioning-docs.md](tasks/WP02-set-positioning-docs.md)
- **Priority:** P1. **Requirements:** FR-002, FR-003, FR-004, C-003, C-005, SC-003.
- **Goal:** `Set` `Between`, `After`, `AfterN` and `Contains` position the rule iterator when the rule is eligible and S1 holds (research R-8). Users get the docs and the changelog note.
- **Independent test:** the T007 regressions pass, the tie case fails without S1, and comparator 12 passes in strict mode.

Subtasks:

T007 `Set` regressions (WP02)
T008 `Set.iteratorAt` and the S1 scan (WP02)
T009 Docs and CHANGELOG (WP02)
T010 WP02 gates (WP02)

**Dependencies:** WP01.

## WP03: Differential, fuzz and benchmark evidence

- **Prompt:** [tasks/WP03-evidence.md](tasks/WP03-evidence.md)
- **Priority:** P1. **Requirements:** NFR-001, NFR-002, NFR-003, SC-001, SC-002.
- **Goal:** prove FR-003 broadly, and measure the speedups and the absence of regressions.
- **Independent test:** the differential test and the fuzz target report zero differences, and each detects the recorded mutations. The benchstat numbers meet NFR-001 and NFR-002.

Subtasks:

T011 Differential test (WP03)
T012 Fuzz target (WP03)
T013 Benchmarks (WP03)
T014 Recorded evidence (WP03)

**Dependencies:** WP02. No library code changes in this WP.

## MVP

WP01 alone delivers the speedup for plain rules. WP02 extends it to sets, and WP03 is the evidence for release.
