---
work_package_id: WP04
title: RFC rules - DATE-start time parts and the leap second
dependencies: []
requirement_refs:
- FR-012
- FR-013
- FR-014
- C-002
- NFR-003
planning_base_branch: feat/calendar-text-interop
merge_target_branch: feat/calendar-text-interop
branch_strategy: Planning artifacts for this mission were generated on feat/calendar-text-interop. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/calendar-text-interop unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-calendar-text-interop-01M9KNSV
base_commit: 47f28cc9e2735cbf861a1eb8c9fd6d30807b3305
created_at: '2026-12-12T03:29:54.618269+00:00'
subtasks:
- T020
- T021
- T022
- T023
- T024
phase: Phase 1 - RFC rules
history:
- at: '2026-12-12T02:28:57Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: rrule.go
create_intent:
- str_rfcrules_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- rrule.go
- str_rfcrules_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP04 – RFC rules: DATE-start time parts and the leap second

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md` (story 4, FR-012 to FR-014), `plan.md` (D-4), `research.md` (R-8, R-9),
  `data-model.md` (RRule) and the post-plan reviews (review 1 findings 3, 7, 8; review 2 finding 3).

---

## ⚠️ IMPORTANT: Review Feedback

- **Has review feedback?** Check the `review_ref` field in the event log
  (`spec-kitty agent tasks status`).
- **Address all feedback** before the work is complete; feedback items are the TODO list.
- **Report progress** with `spec-kitty agent tasks add-history WP04 --note "..."`.

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status
event log.]*

---

## Objectives & Success Criteria

- **FR-012, FR-013 (D17 (b), D19 (a), D23):** when the options' parsed start is DATE, BYHOUR,
  BYMINUTE and BYSECOND are ignored at evaluation in both modes. Parsing, `ROption`, range checks
  and `String()` are unchanged: the parts are kept and written back.
- **"Ignored" means evaluated as if absent** (R-8): DAILY and coarser give the dates at midnight in
  the set's location; HOURLY, MINUTELY and SECONDLY give what the same rule without the parts gives
  today; a BYSETPOS whose only companion was a time part selects from the remaining set.
- **FR-014 (D18):** `NewRRule` accepts BYSECOND=60 (so Lenient does too); 60 never builds a time; a
  rule whose BYSECOND, after the R-8 step, is non-empty and only 60 has no occurrences, and its
  iterator ends at once. `OrigOptions` keeps 60. Error text for 61 and above stays
  `bysecond must be between 0 and 59`.
- **Precedence (R-9, review 2 finding 3):** the R-8 step comes first, so a DATE start with
  `BYSECOND=60` gives the dates.
- **Unchanged:** every other rule is byte-identical to v1.11.1.

## Context & Constraints

- `buildRRule` (rrule.go) already de-duplicates `Byhour`, `Byminute` and `Bysecond` on its copy
  `arg` and keeps `r.OrigOptions = arg` taken before; work only on the evaluation copy.
- `arg.parsedStart()` returns the parse metadata when valid; `timeFormDate` marks a DATE start. The
  metadata reaches the rule on every path: inline DTSTART, a DTSTART line, and a set's shared start
  (`Set.RRule` and `RRule.dtStart`). A public `Set.DTStart(t)` replaces it with nil, which restores
  the parts' effect (that is v1.9.0's design and stays).
- `validateBounds` → `validateRanges(arg, 59)`; the strict text parser already calls
  `validateRanges(result, 60)` in `str.go`. Change `validateBounds` to 60; the message stays.
- The v1.8.3 reachability guard for unreachable sub-daily BY sets must not see a 60-only rule:
  return before generation.
- No `str.go` change is expected. If one is needed, record it as an out-of-map edit.

## Branch Strategy

- **Branches.** Planning branch `kitty/mission-calendar-text-interop-01M9KNSV`; final merge target
  `feat/calendar-text-interop`.
- **Worktree.** WP04 has no dependencies and may get its own lane. Implement with
  `spec-kitty agent action implement WP04 --agent claude --mission calendar-text-interop-01M9KNSV`.
- **Commits.** Conventional Commits ending with
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Scoped `git add`, no closing keywords,
  no private material or absolute home paths.

## Subtasks & Detailed Guidance

### Subtask T020 – Red tests

New file `str_rfcrules_test.go`, both modes unless stated:
- **Story 4, scenarios 1 to 4** exactly.
- **DATE start + time parts**, with DTSTART inline (`DTSTART=` part), on its own line, and shared
  by a set: DAILY, WEEKLY, MONTHLY, YEARLY (dates at midnight); HOURLY, MINUTELY, SECONDLY (same as
  the rule without the parts, e.g. HOURLY gives 00:00 then 01:00); `FREQ=DAILY;BYSETPOS=1;BYHOUR=9`
  (selects from the dates); combinations of the three parts.
- **Unchanged surfaces:** `String()` and `ROption` keep the parts; strict parse → print → strict
  parse succeeds; `Parser{Lenient: true}.ROption` with a DATE start and `BYHOUR=25` is still
  accepted, and `NewRRule` on it still fails with today's text.
- **Leap second:** `BYSECOND=60` for every frequency, with COUNT, with UNTIL and with neither (ends
  at once, no hang); `BYSECOND=0,60` equals `BYSECOND=0`; `NewRRule(ROption{Bysecond: []int{60}})`
  succeeds and is empty; `BYSECOND=61` fails with the existing text; `String()` keeps 60.
- **Precedence:** `DTSTART;VALUE=DATE:20260101` with `FREQ=DAILY;COUNT=2;BYSECOND=60` gives the two
  dates.
- **Controls:** a DATE-TIME start with `BYHOUR=9` keeps 09:00 occurrences.

Run against v1.11.1 for the red evidence.

### Subtask T021 – Ignoring time parts

In `buildRRule`, after copying `OrigOptions` and before any use of `arg.Byhour`, `arg.Byminute` or
`arg.Bysecond`: if `p := arg.parsedStart(); p != nil && p.form == timeFormDate`, set the three
evaluation fields to nil. Everything downstream (the defaults from DTSTART, BYSETPOS handling) then
behaves as for a rule without them. Keep a short comment citing RFC 5545 §3.3.10 "MUST be ignored".

### Subtask T022 – Leap second

- `validateBounds`: allow 60 (`validateRanges(arg, 60)`); the strict parser path is unchanged.
- In `buildRRule`, after T021: drop 60 from the evaluation copy of BYSECOND. If the copy was
  non-empty and is now empty, set a new unexported `empty bool` on the `RRule`.
- Every iterator entry point (`Iterator`, and through it `All`, `Between`, `Before`, `After`, and
  the `Set` iterator) returns no occurrences at once when `empty` is set.
- Keep `OrigOptions.Bysecond` as given.

### Subtask T023 – Lifecycle

Tests (in `str_rfcrules_test.go`) and code checks that the T021/T022 state is recomputed wherever
the rule is rebuilt:
- `Set.RRule` propagating a set's DATE start into a rule without its own DTSTART;
- `RRule.DTStart` and the internal `dtStart`; a public `Set.DTStart` restoring BYHOUR's effect;
- an `ROption` copied from a parsed rule (keeps metadata) and one built in code (no metadata: parts
  apply);
- UNTIL rebuilds (`RRule.Until`).

If any rebuild path skips `buildRRule`, route it through it rather than duplicating the logic.

### Subtask T024 – Gates and evidence

`go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .`, and the existing
reachability and fuzz targets for 10 s each; red/green outputs for `evidence/wp04/` with `<goroot>`
substitution.

## Definition of Done

T020 to T024 complete; red on v1.11.1, green now; `String()` and `ROption` unchanged for these
rules; no hang on any 60-only rule; gates clean.

## Risks & Mitigations

- **Hang on a 60-only rule:** the `empty` flag ends before generation; a test with no COUNT or
  UNTIL.
- **Stale state after rebuild:** T023.

## Review Guidance

The reviewer checks:
- the time parts are cleared only on the evaluation copy and only for a DATE parsed start;
- 60 never reaches `time.Date`;
- R-8 precedes R-9;
- every rebuild path recomputes both;
- error texts unchanged.

## Progress & Status

`spec-kitty agent tasks mark-status T020 … --status done`; `spec-kitty agent tasks add-history WP04 --note "..."`.
