---
work_package_id: WP01
title: RDATE and EXDATE times in a gap or fold resolve as DTSTART does
dependencies: []
requirement_refs:
- FR-009
- FR-007
- C-002
- C-003
- C-005
planning_base_branch: feat/rdate-period
merge_target_branch: feat/rdate-period
branch_strategy: Planning artifacts for this mission were generated on feat/rdate-period. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/rdate-period unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-rdate-period-01MA556B
base_commit: 5ffbec6be8d1136f9471eac6875f9038ffe188b2
created_at: '2026-12-18T18:35:41.761929+00:00'
subtasks:
- T001
- T002
- T003
- T004
phase: Phase 1 - Resolution
history:
- at: '2026-12-18T20:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: str.go
create_intent:
- rdate_transition_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- str.go
- parser.go
- rdate_transition_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP01 – RDATE and EXDATE times in a gap or fold resolve as DTSTART does

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` (hard rules 3, 5 and 7) and `.kittify/charter/charter.md`;
- this mission's `spec.md` (FR-007, FR-009), `plan.md` (IC-00, Review record), and `research.md` (R-5);
- the brief `docs/issues/21-rdate-period.md`, and public issue kentonium3/rrule-go#58.

---

## Objective

RFC 5545 §3.3.5, corrected by Erratum 4271, gives two rules for a DATE-TIME read in a zone:

- **Gap:** a nonexistent local time uses the UTC offset in force before the gap.
- **Fold:** a repeated local time is its first occurrence.

DTSTART follows both rules through `civilFields.explicit` in `civil_time.go`. RDATE, EXDATE, `StrToDates` and `StrToDatesInLoc` values don't, because `strToTimeInLoc` uses `time.ParseInLocation`. Make those DATE-TIME values resolve the way DTSTART does. Change nothing else.

Reproduced on v1.13.0 with Go 1.27 (research R-5):

| Zone and local time | Expected (DTSTART) | v1.13.0 RDATE |
|---|---|---|
| America/New_York 20260308T023000 (gap) | 07:30Z | 06:30Z |
| Europe/Berlin 20261025T023000 (fold) | 00:30Z | 01:30Z |
| Australia/Lord_Howe 20260405T014500 (30-minute fold) | 14:45Z | 15:15Z |
| America/New_York 20261101T013000 (fold) | 05:30Z | 05:30Z (already right, keep it) |

## Branch Strategy

- **Planning branch:** `kitty/mission-rdate-period-01MA556B`, which targets `feat/rdate-period`.
- **Final merge target:** `feat/rdate-period`.
- **Where you work:** the lane worktree that `lanes.json` assigns. Never choose a base branch yourself.
- **Command:** `spec-kitty agent action implement WP01 --agent claude --mission rdate-period-01MA556B`

## Subtasks

### T001 Red tests for gap and fold resolution

**Purpose:** prove the defect before fixing it (C-005).

**Steps:**
1. Create `rdate_transition_test.go` in package `rrule`, with table `TestRDateEXDateTransitions`. Rows cover each zone in the table above, plus:
   - **RDATE with TZID:** `RDATE;TZID=<zone>:<local>` in a set with a UTC DTSTART far from the transition, so DTSTART resolution doesn't mask the RDATE. Assert `GetRDate()[0].UTC()`.
   - **Floating RDATE:** with `DTSTART;TZID=<zone>:<some other day>`, so the floating value inherits the zone. Assert the instant.
   - **EXDATE with TZID:** a DAILY series at that local time whose DST-day occurrence is generated at the expected instant (v1.10.0 behavior). An `EXDATE;TZID=<zone>:<local>` must remove it. On v1.13.0 the occurrence survives.
   - **`StrToDates`:** `StrToDates("TZID=<zone>:<local>")` and `StrToDatesInLoc("<local>", loc)` return the expected instant.
   - **Duplicate:** an RDATE equal to a DTSTART in the gap appears once in `All()`. On v1.13.0 it appears twice.
2. Run each row against both `Parser{}` and `Parser{Lenient: true}`.
3. Run the table on the unchanged code and record the failing output in the WP review notes, as evidence that it is red. The New York fold row passes on both versions; label it a preservation row.

**Validation:** every gap and fold row except New York's fold fails on unchanged code, with the 06:30Z, 01:30Z or 15:15Z values.

### T002 Resolve with `civilFields.explicit`

**Purpose:** the fix, at the root cause.

**Steps:**
1. In `str.go`, find where `parseDates` turns a DATE-TIME string into a `time.Time` (`strToTimeInLoc`). For a **local** DATE-TIME, meaning 15 characters with no `Z`, compute the instant with `civilFromDigits(datestr).explicit(loc)` instead of `time.ParseInLocation`.
2. Keep `strToTimeInLoc`'s syntax validation, so malformed input still fails with the same error. A simple approach: parse as today for validation, then replace the instant for local DATE-TIME values only.
3. **Don't change** UTC values (`Z`), or DATE values (8 characters, midnight via `time.ParseInLocation`, research R-5). The `parsedTime` form metadata (`datesForm`) keeps the same `nominal` digits. `snapshot` becomes the new instant.
4. Check the other callers of `strToTimeInLoc`: UNTIL in rule text, and DTSTART forms. They must not change. DTSTART already resolves through its own path, and UNTIL is out of scope. If you change `strToTimeInLoc` itself rather than `parseDates`, prove those callers are unaffected, or keep the change local to `parseDates`. Local to `parseDates` is preferred.
5. `datesForm` and `dateValueString` must still write the same text for these values. A value read as `TZID=America/New_York:20260308T023000` is written back with its nominal digits `023000` through the existing resolver and floating paths. A value in a loaded zone written by `timeToRFCDatetimeStr` is formatted from the instant, giving `033000`. Pin the expected `String()` line for every T001 row. A gap value in a loaded zone is written from its corrected instant: New York `20260308T023000` becomes `TZID=America/New_York:20260308T033000`, which re-parses to the same instant. A fold value keeps its digits. If the code shows otherwise, stop and report it; don't loosen the assertion. These lines are differences FR-007 allows.

**Files:** `str.go`. If you add a small helper, it can stay there.

### T003 Preservation tests

**Purpose:** FR-007 outside transitions.

**Add rows that pass on both versions:**
- the same zones at times one hour away from the transition;
- UTC values on the transition days;
- DATE values in a zone with a midnight transition. `America/Santiago` 2026-09-06 is a midnight gap: a DATE RDATE `20260906` read in that zone keeps its v1.13.0 instant, 03:00Z per research R-5. Verify the exact expected value by running v1.13.0, and pin it.
- `StrToDates` with DATE values.

Pair each with the T001 positive control on the same zone.

### T004 `Parser.Lenient` comment

**Purpose:** document a correction that applies in both modes (Codex round 3).

In `parser.go`, the `Lenient` field comment lists the RFC rules that apply in both modes as exceptions to "evaluates as v1.10.0 did". Add the #58 correction in the same style:

> RDATE and EXDATE date-times in a daylight-saving gap or fold resolve as RFC 5545 §3.3.5 requires, as DTSTART does.

Keep the comment's existing wording otherwise.

## Definition of Done

- T001 rows are red on v1.13.0 (output recorded) and green after. T003 rows are green on both.
- `go test ./...`, `go test -race ./...`, `go vet ./...` and `gofmt -l .` are clean.
- The Go 1.16.15 run is clean: `GOTOOLCHAIN=local ~/.local/share/mise/installs/go/1.16.15/bin/go test ./...`.
- Changes stay within `str.go`, `parser.go` and the new test file. The comparator rows, CHANGELOG and docs belong to WP03.
- Commits use Conventional Commits with "Refs kentonium3/rrule-go#58". No closing keyword.

## Reviewer guidance

- Confirm that UTC and DATE values take exactly their v1.13.0 path.
- Confirm that UNTIL and DTSTART parsing are untouched.
- Check the written text of corrected values under both rendering paths, resolver and loaded zone.
- Look for any caller of the changed code that isn't RDATE, EXDATE or `StrToDates`.
