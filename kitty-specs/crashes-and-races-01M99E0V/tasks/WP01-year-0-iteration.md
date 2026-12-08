---
work_package_id: WP01
title: Year-0 iteration
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-007
- NFR-001
- NFR-003
- SC-001
- SC-004
planning_base_branch: fix/crashes-and-races
merge_target_branch: fix/crashes-and-races
branch_strategy: Planning artifacts for this mission were generated on fix/crashes-and-races. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/crashes-and-races unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
- T008
phase: Phase 1 - Year 0
history:
- at: '2026-12-07T23:55:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: rrule.go
create_intent:
- rrule_year0_test.go
- docs/repro/10-crashes-and-races/main.go
- docs/repro/10-crashes-and-races/README.md
- docs/repro/10-crashes-and-races/corpus-year0.json
- docs/repro/10-crashes-and-races/overrides.json
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- rrule.go
- rrule_year0_test.go
- rrule_fuzz_test.go
- docs/limitations.md
- docs/repro/10-crashes-and-races/**
- CHANGELOG.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP01 – Year-0 iteration

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md`, `plan.md`, `research.md`, `data-model.md` and `quickstart.md`;
- `reviews/post-plan-review-1.md` and the brief `docs/issues/10-crashes-and-races.md`.

---

## ⚠️ IMPORTANT: Review Feedback

- **Has review feedback?** Check the `review_ref` field in the event log
  (`spec-kitty agent tasks status`).
- **Address all feedback** before the work is complete; feedback items are the TODO list.
- **Report progress** with `spec-kitty agent tasks add-history WP01 --note "..."`.

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status
event log.]*

---

## Objectives & Success Criteria

- **FR-001 / SC-001:** no rule with a year-0 DTSTART panics, for any FREQ or BY-part combination the
  parser accepts.
- **FR-002:** occurrences start at the year-0 DTSTART, and YEARLY includes year 0. They equal the
  year-2000 reference moved back 2000 years, within the scope set by the spec's clarifications.
  BYEASTER matches hand-computed dates.
- **Zero instant (FR-002, R-8):** a series crossing 0001-01-01T00:00:00Z yields no duplicate, through
  either the RRule path or the Set path.
- **NFR-001 / SC-004:** the golden comparison against v1.11.0 passes: 0 unexplained differences, and
  every sensitivity check is detected.
- **NFR-003:** test, race, vet and gofmt are clean, and the tests pass on Go 1.16.15.
- **FR-007 (#27 part):** a consumer-facing changelog entry.

## Context & Constraints

- **Cause (R-1).** `iterInfo.rebuild` runs its year branch only when `year != info.lastyear`, and
  `newIterator` builds `iterInfo{rrule: r}`, so `lastyear` starts at 0. The month branch is
  unaffected.
- **No exported changes (C-001).** Go 1.16 stays the minimum (`go.mod`), and nothing may be added
  that needs a newer Go: no generics, and no `slices` or `maps` packages.
- **Unchanged elsewhere (RRULE-001).** Behaviour for every year other than 0 must stay
  byte-identical.

## Branch Strategy

- **Branches.** The planning branch and the final merge target are both `fix/crashes-and-races`.
- **Worktree.** Execution worktrees are allocated per computed lane from `lanes.json`. Implement with
  `spec-kitty agent action implement WP01 --agent claude --mission crashes-and-races-01M99E0V`.
- **Commits.** Conventional Commits ending with
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Scoped `git add`, no closing keywords,
  and no private material or absolute home paths (the repo is public).

## Subtasks & Detailed Guidance

### Subtask T001 – Red tests for year 0

New file `rrule_year0_test.go` (package `rrule`):

- **Exact dates for DTSTART `00000101T000000Z` and `COUNT=3`:**

  | FREQ | Expected |
  |---|---|
  | MONTHLY | 0000-01-01, 0000-02-01, 0000-03-01 |
  | WEEKLY | 0000-01-01, 0000-01-08, 0000-01-15 (0000-01-01 is a Saturday, as 2000-01-01 is) |
  | YEARLY | 0000-01-01, 0001-01-01, 0002-01-01 |
  | DAILY | 0000-01-01, 0000-01-02, 0000-01-03 |

- **Built in code.** The same rules built with `NewRRule(ROption{...})` with `Dtstart` in year 0.
- **Into year 1 and later.** For example MONTHLY with `COUNT=15` and YEARLY with `BYMONTH=2;BYMONTHDAY=29`
  (a leap-year rule that should give 0000, 0004 and 0008).
- **Red first.** Run on the unfixed code and record the panic and skip output for the evidence.

### Subtask T002 – The `built` flag

- In `rrule.go`, add `built bool` to `iterInfo`.
- Change the year branch's condition to `!info.built || year != info.lastyear`.
- Set `info.built = true` where `lastyear` is assigned.
- Make no other change to `rebuild`. T001 must turn green.

### Subtask T003 – Zero-instant sentinels (R-8)

- **`rIterator`:** replace `!iterator.last.IsZero() && !res.After(iterator.last)` with a `haveLast`
  field set where `last` is assigned.
- **`Set.Iterator`** (`rruleset.go`, out-of-map edit; record it as "R-8 deduplication sentinel,
  plan D-1a"): replace `lastdt.IsZero() ||` with a local `haveLast` flag set where `lastdt` is
  assigned.
- **Red tests:**
  - `DTSTART:00001231T000000Z` with `FREQ=DAILY;COUNT=3` and `RDATE:00010101T000000Z` gives exactly
    0000-12-31, 0001-01-01, 0001-01-02.
  - A matching EXDATE at the zero instant removes that occurrence.
  - An RRule whose occurrence falls exactly on the zero instant is followed by the correct next one.

### Subtask T004 – Year-2000 reference comparison

- A table of rule bodies, each tried with every FREQ from YEARLY to SECONDLY where valid. It
  includes BYMONTH, BYMONTHDAY with negatives, BYYEARDAY with negatives, BYWEEKNO with WKST,
  numbered BYDAY, BYSETPOS, BYHOUR/BYMINUTE/BYSECOND, INTERVAL, and COUNT/UNTIL.
- For each rule, run it in UTC from `0000-01-01T00:00:00Z` and from `2000-01-01T00:00:00Z`, plus a
  few mid-year starts. Translate an explicit UNTIL by +2000 years for the reference.
- Take the first 64 occurrences, or all of them if the rule ends sooner. Moving each reference
  occurrence back 2000 years (`AddDate(-2000, 0, 0)`) must equal the year-0 result exactly,
  including the count.
- Exclude any UNTIL or DTSTART at 0001-01-01T00:00:00Z (R-7).
- Assert that the year-0 side is non-empty for every row.
- **BYEASTER:** hand-compute Gregorian Easter for years 0 to 3 (Anonymous Gregorian algorithm) and
  check `FREQ=YEARLY;BYEASTER=0` and `BYEASTER=-2` from year 0. Write the computation out in a test
  comment, and do not call the library's Easter function.
- **Horizon:** a separate test that a year-0 rule without COUNT or UNTIL and a year-2000 rule both
  stop at the library's existing year-9999 bound, without hanging. Use a large INTERVAL to keep it
  fast.

### Subtask T005 – Fuzz [P]

- In `rrule_fuzz_test.go`, let the existing iterator fuzz target pick a year-0 DTSTART for some of its
  inputs. Bound the iteration as the target already does.
- Add a property: for UTC rules without BYEASTER, the year-0 result equals the year-2000 reference
  moved back (first 16 occurrences).
- Add seeds for the T001 rows.
- Run for 60 seconds, with 0 failures.

### Subtask T006 – Golden harness [P]

Build `docs/repro/10-crashes-and-races/` (plan, "Golden comparison").

- **`main.go`** (`//go:build ignore`) is a comparator. It builds the 09 driver unchanged
  (`docs/repro/09-parser-conformance/driver/main.go` plus `parse_default.go`, then plus
  `parse_lenient.go`) against two trees:
  - the v1.11.0 module source (`go mod download github.com/kentonium3/rrule-go@v1.11.0` copied
    to a scratch directory, with the `go.mod` module path as is);
  - the candidate tree.
  It runs both builds over `docs/repro/05-07-backlog/golden/` corpora `dst` and `forms`, plus
  `docs/repro/08-dst-gap/corpus-gap.json`, `docs/repro/09-parser-conformance/corpus-conformance.json`
  and the new `corpus-year0.json`.
- **Pass rule:** rows must be identical in both modes. The exceptions are rows listed in
  `overrides.json`, which have field-level expectations:
  - parse success, `string` and `nonconforming` are unchanged;
  - `error` may disappear only where v1.11.0 recorded a panic or error on that row;
  - the occurrences and `exhausted` equal the row's `expected` list, which is written by hand from
    the T004 reference, not copied from candidate output.
- **`corpus-year0.json`:** the brief's four rows, the T003 crossing rows, and year-1, year-4,
  year-400 and year-399-to-400 controls (expected identical).
- **Sensitivity checks:** doctor the candidate output, and each case must be detected:
  - a changed occurrence;
  - a changed `String()`;
  - a flipped accept or reject;
  - an unlisted year-0 difference;
  - an overridden row with a changed `string` or `nonconforming`.
  Exit non-zero if any doctoring goes undetected.
- **The driver panics on v1.11.0 for the MONTHLY and WEEKLY rows.** Check whether it records a panic
  as an error or crashes. If it crashes, the comparator runs each corpus row in its own subprocess,
  as the 05-07 harness does, and records the crash as the baseline value. Do not modify the 09
  driver (R-5).
- **`README.md`:** purpose, the exact commands with no absolute paths, the rules, and how to add a
  row.

### Subtask T007 – Docs and changelog [P]

- **`docs/limitations.md`:** Go's zero instant (0001-01-01T00:00:00Z UTC), given as UNTIL or as a
  set's DTSTART, is read as unset (R-7).
- **`CHANGELOG.md`, Unreleased, Fixed:** iterating a rule whose DTSTART is in year 0 no longer
  panics (MONTHLY, WEEKLY). YEARLY now includes year 0, where it used to skip it. Link #27. Run
  `go run ./tools/changelog check`.

### Subtask T008 – Gates and evidence

- Run `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` and a Go 1.16.15 run.
- Save the red and green outputs, the fuzz run, and the comparator and sensitivity output for the
  orchestrator to place under the mission's `evidence/wp01/`, with toolchain paths replaced by
  `<goroot>`.

## Definition of Done

All T001 to T008 are complete; every new test was red on v1.11.0 and is now green; the gates are
clean; and the evidence is saved.

## Risks & Mitigations

- **A vacuous reference comparison:** the non-empty assertion, plus a red run on v1.11.0.
- **A harness that cannot detect a difference:** the sensitivity checks.

## Review Guidance

The reviewer checks:
- the fix is the minimal flag;
- the `haveLast` changes leave every non-zero-instant occurrence alone;
- the reference comparison is real (correct translation, non-empty, BYEASTER independent);
- the overrides' expected values were written independently of candidate output;
- the out-of-map edit to `rruleset.go` is limited to the deduplication sentinel;
- there are no absolute paths and no private material.

## Progress & Status

`spec-kitty agent tasks mark-status T001 … --status done`; `spec-kitty agent tasks add-history WP01 --note "..."`.
