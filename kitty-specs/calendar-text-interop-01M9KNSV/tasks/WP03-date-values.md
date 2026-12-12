---
work_package_id: WP03
title: DATE values and DATE EXDATE matching
dependencies:
- WP01
- WP02
requirement_refs:
- FR-008
- FR-009
- FR-010
- FR-011
- C-002
- NFR-003
planning_base_branch: feat/calendar-text-interop
merge_target_branch: feat/calendar-text-interop
branch_strategy: Planning artifacts for this mission were generated on feat/calendar-text-interop. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/calendar-text-interop unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-calendar-text-interop-01M9KNSV
base_commit: 5f9297ea71214b37ff5a0b44c23de2a0aad9771e
created_at: '2026-12-12T03:59:17.759351+00:00'
subtasks:
- T014
- T015
- T016
- T017
- T018
- T019
phase: Phase 3 - DATE values
history:
- at: '2026-12-12T02:28:57Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: rruleset.go
create_intent:
- rruleset_date_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- rruleset.go
- rruleset_date_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP03 – DATE values and DATE EXDATE matching

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md` (story 3, FR-008 to FR-011), `plan.md` (D-3), `research.md` (R-6, R-7,
  R-10a), `data-model.md` (the output table, `Set`) and the post-plan reviews (review 1 findings 1
  and 6, review 2 findings 1 and 2);
- WP01 and WP02's merged code.

---

## ⚠️ IMPORTANT: Review Feedback

- **Has review feedback?** Check the `review_ref` field in the event log
  (`spec-kitty agent tasks status`).
- **Address all feedback** before the work is complete; feedback items are the TODO list.
- **Report progress** with `spec-kitty agent tasks add-history WP03 --note "..."`.

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status
event log.]*

---

## Objectives & Success Criteria

- **FR-009:** RDATE and EXDATE values read as DATE without a TZID print as `RDATE;VALUE=DATE:YYYYMMDD`
  and `EXDATE;VALUE=DATE:YYYYMMDD`.
- **FR-008 (RDATE/EXDATE half):** values whose TZID came from the resolver print the name as read,
  quoted if needed.
- **Everything else prints exactly as today** through `timeToRFCDatetimeStr`, including `TZID=UTC`
  values (written `…Z`), floating values, DATE values given a TZID (midnight in that zone, as
  `TestRDateValueDateStr` pins), and values from the public setters.
- **FR-010 and D25 (b):** a DATE EXDATE (DATE form, `hasTZID` false) excludes every occurrence, from
  the RRULE or an RDATE, whose civil date in its own location equals the EXDATE's date. Other
  EXDATEs match exact instants as today.
- **FR-011 (with WP05):** parse → `String()` → parse gives the same occurrences and `String()` for the
  R-10a scope.
- **Concurrency:** `Set.Iterator` keeps v1.11.1's guarantees: iteration writes nothing to the set.

## Context & Constraints

- **Output table** (data-model.md), for entries with valid metadata:

  | Entry | Written as |
  |---|---|
  | DATE, `hasTZID` false | `;VALUE=DATE:YYYYMMDD` |
  | DATE, `hasTZID` true, Go-loaded zone | as today: `timeToRFCDatetimeStr` |
  | DATE, `hasTZID` true, resolver zone | `;TZID=<tzid>:YYYYMMDDT000000` |
  | DATE-TIME, resolver zone | `;TZID=<tzid>:<local time>` |
  | anything else, or no or invalid metadata | as today |

- **Validity:** use an entry only when `parsedTime.valid(t)` holds for the stored time (the same
  location pointer and instant). A caller who modifies the slice returned by `GetRDate` gets legacy
  output for that entry.
- **Evaluation is unchanged:** a DATE value is still midnight in the set's location.
- **Recorded out-of-map edit:** `str.go`, the set parser stores each value's metadata with an
  unexported `set.rDate(t, p)` / `set.exDate(t, p)`; nothing else in `str.go`.
- `GetRDate` and `GetExDate` return values are unchanged (D-5).

## Branch Strategy

- **Branches.** Planning branch `kitty/mission-calendar-text-interop-01M9KNSV`; final merge target
  `feat/calendar-text-interop`.
- **Worktree.** Implement with
  `spec-kitty agent action implement WP03 --agent claude --mission calendar-text-interop-01M9KNSV`.
- **Commits.** Conventional Commits ending with
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Scoped `git add`, no closing keywords,
  no private material or absolute home paths.

## Subtasks & Detailed Guidance

### Subtask T014 – Red tests

New file `rruleset_date_test.go`:
- **Story 3, scenarios 1 and 2** exactly.
- **Mixed lists:** `RDATE:20260105,20260106T090000Z` (each value takes its own form); a DATE value
  under no VALUE parameter prints as DATE; a date-time value under `VALUE=DATE` prints with its own
  form (R-6 "Mixed lists").
- **The Denver set** (plan test list): DTSTART in America/Denver holding both `RDATE:20180223` and
  `RDATE;VALUE=DATE;TZID=America/Denver:20180223`, each printed per the table.
- **Controls printing as today:** `RDATE;TZID=UTC:…`, a floating RDATE, and the existing
  `TestRDateValueDateStr` case.
- **Public setters:** `RDate`, `ExDate`, `SetRDates`, `SetExDates` print as today, including after a
  parse (mixing parsed and set values keeps the slices aligned).
- **Modified returned slice:** change an element of `GetRDate()` and the entry falls back to legacy
  output.
- **Resolver-backed values** (with WP02's resolver): DATE and DATE-TIME RDATE/EXDATE round-trip.
- **D25 (b) rows:** `DTSTART:20260101T090000Z`, `RRULE:FREQ=DAILY;COUNT=3`,
  `EXDATE;VALUE=DATE:20260102` gives 01-01 and 01-03; the same with a TZID DTSTART in a non-UTC zone
  where the occurrence's civil date differs from its UTC date; an HOURLY rule loses every occurrence
  on that date; an RDATE on that date is also excluded; a DATE EXDATE given a TZID still matches only
  midnight in that zone; the DATE-DTSTART case still works; and round trip keeps the exclusion.
- **Round trip:** parse, print, parse for each row; same occurrences and `String()`.

Run against v1.11.1 first for the red evidence (the D25 and output rows fail).

### Subtask T015 – Metadata slices on `Set`

- Add `rdateParsed, exdateParsed []*parsedTime`.
- Invariant: nil (every entry nil) or the same length as the partner slice.
- `RDate`/`ExDate`: if the metadata slice is non-nil, append nil; `SetRDates`/`SetExDates`: reset it
  to nil. Unexported `rDate(t, p)`/`exDate(t, p)`: grow the metadata slice to length first if nil,
  then append `p`.
- Truncation to the second applies as today; check the truncated time is still `valid` for `p`
  (parsed values have second precision, so it is).

### Subtask T016 – The set parser stores metadata

Out-of-map edit in `str.go`: where the set parser appends RDATE and EXDATE values, call `rDate` and
`exDate` with each value's `*parsedTime` from WP01's per-value parser. Record the edit in the WP
history.

### Subtask T017 – `Recurrence()`

Replace the two `timeToRFCDatetimeStr(item)` loops with a helper that applies the table, using
WP02's `tzidParam` for quoting. Everything outside the table's new rows must take the existing call.

### Subtask T018 – DATE EXDATE matching

- At iterator creation, copy alongside the sorted `exdate` copy a set of DATE-EXDATE civil dates
  (year, month, day) from entries whose metadata is valid, form DATE and `hasTZID` false. Leave
  those entries out of the instant list, so they don't also match exact midnight twice (they still
  must exclude a midnight occurrence, which the civil-date check does).
- In the generator loop, before returning an occurrence, exclude it if its civil date in its own
  location (`dt.Date()`) is in the set.
- Keep the iterator free of writes to the `Set`; read only the copies.
- When the set has no DATE EXDATEs, the loop must do no extra work beyond a nil check.

### Subtask T019 – Gates and evidence

`go test ./...`, `go test -race ./...` (including `rrule_concurrency_test.go`), `go vet ./...`,
`gofmt -l .`; red/green outputs for `evidence/wp03/` with `<goroot>` substitution.

## Definition of Done

T014 to T019 complete; output changes only in the table's new rows; D25 (b) behaviour holds through
a round trip; race-clean; out-of-map edit recorded.

## Risks & Mitigations

- **Byte drift for UTC and floating values:** controls in T014; the golden comparison in WP05.
- **Misaligned slices:** mutator tests in T014.

## Review Guidance

The reviewer checks:
- the output helper matches the table, and nothing else changed;
- `valid` gates every use of metadata;
- the DATE classification is the same in output and matching (DATE, `hasTZID` false);
- iteration writes nothing to the set and costs nothing extra without DATE EXDATEs;
- the `str.go` edit is limited to storing metadata.

## Progress & Status

`spec-kitty agent tasks mark-status T014 … --status done`; `spec-kitty agent tasks add-history WP03 --note "..."`.
