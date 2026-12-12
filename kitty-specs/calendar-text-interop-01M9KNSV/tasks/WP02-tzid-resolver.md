---
work_package_id: WP02
title: TZID resolver
dependencies:
- WP01
requirement_refs:
- FR-007
- FR-008
- C-001
- NFR-003
planning_base_branch: feat/calendar-text-interop
merge_target_branch: feat/calendar-text-interop
branch_strategy: Planning artifacts for this mission were generated on feat/calendar-text-interop. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/calendar-text-interop unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-calendar-text-interop-01M9KNSV
base_commit: e6d1aa4d937eb520af124dca6aa5e4c7916ff4d2
created_at: '2026-12-12T03:53:28.287745+00:00'
subtasks:
- T008
- T009
- T010
- T011
- T012
- T013
phase: Phase 2 - Resolver
history:
- at: '2026-12-12T02:28:57Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: resolver.go
create_intent:
- resolver.go
- parser_resolver_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- resolver.go
- civil_time.go
- parser_resolver_test.go
- example_parser_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP02 – TZID resolver

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md` (story 2, FR-007, FR-008), `plan.md` (D-2), `research.md` (R-5, R-6),
  `data-model.md` (parsedTime, errors E-1, E-3, E-4) and `contracts/parser-api.md`;
- the post-plan reviews, and WP01's merged code (the reader and `parseConfig`).

---

## ⚠️ IMPORTANT: Review Feedback

- **Has review feedback?** Check the `review_ref` field in the event log
  (`spec-kitty agent tasks status`).
- **Address all feedback** before the work is complete; feedback items are the TODO list.
- **Report progress** with `spec-kitty agent tasks add-history WP02 --note "..."`.

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status
event log.]*

---

## Objectives & Success Criteria

- **FR-007:** with `Parser.Resolver` set, a TZID that `time.LoadLocation` rejects is passed to the
  resolver; a loadable name never is. With no resolver, the error is byte-identical to v1.11.1's.
  A failing resolver gives E-3; a `(nil, nil)` result gives E-4. Both name the TZID.
- **FR-008:** a set whose TZID came from the resolver prints the name as read (quoted if it contains
  `;`, `:` or `,`), and that text reparsed with the same resolver gives the same occurrences.
  WP02 covers DTSTART; WP03 covers RDATE and EXDATE using the metadata added here.
- **API (D22 (a), D26 (a)):** exactly `TZIDResolver`, `TZIDResolverFunc` with `ResolveTZID`, and
  `Parser.Resolver`, with the doc comments in `contracts/parser-api.md`.

## Context & Constraints

- **Where:** the types go in a new `resolver.go` (recorded deviation from plan.md's file list; see
  `tasks.md`). Two recorded out-of-map edits:
  - `parser.go`: add the `Resolver TZIDResolver` field with its doc comment, and pass it into
    `parseConfig`. Update the `Parser` doc comment only as far as needed (it is still safe for
    concurrent use if the resolver is).
  - `str.go`: add `resolver TZIDResolver` to `parseConfig`; thread the config into TZID reading for
    DTSTART (set and rule-only paths), RDATE and EXDATE; write a resolver name in DTSTART output.
- **`StrTo*` functions and `Parser{}` use no resolver.** `StrToDtStart`, `StrToDates` and
  `StrToDatesInLoc` keep their signatures and use no resolver.
- **The resolver is consulted per TZID occurrence; nothing is cached** (R-5).
- Go 1.16 minimum.

## Branch Strategy

- **Branches.** Planning branch `kitty/mission-calendar-text-interop-01M9KNSV`; final merge target
  `feat/calendar-text-interop`.
- **Worktree.** Implement with
  `spec-kitty agent action implement WP02 --agent claude --mission calendar-text-interop-01M9KNSV`.
- **Commits.** Conventional Commits ending with
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Scoped `git add`, no closing keywords,
  no private material or absolute home paths.

## Subtasks & Detailed Guidance

### Subtask T008 – Red tests

New file `parser_resolver_test.go`:
- **Story 2, scenarios 1 to 4:** a resolver mapping `Eastern Standard Time` to `America/New_York`;
  occurrences equal the `TZID=America/New_York` form; with no resolver the error equals v1.11.1's
  exactly (capture the text from the unfixed tree into the test); a failing resolver gives E-3;
  print and reparse with the same resolver gives the same occurrences and the same `String()`.
- **`(nil, nil)`** gives E-4.
- **Never called for a loadable name:** a resolver that fails the test if called, with
  `TZID=America/New_York`, `TZID=UTC` and a quoted loadable name.
- **Names containing `;`, `:` and `,`** (`"Custom:East"`, `"A;B"`, `"x,y"`), read quoted, resolved,
  written quoted, and reparsed.
- **DTSTART through every path:** set DTSTART line, inline `DTSTART;TZID=…` in a two-line
  `ROption`, and RDATE/EXDATE parse success (their output is WP03's).
- **Comparability:** `Parser{} == Parser{}` and `Parser{Lenient: true} == Parser{Lenient: true}`
  compile and hold.

Red step: this file cannot compile on v1.11.1 (new API). Record that; also run the no-resolver
scenario as a separate red/green check on the unfixed tree.

### Subtask T009 – Types and field

`resolver.go`, exactly as the contract:

```go
type TZIDResolver interface {
	ResolveTZID(name string) (*time.Location, error)
}
type TZIDResolverFunc func(name string) (*time.Location, error)
func (f TZIDResolverFunc) ResolveTZID(name string) (*time.Location, error) { return f(name) }
```

Copy the doc comments from `contracts/parser-api.md`, including the note that comparing Parsers
whose resolvers hold a non-comparable type panics, and the D26 note about unkeyed literals.

### Subtask T010 – Reading a TZID

An unexported helper (in `resolver.go`) used by every TZID read:
1. `time.LoadLocation(name)`; on success return it (and `fromResolver=false`).
2. If it fails and the resolver is nil, return today's error unchanged (E-1).
3. Otherwise call the resolver. Error → E-3 `TZID "<name>": <LoadLocation error>; resolver: <resolver error>`.
   Nil location → E-4 `TZID "<name>": resolver returned no location`.
4. Success → the location and `fromResolver=true`.

`name` is the TZID value as read, unquoted, original case.

### Subtask T011 – TZID text in `parsedTime`; DTSTART output

- `civil_time.go`: add `hasTZID bool` (any TZID parameter was read) and `tzid string` (the name as
  read, set only when the resolver supplied the location) to `parsedTime` (data-model, review 2
  finding 1).
- Set both wherever a `parsedTime` is built from text: `parseDtStart` and WP01's per-value
  RDATE/EXDATE parser.
- `parsedStartString` (`str.go`), `timeFormTZID` case: write `p.tzid` when non-empty, quoted with
  `"` if it contains `;`, `:` or `,`; otherwise `p.location.String()` as today. A small unexported
  `tzidParam(name string) string` helper does the quoting; WP03 reuses it.
- UNTIL output is unchanged (UTC for TZID starts).

### Subtask T012 – Example and concurrency [P]

- `example_parser_test.go`: `ExampleParser_resolver`, the quickstart's Windows-zone example with
  verified `// Output:`.
- In `parser_resolver_test.go`: one `Parser` with a resolver used from many goroutines under
  `go test -race`, the resolver itself safe (a read-only map).

### Subtask T013 – Gates and evidence

`go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .`; save red/green outputs for
`evidence/wp02/` with `<goroot>` substitution.

## Definition of Done

T008 to T013 complete; API matches the contract exactly; no-resolver errors byte-identical; gates
clean; out-of-map edits recorded in the WP history.

## Risks & Mitigations

- **Accidental behaviour change for loadable names:** the never-called test.
- **Quoting asymmetry:** reparse tests for each special character.

## Review Guidance

The reviewer checks:
- `LoadLocation` first, resolver second, no caching;
- E-1 unchanged byte for byte; E-3 and E-4 texts as specified;
- `hasTZID` and `tzid` set on every text path, and `tzid` only for resolver zones;
- the exported surface is exactly the contract's;
- the out-of-map edits are limited to what this prompt lists.

## Progress & Status

`spec-kitty agent tasks mark-status T008 … --status done`; `spec-kitty agent tasks add-history WP02 --note "..."`.
