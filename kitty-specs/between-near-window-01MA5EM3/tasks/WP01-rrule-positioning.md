---
work_package_id: WP01
title: Positioning for RRule queries
dependencies: []
requirement_refs:
- FR-001
- FR-003
- FR-004
- FR-005
- C-001
- C-002
- C-004
planning_base_branch: feat/between-near-window
merge_target_branch: feat/between-near-window
branch_strategy: Planning artifacts for this mission were generated on feat/between-near-window. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/between-near-window unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-between-near-window-01MA5EM3
base_commit: b5804a386a62ea214babff761c439d42750ca819
created_at: '2026-12-18T22:44:16.018981+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
phase: Phase 1 - Core
history:
- at: '2026-12-18T23:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: near.go
create_intent:
- near.go
- near_zone.go
- near_zone_legacy.go
- near_regress_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- near.go
- near_zone.go
- near_zone_legacy.go
- near_regress_test.go
- rrule.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP01 – Positioning for RRule queries

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read `AGENTS.md`, and this mission's `spec.md`, `plan.md` and `research.md` in full. The research holds the authoritative rule (R-1, "Eligibility and margin rule"), the proof (Lemmas 1 to 3 and the Theorem), the zero-end rule (R-6) and the Go-version split (R-3). Also read `data-model.md` (E-1, E-2).

---

## Objective

`RRule.Between`, `After`, `AfterN` and `Contains` start their iterator at period k of the rule's INTERVAL grid, as research R-1 defines it, when conditions E1 to E6 hold. Otherwise they walk from DTSTART exactly as v1.13.0 does. Every result must be identical to the full walk's: the same values, order and `Location()` pointers.

## Branch Strategy

- **Planning branch:** `kitty/mission-between-near-window-01MA5EM3`, which targets `feat/between-near-window`. Merge target: `feat/between-near-window`.
- **Where you work:** the lane worktree from `lanes.json`.
- **Command:** `spec-kitty agent action implement WP01 --agent claude --mission between-near-window-01MA5EM3`

## Ground rules

- Implement on current source. The research prototype predates #60 and is not in the repository. Use research.md's rule and proof; don't reconstruct the prototype's files.
- No exported identifier (C-001). Go 1.16 must build (C-002): any use of `Time.ZoneBounds` goes behind `//go:build go1.19` with a `// +build go1.19` line, and a `!go1.19` twin.
- Don't change the generation code: `prepare`, `expand`, `advance`, `emit`, `offer`, `release`, `pastUntil`, `frontier`. `Iterator`, `IteratorContext`, `All`, `Count` and `Before` must keep their exact behaviour (FR-005).
- EXRULE stays unevaluated.

## Subtasks

### T001 `RRule` regressions (`near_regress_test.go`), first

Write a reference helper that answers each query from `r.Iterator()` with the existing `between`, `after`, `afterN` and `isOccurrence` helpers in `util.go`. Then write a table test that compares each public method with it: by instant, `Location()` pointer, and zone name and offset.

Add an unexported test hook in `near.go`, for example a package variable read by `position`, which a test can use to:
- **(a)** force the old fixed 3-day margin;
- **(b)** treat a zero segment end as unbounded;
- **(c)** report whether positioning was used.

The red evidence (C-004) is that each case fails under the relevant hook variant, or, for cases that assert positioning was used, on the code before T003. Record the failing output in the WP review.

Cases:
1. **Codex's counterexample:** `time.FixedZone("minus120h", -120*3600)`, DTSTART 2020-01-01T00:00 local, DAILY, UNTIL 2020-02-01T00:00Z, x = 2020-01-20T00:00Z. The full walk gives: `Contains` true; `After(x, true)` 2020-01-20Z; `After(x, false)` 2020-01-21Z; `Between(x, x+24h, true)` those two values. It fails under hook (a).
2. **Zero-end custom zone (R-6):** build a location with `time.LoadLocationFromTZData` from TZif bytes written in the test: offset 0 before 0001-01-01T00:00:00Z, and −120 h from then on. DAILY from 0000-01-01, UNTIL 0001-02-01Z, x = 0001-01-20Z. Results equal the full walk's, and the query falls back. It fails under hook (b).
3. **COUNT:** `FREQ=DAILY;COUNT=10000`, `After` near the end. It falls back and equals v1.13.0.
4. **Around DTSTART:** x equal to DTSTART, before it, and one period after it, where k would be 0. All fall back.
5. **Year 9999:** x beyond 9999-12-31, and UNTIL beyond x.
6. **Large INTERVAL:** `INTERVAL` = max int for YEARLY, MONTHLY, WEEKLY, DAILY and SECONDLY. No overflow, and results equal the full walk's.
7. **Years:** year-0 and negative-year DTSTARTs for every FREQ. Leave out BYEASTER (#61).
8. **WEEKLY under each WKST,** with INTERVAL 2 and 3.
9. **Off-list sub-daily clock:** HOURLY with a DTSTART hour outside BYHOUR, and MINUTELY with an unreachable BYMINUTE combined with UNTIL.
10. **Skipped days:** Apia (Pacific/Apia) DAILY and HOURLY across 2011-12-30, and Kwajalein across 1993-08-21, with x within 2 days of the skip.
11. **Parsed gap DTSTART:** `DTSTART;TZID=America/New_York:20200308T023000`, DAILY, x years later and within a day of a later transition.
12. **W boundaries:** a transition exactly at W's lower and upper endpoints, using a test TZif zone; a DTSTART before 1900 in a zone with LMT (first-zone lookup); and a zone with more segments than the cap, which falls back.
13. **Sub-daily near MAXYEAR:** SECONDLY with INTERVAL=86401, BYHOUR=23, BYMINUTE=59, BYSECOND=59, from 2000, x in 2001 (R-8 example). Equal results; record the time taken.
14. **`AfterN`** with n ≤ 0, and **fractional-second x** (x + 500 ms) for all four methods in both `inc` modes.

Use `t.Skip` only when a tzdata zone cannot load.

### T002 `offsetFloor`

- **`near_zone.go`** (go1.19): `offsetFloor(loc *time.Location, lo, hi int64) (min int, ok bool)`.
  - Start at `time.Unix(lo, 0).In(loc)` and take its `Zone()` offset.
  - Then follow `ZoneBounds()` ends until a segment ends after `hi` or has no end.
  - **Zero end:** a zero end means "no end" only when the current scan instant is at or after Go's zero instant (`time.Time{}`, 0001-01-01T00:00:00Z). Before it, return `ok=false` (R-6).
  - **Malformed segment:** an end that is not after the scan instant returns `ok=false`.
  - **Cap:** 16,384 segments, then `ok=false`.
  - **Shortcut:** `time.UTC` returns 0 at once.
- **`near_zone_legacy.go`** (`!go1.19`): `time.UTC` returns `(0, true)`; anything else returns `ok=false`.

### T003 `position`, `iteratorNear`, `initIteratorAt`

- In `rrule.go`, `initIterator` becomes `initIteratorAt(iterator, nil)` with unchanged behaviour. With a non-nil x, `initIteratorAt` calls `position(x)` after setting the DTSTART cursor and before the first `rebuild` and timeset fill, so the year tables are built once.
- In `near.go`, `position` implements E1 to E6 exactly as the research table gives them:
  - **E1:** `count == 0`.
  - **E2:** an empty rule is handled before positioning.
  - **E3:** `dtstart.Before(x)`. This is an early exit, already implied by E6; say so in a comment.
  - **E4:** `offsetFloor` over W = `[Jan 1 of the anchor year − 2 days, x + 2 days]`.
  - **E5:** T = x − max(0, −minOffset) is in a year ≤ 9999.
  - **E6:** k ≥ 1 from the closed-form index per FREQ, rounded down to a multiple of INTERVAL.
- The arithmetic must be overflow-safe: int64, divide before multiplying, and WEEKLY checks `I ≤ days/7`. Use a `floorDiv` helper for negative values.
- **Cursor:** set it to period k (year, month, day, clock and weekday) exactly as `advance` would reach it. A sub-daily clock outside the BY lists gives an empty timeset, as `initIterator` already does for DTSTART.
- `iteratorNear(x)` returns a `Next` over the positioned iterator, or `r.Iterator()` when it is not eligible.

### T004 Wire the four queries

`Between` passes `after`, and `After`, `AfterN` and `Contains` pass `dt`, to `iteratorNear`, keeping the existing helpers and their comparison semantics. `AfterN` with n ≤ 0 returns before positioning, as today. No other method changes.

### T005 Invariant docs

Add a doc comment on `rIterator` with research invariants 1 to 4:
1. Cross-period state is only `count`, `pending`, `last` and `finished`; everything else is a function of the cursor.
2. `position`'s grid must match `advance` for every FREQ.
3. Every candidate instant is a civil time minus an offset sampled in the profile window `[midnight − 1 day, midnight + 2 days]`, and W must cover it.
4. COUNT rules are never positioned.

Point to `docs/design.md`, which WP02 writes. Invariant 5 belongs to WP02.

### T006 WP01 gates

- `go test ./...`, `go test -race ./...`, `go vet ./...` and `gofmt -l .`.
- `go test -run=^$ -fuzz=FuzzIterate -fuzztime=60s` (charter RRULE-002).
- Go 1.16.15 `go build ./... && go vet ./...`, plus the test suite if the session allows it. Record which.
- `GOARCH=386 go test .`
- Record each red run (T001 hooks) in the review notes.

## Definition of Done

- T001 passes. Each case's red run is recorded.
- Only `near*.go` and `rrule.go` change. Within `rrule.go`, the changes are limited to `initIterator`/`initIteratorAt`, the four query methods and the doc comment.
- All T006 gates pass.

## Reviewer guidance

- Check `position`'s grid against `advance` for every FREQ, including WEEKLY with WKST and INTERVAL > 1.
- Check the zero-end rule and the segment cap in `offsetFloor`.
- Check that the hooks are unexported and test-only in effect: the default path reads them as no-ops.
- Check that no generation function changed: diff `rrule.go` outside the touched functions.
