---
work_package_id: WP02
title: Positioning for Set queries, and docs
dependencies:
- WP01
requirement_refs:
- FR-002
- FR-003
- FR-004
- C-003
- C-005
- SC-003
planning_base_branch: feat/between-near-window
merge_target_branch: feat/between-near-window
branch_strategy: Planning artifacts for this mission were generated on feat/between-near-window. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/between-near-window unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-between-near-window-01MA5EM3
base_commit: 962467d97c0b77459672f31556ad8eb617b5ebd5
created_at: '2026-12-18T23:09:56.115305+00:00'
subtasks:
- T007
- T008
- T009
- T010
phase: Phase 2 - Sets and docs
history:
- at: '2026-12-18T23:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: rruleset.go
create_intent:
- near_set_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- rruleset.go
- near_set_test.go
- docs/design.md
- docs/limitations.md
- CHANGELOG.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP02 – Positioning for Set queries, and docs

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read `AGENTS.md`, `docs/runbooks/changelog-flow.md`, and this mission's `spec.md`, `plan.md` and `research.md`. In research.md the key parts are "Sets: the tie hazard and condition S1", R-2 and R-8: S1 is a scan with no probes. R-6 and R-7 are superseded history.

---

## Objective

`Set.Between`, `After`, `AfterN` and `Contains` use WP01's positioned rule iterator when the rule is eligible at x **and** S1 holds: no RDATE at or after x has a `Location()` other than the rule's (pointer comparison). Otherwise they use today's full walk. Results are identical to the full walk's. Document the change.

## Branch Strategy

- **Planning branch:** `kitty/mission-between-near-window-01MA5EM3` → `feat/between-near-window`.
- **Where you work:** the lane worktree from `lanes.json`.
- **Command:** `spec-kitty agent action implement WP02 --agent claude --mission between-near-window-01MA5EM3`

## Subtasks

### T007 `Set` regressions (`near_set_test.go`), first

Use a reference helper over `set.Iterator()`, compared by instant, `Location()` pointer, and zone name and offset, as in WP01. For C-004, each new-behaviour case must fail first: either without S1 (the tie case), or by asserting positioning was used, through WP01's hook.

Cases:
1. **Tie across locations:** MONTHLY BYMONTHDAY=15 at 09:00 in America/New_York from 2020; an RDATE at 2026-06-15T13:00Z in UTC; x = 2026-06-14. The full walk returns 09:00 EDT. It fails without the S1 scan.
2. **Parsed future `RDATE;TZID=America/New_York`** in a New York set: falls back, with results equal to the full walk's.
3. **Codex's sparse rule:** UTC DAILY `BYMONTH=2;BYMONTHDAY=30` from 2000, UNTIL 9999-12-31, x 2001-01-01, eight RDATEs during 2002 in another location. It falls back. Record the time: no slower than v1.13.0 by more than 10%.
4. **DATE EXDATE ties:** a DATE EXDATE on a day where an RDATE in the rule's location ties with a rule occurrence.
5. **Pre-x history:** an RDATE before x equal to a rule occurrence, and an RDATE in another location before x.
6. **EXDATE** before x and at x.
7. **PERIOD RDATEs** parsed from text, after x, in the rule's location (UTC set) and in another one.
8. **Positioned set:** UTC DAILY plus UTC RDATEs after x. Positioning is used and results are equal.
9. **Fractional-second x** in both `inc` modes for all four `Set` methods.

### T008 `Set.iteratorAt` and S1

- `iterator(sig)` stays as it is and calls `iteratorAt(sig, nil)`.
- `iteratorAt(sig, near)`:
  - When `sig == nil` and `near != nil`, establish the rule's eligibility first, using WP01's `position` result.
  - Only then run S1: a linear scan of the sorted RDATE list from x. Any RDATE at or after x whose `Location()` pointer differs from the rule's DTSTART location means use the full walk.
  - When both hold, use the positioned rule iterator in the existing merge.
  - The merge, de-duplication and EXDATE logic are unchanged.
- The four `Set` queries pass x: `after` for `Between`, `dt` for the rest. `Set` with no RRULE keeps today's path.
- Add invariant 5 (Set ties follow S1) to the `rIterator` doc or the `Set.iteratorAt` doc. This is a recorded out-of-map edit if it lands in `rrule.go`; prefer `rruleset.go`.

### T009 Docs and CHANGELOG

- **`docs/design.md`:** a "Positioned queries" section covering:
  - the rule (R-1), in prose;
  - why results are identical (a summary of the Lemmas);
  - the fallbacks: COUNT, ineligible locations, Go < 1.19 for zoned rules, and S1;
  - the five invariants.
- **`docs/limitations.md`:** query cost depends on the window, except for:
  - COUNT rules;
  - zoned rules built with Go < 1.19;
  - sets with an RDATE at or after the query in another location, which includes a parsed `RDATE;TZID=`;
  - zones whose offset floor can't be found exactly.

  In each of these cases, cost grows with the distance from DTSTART, as in v1.13.0.
- **CHANGELOG** under Unreleased: a **Changed** or **Performance** entry. Follow the existing section conventions in CHANGELOG.md and `tools/changelog`. Name #41, say what speeds up, by how much at 20 years (from WP03's measured numbers; WP03 may refine the figure), and the fallbacks in one sentence. Name no downstream vendor (C-005). Run `go run ./tools/changelog check`.

### T010 WP02 gates

- `go test ./...`, `-race`, `vet` and `gofmt`.
- Comparator 12 in strict mode against v1.13.0: exactly the 7 listed v1.14.0 differences, and established mode passes (C-003; commands in quickstart.md).
- Go 1.16.15 build and vet, and `GOARCH=386 go test .`.

## Definition of Done

- T007 passes, with its red runs recorded.
- The comparator passes in both modes.
- The docs and changelog are current, and the changelog check passes.
- Library changes are limited to `rruleset.go`.

## Reviewer guidance

- Confirm that S1 runs only after eligibility is established, and that it never creates an iterator.
- Confirm that the merge and EXDATE code are byte-identical apart from the positioned rule iterator.
- Read the docs as a user would, and check that the limitations list every fallback.
