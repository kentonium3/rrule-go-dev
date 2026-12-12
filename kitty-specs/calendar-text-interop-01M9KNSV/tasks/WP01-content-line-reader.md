---
work_package_id: WP01
title: Content-line reader
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- NFR-001
- NFR-003
- C-001
- C-002
- SC-001
planning_base_branch: feat/calendar-text-interop
merge_target_branch: feat/calendar-text-interop
branch_strategy: Planning artifacts for this mission were generated on feat/calendar-text-interop. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/calendar-text-interop unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-calendar-text-interop-01M9KNSV
base_commit: 19aaa75a71447160c1e21093d7541a1f7f12d439
created_at: '2026-12-12T03:03:39.995866+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
phase: Phase 1 - Reader
history:
- at: '2026-12-12T02:28:57Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: str.go
create_intent:
- str_contentline_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- str.go
- parser.go
- str_contentline_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP01 – Content-line reader

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md`, `plan.md`, `research.md` (R-1 to R-4, R-11), `data-model.md`,
  `contracts/parser-api.md` and `quickstart.md`;
- `reviews/post-plan-review-1.md`, `reviews/post-plan-review-2.md`, and the brief
  `docs/issues/12-calendar-text-interop.md`.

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

- **FR-001:** CRLF, LF and bare CR each end a line, through every rule and set entry point, in both
  modes.
- **FR-002 and D24 (a):** a line break (CRLF, LF or CR) followed by exactly one space or tab is
  removed together with that one character, in both modes. Further whitespace stays in the value.
- **FR-003:** property, parameter and rule-part names are case-insensitive.
- **FR-004:** FREQ, WKST, BYDAY weekdays, VALUE and the letters of date-time text (`T`, `Z`) are
  case-insensitive. TZID values and X- parameter values keep their case.
- **FR-005:** on DTSTART, RDATE and EXDATE, only TZID and VALUE are honoured; every other parameter
  (X- and unknown IANA names) is ignored. `VALUE` other than DATE or DATE-TIME fails with
  `<PROP>: unsupported VALUE=<value>` (data-model E-2).
- **FR-006:** quoted parameter values are unquoted; `;`, `:` and `,` inside quotes do not split.
  An unterminated quote fails with `<PROP>: unterminated quoted parameter value` (E-6).
- **Unchanged:** everything v1.11.1 accepts gives byte-identical occurrences and `String()`.
  Everything v1.11.1 rejects that is still rejected keeps its exact error text, except new texts
  E-2 and E-6 and any row WP05 lists in `overrides.json` with a reason.

## Context & Constraints

- **Today (measured, research R-2 to R-4):**
  - `Parser.RRuleSet` (`parser.go`) trims and splits on `\n`; `strSliceToRRuleSet` (`str.go`) takes
    the name from `processRRuleName` (which upper-cases a trimmed copy) but slices the value from
    the untrimmed line. That is why an indented RRULE line fails today.
  - `strToROption` splits its input on `\n` (one or two lines) and its RRULE value on `;` and `=`,
    case-sensitively.
  - `parseDtStart` and `StrToDatesInLoc` split on every `:` and accept only `TZID=` and
    `VALUE=DATE`/`VALUE=DATE-TIME` parameters, case-sensitively.
- **D24 (a) consequence (research R-2):** an indented line that follows an ignored line (an
  unknown property or EXRULE) is now joined onto it. That is a named Lenient exception; the
  Vikunja lead has no objection (2026-12-12).
- **Repeated parameters (R-4):** keep today's handling: the last TZID wins, and each VALUE is
  checked.
- **No new exported identifiers in this WP.** Go 1.16 stays the minimum: no generics, no `slices`,
  `maps` or `strings.Cut` (1.18).
- **RRULE-001:** smallest change at the root cause; no behaviour change outside the FRs.

## Branch Strategy

- **Branches.** Planning branch `kitty/mission-calendar-text-interop-01M9KNSV`; final merge target
  `feat/calendar-text-interop`.
- **Worktree.** Execution worktrees are allocated per computed lane from `lanes.json`. Implement with
  `spec-kitty agent action implement WP01 --agent claude --mission calendar-text-interop-01M9KNSV`.
- **Commits.** Conventional Commits ending with
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Scoped `git add`, no closing keywords,
  and no private material or absolute home paths (the repo is public).

## Subtasks & Detailed Guidance

### Subtask T001 – Red tests

New file `str_contentline_test.go` (package `rrule`). Table tests, each row run through every entry
point it applies to, in both modes (`Parser{}` and `Parser{Lenient: true}`), comparing occurrences
and `String()` with the plain LF upper-case form of the same text:

- **Entry points:** `Parser.RRuleSet`, `Parser.RRuleSetFromLines`, `Parser.ROption` (one-line and
  two-line forms), `Parser.RRule`, and the `StrTo*` wrappers that delegate to `Parser{}`, plus
  `StrToDtStart`, `StrToDates` and `StrToDatesInLoc`.
- **Spec story 1, scenarios 1 to 5**, exactly as written.
- **Line endings:** CRLF throughout; bare CR; mixed LF and CRLF; a final line with no ending; a
  trailing CRLF.
- **Folds:** inside a parameter value (`TZID=America/New_` + fold + `York`), inside a rule-part value
  (`BYDAY=MO,` + fold + `WE`), between the property name and its parameters, with a tab, with CRLF,
  LF and CR breaks; a continuation starting with two spaces keeps the second space (so a fold that
  leaves a space inside `COUNT= 2` fails as today's `COUNT= 2` would); a fold that splits a
  multi-octet UTF-8 sequence inside an X- parameter value (RFC 5545 §3.1 allows it) rejoins to the
  original bytes, so the splitter must work on bytes, not runes.
- **`RRuleSetFromLines`:** an element that begins with a space or tab continues the previous element;
  an element containing embedded line breaks is split.
- **Case:** `rrule:freq=daily;count=2`, `WKST=su`, `BYDAY=-1su`, `VALUE=date`, lower-case `tzid=`,
  `dtstart:20260101t090000z`; a TZID value in the wrong case still fails (`america/new_york` is not
  loadable on Linux; assert failure, not text, since zone lookup is OS-dependent).
- **Parameters:** `X-FOO=bar` and an unknown IANA parameter (`FOO=bar`) on DTSTART, RDATE and EXDATE;
  a parameter on an RRULE line (ignored); `VALUE=PERIOD` fails with E-2 naming the value; repeated
  `TZID=UTC;TZID=UTC` and repeated `VALUE` accepted as today.
- **Quotes:** `TZID="America/New_York"`; a quoted X- value containing `;`, `:` and `,`
  (`X-A="a;b:c,d"`); an unterminated quote fails with E-6.
- **D24 rows:** an indented line after an unknown property and after an EXRULE line: the joined line
  is ignored or fails, as R-2 predicts; record which.
- **Unchanged rows:** a handful of inputs v1.11.1 rejects that must still fail with their exact
  current text (empty line in a set, `bad format`, unknown RRULE property in upper case).

Run the file against the unfixed tree first and keep the failing output for the evidence.

### Subtask T002 – Logical-line splitter

In `str.go`, an unexported function that turns input text into logical lines:

1. Walk the bytes once. A line ends at `\r\n`, `\n` or a lone `\r`.
2. If the next physical line begins with one space or one tab, drop the break and that one
   character and continue the current logical line (D24 (a), RFC 5545 §3.1).
3. Trim each logical line (`strings.TrimSpace`), as `processRRuleName` does today.
4. Return the lines in order; empty logical lines are returned (the set parser keeps rejecting them
   as today).

For `RRuleSetFromLines`, feed each element through the same splitter, and treat an element that
begins with a space or tab as a continuation of the previous logical line (R-2).

Keep the logical line's raw text for error messages.

### Subtask T003 – Content-line scanner

An unexported `contentLine` with `name`, `params` (ordered slice of `{name, value}`), `value` and
`raw` (data-model "Content line"):

- `name` runs to the first `;` or `:`; it is upper-cased and must be non-empty and contain no `=`
  (today's `processRRuleName` checks, same `bad format %v` text).
- Each parameter is `NAME=value` where value is either a quoted string (up to the next `"`, which may
  contain `;`, `:` and `,`) or text up to the next `;` or `:`. Parameter names are upper-cased;
  values are unquoted and keep their case.
- The property value starts at the first `:` outside quotes.
- An unterminated quote returns E-6.

Do not interpret parameters here; T005 does that per property.

### Subtask T004 – `parseConfig` and the set parser

- Introduce `type parseConfig struct{ lenient bool }` and pass it instead of the `lenient bool`
  argument to `strToROption` and `strSliceToRRuleSet`. WP02 adds the resolver field. `Parser`
  methods build the config from `p.Lenient`.
- `Parser.RRuleSet` keeps its `empty string` check on trimmed input, then hands the text to the
  reader instead of `strings.Split(s, "\n")`.
- `strSliceToRRuleSet` reads logical lines through T002 and T003. The two-pass DTSTART collection,
  the EXRULE handling and the last-RRULE-wins behaviour stay exactly as today; only the source of
  `name`, parameters and value changes.
- An RRULE line's value is upper-cased before it is split into parts (R-3). Parameters on an RRULE
  or EXRULE line are ignored.

### Subtask T005 – Property parameters and rule-only entry points

- **DTSTART** (`parseDtStart`): take parameters from the content line. Honour `TZID` (last wins) and
  `VALUE` (`DATE` or `DATE-TIME`, case-insensitive); ignore every other parameter; any other VALUE
  is E-2. Upper-case the date-time text before parsing. Keep every existing check and message
  (TZID on DATE or UTC, VALUE mismatch).
- **RDATE and EXDATE** (`StrToDatesInLoc` and the set parser): the same parameter rules. Split values
  on `,` after the first unquoted `:`. Refactor so the set parser calls an internal function that
  returns, per value, the time **and** a `*parsedTime` (form, nominal, location, snapshot), even
  though nothing stores it yet: WP02 adds the TZID text and WP03 stores it. `StrToDatesInLoc` keeps
  its signature and returns only the times.
- **Rule-only entry points** (`strToROption`): read the one-line or two-line input through the
  splitter; in the two-line form, parse each line as a content line (DTSTART, RRULE). A one-line
  input may be `RRULE:...`, `rrule:...` or a bare value; upper-case the value before splitting on
  `;` and `=`.
- `StrToDtStart` accepts `(TZID=…:)?time` as today, plus quoting and case.
- **Error texts:** keep today's text for every rejection that remains; prefer passing the same
  wrapped message (`DTSTART: …`, `invalid RRULE line %q: …`, `strToDates failed: …`, `bad dates
  param: …`).

### Subtask T006 – Fast path

R-11: when the input contains no `\r`, no line break followed by a space or tab, no `"`, and no
lower-case ASCII letter in names, rule parts or enumerated values, split exactly as today with no
extra allocation. `strings.ToUpper` already returns its argument unchanged when nothing changes.
Run `go test -run=^$ -bench=BenchmarkParse -count=5` before and after as a sanity check; WP05 does
the formal interleaved comparison.

### Subtask T007 – Gates and evidence

- `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty), and the existing
  fuzz targets for 10 s each as a smoke check.
- Save the red and green outputs for the orchestrator to place under the mission's
  `evidence/wp01/`, with toolchain paths replaced by `<goroot>`.

## Definition of Done

T001 to T007 complete; every new test was red on v1.11.1 and is green; existing tests unchanged and
green; gates clean; evidence saved; no exported identifier added.

## Risks & Mitigations

- **Error text drift:** keep wrapping identical; WP05's golden comparison flags any drift.
- **D24 surprises:** the T001 D24 rows pin the outcome.
- **Performance:** the fast path; WP05 measures NFR-002.

## Review Guidance

The reviewer checks:
- one reader serves every entry point; no second splitting path remains;
- folding removes exactly one whitespace character, for CRLF, LF and CR;
- quotes are honoured in parameter scanning and in finding the value's colon;
- TZID and X- values keep their case; everything enumerated is case-insensitive;
- unchanged inputs keep byte-identical output and error text;
- no exported additions, no Go 1.17+ APIs, no private material.

## Progress & Status

`spec-kitty agent tasks mark-status T001 … --status done`; `spec-kitty agent tasks add-history WP01 --note "..."`.
