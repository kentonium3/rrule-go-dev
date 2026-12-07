---
work_package_id: WP01
title: Conforming parser, lenient opt-out and set errors
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-008
- FR-009
- FR-010
- C-001
- C-002
- C-003
- C-004
- C-005
- SC-001
- SC-002
- SC-004
- FR-011
- FR-012
planning_base_branch: fix/parser-conformance
merge_target_branch: fix/parser-conformance
branch_strategy: Planning artifacts for this mission were generated on fix/parser-conformance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/parser-conformance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-parser-conformance-01M98RHP
base_commit: 21cd05d7e6c6fe825ca51c99defdbc0c92c3a3b7
created_at: '2026-12-07T19:55:08.144505+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
- T008
- T009
phase: Phase 1 - Implementation
history:
- at: '2026-12-07T18:05:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: str.go
create_intent:
- parser.go
- parser_test.go
- str_conformance_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- str.go
- parser.go
- parser_test.go
- str_conformance_test.go
- str_test.go
- str_timeforms_test.go
- str_timeforms_api_test.go
- rruleset_test.go
- rrule_test.go
- rrule_fuzz_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP01 – Conforming parser, lenient opt-out and set errors

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order: `AGENTS.md`, `.kittify/charter/charter.md`, this mission's `spec.md`,
`plan.md` (D-1 to D-5, Test plan), `research.md` (R-1 to R-8), `data-model.md` (check catalogue
and value grammar), `contracts/parser-api.md`, `quickstart.md` and
`reviews/post-plan-review-{1,2,3,4}.md`. The plan, research and data model are authoritative; this
prompt orders the work and points at the code.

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

- Default text parsing rejects every form in the `data-model.md` catalogue (checks 0–10) with the
  catalogue message, wrapping `ErrNonConformingRule` (FR-001 to FR-006, FR-009; SC-001).
- `Parser{Lenient: true}` skips checks 0–10 and the added range validation, giving v1.10.0's
  result for every catalogue input (FR-007; SC-002).
- Options-returning functions reject out-of-range values under the default with `NewRRule`'s
  messages, except that BYSECOND allows 60 (research R-1, review 2 finding 1).
- Rule sets report `invalid RRULE line "<line>": <cause>` wrapping the cause, in both modes
  (FR-008; SC-004; research R-7).
- Every existing rejection is kept, with its text (FR-010), apart from the #25 set prefix.
- Exported API: only `Parser`, its four methods and `ErrNonConformingRule` are added (C-001).
  `NewRRule`, `ROption` and every existing signature are unchanged. Go 1.16, no dependencies (C-002).

## Context & Constraints

- Code today: `str.go` `strToROption(rfcString, loc, shared *parsedTime)` scans `key=value` parts;
  later values overwrite earlier ones. The set parser `StrSliceToRRuleSetInLoc` collects DTSTART
  first, then parses each line; its RRULE branch has the #25 bug
  (`fmt.Errorf("NewRRule failed: %v", r)` formats the nil rule, not `err`). EXRULE lines are
  validated through a synthetic `FREQ=DAILY` rule; keep that path lenient (C-005).
- `rrule.go` `validateBounds` holds the range table; `NewRRule` is not to change.
- DATE-start time parts (BYHOUR/BYMINUTE/BYSECOND with a DATE DTSTART) are **not** rejected:
  check 11 was withdrawn at analysis (research R-1 item 10). Keep v1.10.0 behaviour in both modes.
- Charter RRULE-001..004; AGENTS.md hard rules (no private material in this public repo; no
  closing keywords in commits; scoped `git add`; never force-push or stash).
- Commits: Conventional Commits, ending with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Branch Strategy

- Planning branch: `fix/parser-conformance`; final merge target: `fix/parser-conformance`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not choose a base
  manually. Implement with
  `spec-kitty agent action implement WP01 --agent claude --mission parser-conformance-01M98RHP`.

## Subtasks & Detailed Guidance

### Subtask T001 – #25: set errors name the line and wrap the cause

- **Red first**: in `str_conformance_test.go`, a table of sets each holding one invalid RRULE line
  (`BYMONTH=13`; an unknown part; an UNTIL whose form conflicts with the shared DTSTART, as in the
  05-07 fixture `shared-overwritten-pos0`). Assert: the error contains
  `invalid RRULE line "RRULE:…"` with the line as given, contains the expected cause text, and
  `errors.Unwrap(err)` returns an error whose text is that cause. Run on the unfixed code and save
  the failing output (the bug prints `NewRRule failed: <nil>`).
- **Fix**: in the RRULE branch, return
  `fmt.Errorf("invalid RRULE line %q: %w", line, err)` for both the parse and the `NewRRule`
  failure. Use the original line text (before name processing) so the user sees what they wrote.
- The same form applies under `Parser{Lenient: true}` (T002 plumbing), tested in both modes.
- Do not change RDATE/EXDATE/DTSTART error text.

### Subtask T002 – `Parser`, the sentinel, and lenient plumbing

- New `parser.go` exactly per `contracts/parser-api.md`: `ErrNonConformingRule`, `type Parser
  struct{ Lenient bool }`, methods `ROption`, `RRule`, `RRuleSet`, `RRuleSetFromLines` with value
  receivers. Doc comments state the zero value is the default and that the sentinel reports only the
  first fault (no promise of lenient success).
- An unexported `conformanceError struct{ msg string }` with `Error()` returning the catalogue
  message and `Unwrap()` returning `ErrNonConformingRule` (Go 1.13+ wrapping, inside 1.16).
- Add a `lenient bool` parameter to `strToROption` and to the set parser's internal
  implementation. The six existing functions delegate to `Parser{}` (or the internal function with
  `lenient=false`); their signatures and doc comments stay, plus one sentence each: they reject
  forms RFC 5545 forbids; `Parser{Lenient: true}` accepts what v1.10.0 accepted.
- EXRULE's synthetic validation calls the internal parser with `lenient=true`.
- `parser_test.go`: the six equivalences in the contract, over a mixed table (valid, forbidden,
  invalid) comparing error text and, on success, `String()` and the first occurrences. A zero
  `Parser` and concurrent use (`-race`, a few goroutines parsing the same table) are covered.

### Subtask T003 – Raw parts; check 1 (repeated part) and check 0 (value grammar)

- During the scan, record each part's name and raw value in order (a small slice of
  `struct{ name, value string }`), and the first and repeated occurrence of each name. Keep
  v1.10.0's last-wins assignment so lenient mode is unchanged.
- Order of reporting is research R-6: scan errors (unknown part, empty or unparsable value) first
  with existing text; existing post-scan checks; range validation (T004); then check 1, check 0,
  checks 2–10. Implement the new checks in one function, e.g. `checkConformance(parts, opt, start)`,
  returning the first `conformanceError`.
- Check 1 message (catalogue): `FREQ appears more than once (FREQ=DAILY, then FREQ=WEEKLY); each
  rule part may appear only once (RFC 5545 section 3.3.10)`. Covers WKST, inline DTSTART, and a
  repeat with the same value.
- Check 0 (FR-011): validate each raw value against the grammar in `data-model.md`; COUNT and
  INTERVAL are left to checks 2 and 3 (leading zeros allowed;
  signs only where the production allows; BYDAY `[[plus/minus] ordwk] weekday` with ordwk 1–53,
  not zero; WKST a bare weekday). BYEASTER keeps its current parsing. Use the catalogue messages.
- Tests: rejections `BYHOUR=+9`, `BYHOUR=009`, `BYMONTH=+1`, `BYDAY=0MO`, `WKST=1MO`, repeats; and
  positive controls `COUNT=01`, `INTERVAL=01`, `BYMONTH=01`, `BYDAY=1MO`, `BYDAY=01MO`,
  `BYDAY=+01MO`, `BYSETPOS=-001`, `COUNT=2;FREQ=DAILY` that must keep parsing to the same rule as
  v1.10.0 (compare `String()`).

### Subtask T004 – RFC value ranges in the default text parser (FR-012)

- Under the default only, after the existing post-scan checks, apply `validateBounds`'s ranges
  with BYSECOND widened to 0–60, and `NewRRule`'s existing message text. Prefer one shared table
  with a parameter for the BYSECOND bound over a copy, so the two cannot drift; `NewRRule`'s
  behaviour (59) must not change. That edit is in `rrule.go`, which this WP does not own:
  it is an authorised out-of-map edit (no other WP owns `rrule.go`), limited to an internal
  refactor of `validateBounds`; record it in the history note. These errors do not wrap the
  sentinel (contract; research R-3).
- Tests call `StrToROption`, `StrToROptionInLocation` and `Parser{}.ROption` directly:
  `BYMONTH=13` rejected with `bymonth must be between 1 and 12`; `BYSECOND=60` accepted;
  `Parser{Lenient: true}.ROption("FREQ=YEARLY;BYMONTH=13", time.UTC)` succeeds as in v1.10.0.

### Subtask T005 – Checks 2–4: COUNT, INTERVAL, COUNT with UNTIL

- Check 2: COUNT digits only and ≥ 1 (`COUNT=0`, `00`, `-1`, `+3` rejected; `01` accepted).
- Check 3: INTERVAL digits only and ≥ 1 (`INTERVAL=0`, `+2` rejected with the new message).
  `INTERVAL=-1` must keep `interval must be greater than 0`: confirm the range step runs first,
  or reproduce the existing check before check 3, and test it.
- Check 4: COUNT and UNTIL together, message per the catalogue using both raw values.
- Lenient: `COUNT=0` and `COUNT=-1` stay unbounded exactly as v1.10.0 (record the v1.10.0
  occurrence counts in the table; take them from the brief's measured table or measure them with
  a v1.10.0 module consumer and note how in the test comment).

### Subtask T006 – Checks 5–10: frequency combinations and BYSETPOS

- 5 BYWEEKNO only with YEARLY; 6 BYYEARDAY not with DAILY, WEEKLY, MONTHLY; 7 BYMONTHDAY not with
  WEEKLY; 8 numbered BYDAY only with MONTHLY or YEARLY; 9 numbered BYDAY not with YEARLY plus
  BYWEEKNO; 10 BYSETPOS needs another BY part (BYEASTER counts).
- Messages verbatim from the catalogue, naming the first numbered weekday where several appear.
- Tests: every #15 form rejected, plus a permitted control built from the same fixture (e.g.
  `FREQ=YEARLY;BYWEEKNO=2` accepted; `FREQ=HOURLY;BYYEARDAY=10` accepted; `FREQ=MONTHLY;BYDAY=1MO`
  accepted; `FREQ=MONTHLY;BYSETPOS=1;BYEASTER=0` accepted).

### Subtask T007 – Unchanged paths pinned (C-004, C-005, R-1 item 10)

- C-004: `NewRRule(ROption{Freq: DAILY, Dtstart: …})` with `Interval: 0` and `Count: 0` behaves as
  v1.10.0 (interval 1, unbounded); a code-built forbidden combination (e.g. `Freq: WEEKLY,
  Bymonthday: []int{5}`) still builds and evaluates as v1.10.0.
- C-005: lowercase `freq=daily` stays rejected with `unknown RRULE property: freq` in both modes;
  EXRULE lines in sets are validated as before (a forbidden EXRULE combination is not rejected).
- R-1 item 10: `DTSTART;VALUE=DATE:20270101` + `RRULE:FREQ=DAILY;BYHOUR=9;COUNT=2` parses in both
  modes and gives v1.10.0's occurrences (09:00 UTC). Comment the test with the reason (the RFC says
  ignore; implementing that is a separate decision) so a later change is deliberate.

### Subtask T008 – Ordering, mixed faults, lenient equality, existing-test audit

- Ordering table: empty values, malformed numbers, repeated parts and range errors combined; the
  reported error is the R-6 first.
- Mixed-fault cases from the plan: a forbidden RRULE followed by an invalid RDATE; a forbidden
  RRULE then an invalid RRULE; `FREQ=MINUTELY;BYSECOND=60;COUNT=0` through `ROption`, `RRule` and
  the set methods, in both modes. They document the narrowed sentinel promise.
- Lenient-equality table: for every catalogue input, `Parser{Lenient: true}` gives v1.10.0's
  `String()` and first occurrences (values recorded from v1.10.0; cite how in a comment).
- Entry-point matrix (FR-006): every catalogue form through all six functions and the four
  methods (sets wrap the form in an RRULE line), asserting the same message and sentinel.
- Half-by-half (plan Test plan): temporarily revert the COUNT check, then the BYSETPOS check, and
  record that the corresponding tests fail; restore each.
- Existing-test audit: run `go test ./...` after the checks land. Known case:
  `rrule_until_test.go` builds `FREQ=DAILY;UNTIL=…;BYSETPOS=…` with no other BY part, which check 10
  rejects. Test files outside `owned_files` that call the text parser (`rrule_until_test.go`,
  `rrule_safety_test.go`, `rrule_reachability_test.go`, `rrule_dst_test.go`,
  `rrule_dst_oracle_test.go`, `example_test.go`) may be edited for this audit only; no other WP
  owns them; record each as an out-of-map edit with its reason. For each failure, decide whether
  the input is genuinely forbidden by §3.3.10. If it is, keep the test's intent by switching that
  call to `Parser{Lenient: true}` or by asserting the new rejection; if it is not, the check is
  wrong: fix the check. List every changed test and the reason in the history note and the
  review handoff.
- Fuzz targets in `rrule_fuzz_test.go`: `fuzzIteratePaths`'s text path parses `option.String()`,
  which can now be a forbidden form, and `FuzzIterateZoned` fails on any parse error. Keep their
  coverage: parse the text path with `Parser{Lenient: true}` (it must equal the options path, as
  before), and additionally assert that the default parse either gives the same rule or fails with
  `errors.Is(err, ErrNonConformingRule)`. Do not weaken any existing assertion.

### Subtask T009 – Gates and evidence

- `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty), the Go 1.16.15 run
  (`go test ./...` with that toolchain via mise), and `FuzzIterate` and `FuzzIterateZoned` for
  60 s each.
- Record the red runs (T001, and one run of the new tables against the unfixed parser, noting
  which tables cannot compile without `Parser`) and the green runs; save outputs for the
  orchestrator to place under the mission's `evidence/` (do not write in `kitty-specs/` from
  this code WP).

## Test Strategy

Red first for every behaviour change; positive controls beside each rejection; equivalence and
lenient-equality tables; race; existing fuzz targets kept at full strength.

## Risks & Mitigations

- **False rejection of RFC-valid input**: positive controls; the audit in T008 treats a failing
  existing test as evidence against the check until shown otherwise; WP02's golden comparison.
- **Lenient drift from v1.10.0**: lenient path skips every new step; equality table; WP02's
  lenient golden run.
- **Error-order surprises**: R-6 order implemented in one place and tested.

## Review Guidance

Reviewer (Codex, different vendor) checks: each catalogue message verbatim; grammar against RFC
5545 §3.3.10 productions; BYSECOND 60 accepted in the options parser and `NewRRule` unchanged;
`INTERVAL=-1` message kept; set errors in both modes with `%w`; EXRULE lenient; only the
contract's exported additions; every changed existing test justified; fuzz targets not weakened;
no private material in the diff.

## Progress & Status

Record with `spec-kitty agent tasks mark-status T001 … --status done` and
`spec-kitty agent tasks add-history WP01 --note "..."`.
