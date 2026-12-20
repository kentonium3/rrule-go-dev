---
work_package_id: WP01
title: Read text by component
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- NFR-003
planning_base_branch: feat/vtimezone
merge_target_branch: feat/vtimezone
branch_strategy: Planning artifacts for this mission were generated on feat/vtimezone. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/vtimezone unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-vtimezone-01MA87CM
base_commit: 14028257278966013a765774b2d964c709ac6fd2
created_at: '2026-12-20T00:35:36.038650+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
phase: Phase 1 - Foundations
agent: claude
history:
- at: '2026-12-20T00:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: components.go
create_intent:
- components.go
- components_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- components.go
- components_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP01 – Read text by component

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read `AGENTS.md`, and this mission's `spec.md`, `plan.md`, `research.md` (R-4 above all) and `data-model.md` ("Component structure"). The design brief is `docs/issues/25-vtimezone.md` §1.

---

## Objective

Add an internal structural pass, `splitComponents`, in a new file `components.go`. Given content lines after unfolding, it returns:
- the **candidate component's property lines**, in source order, without the candidate's own BEGIN/END;
- the **raw VTIMEZONE blocks**, each as its lines (including its observances' BEGIN/END) with the line number of its BEGIN for error text;
- **which candidate it chose**: bare text, a VCALENDAR's own properties, or an event component. `ParseVTimezone` (WP03) needs this, because the contract ignores a VCALENDAR's properties but rejects bare properties and event components.

Text with no BEGIN or END line returns its input slice unchanged, with no allocation.

**This WP does not wire the pass into the parser.** WP04 owns `str.go`, `parser.go` and `resolver.go`, and calls `splitComponents` from both parse paths. Here it is a unit with its own tests.

## Branch Strategy

- **Planning branch:** `kitty/mission-vtimezone-01MA87CM`, which targets `feat/vtimezone`. Merge target: `feat/vtimezone`.
- **Where you work:** the lane worktree from `lanes.json`.
- **Command:** `spec-kitty agent action implement WP01 --agent claude --mission vtimezone-01MA87CM`

## Ground rules

- No exported identifier (C-001). Go 1.16 must build (C-002). Standard library only.
- Don't edit `str.go`. Reuse its helpers read-only:
  - `asciiUpper`, for component names, as property names fold (v1.12.1, ASCII letters only);
  - `splitContentLine`, but only after the probe has found a delimiter (R-4).
- Test-first (charter): T001's tests are written and fail before T002 to T004 exist. A test that cannot compile without the function is acceptable red. Record the red run in the WP review.

## Suggested shape

```go
// vtzSource is one VTIMEZONE block as read: its lines, from BEGIN:VTIMEZONE
// to END:VTIMEZONE inclusive, and the 1-based line number of its BEGIN.
type vtzSource struct {
	lines []string
	line  int
}

// splitComponents separates the candidate component's properties from nested
// components. Without a BEGIN or END line it returns lines itself.
func splitComponents(lines []string) (props []string, zones []vtzSource, candidate string, err error)
```

`candidate` is `""` for bare text (or no properties at all), `"VCALENDAR"` when the VCALENDAR's own properties are the candidate, and `"VEVENT"`, `"VTODO"` or `"VJOURNAL"` for an event component. A struct result is fine too.

The names are suggestions. WP03 and WP04 consume the result, so keep the signature stable once WP01 is approved, and document it.

## Subtasks

### T001 Unit tests first (`components_test.go`)

Table tests on `splitComponents`, each case with input lines, expected `props`, the expected `candidate`, the expected count of VTIMEZONE blocks and their first lines, and an expected error substring or none.

**Compatibility rows (brief §1, spec User Story 4):**
1. **No delimiter:**
   - `DTSTART:...`, `RRULE:...`, `RDATE:...`, `EXDATE:...`, `COMMENT:...`;
   - an `X-` line;
   - a line whose *value* contains `BEGIN:VEVENT`;
   - a property named `BEGINX` or `ENDING`;
   - a malformed line such as `RRULE` with no colon.

   Each returns the same slice (check that `&props[0] == &lines[0]` and the length is equal) with no error.
2. **One VEVENT** with DTSTART and RRULE: props are the inner lines, with no zones.
3. **VCALENDAR > VEVENT,** with VERSION and PRODID on the VCALENDAR: props are the VEVENT's lines only. The VCALENDAR's own properties are not the candidate's.
4. **A VCALENDAR whose own properties hold DTSTART/RRULE,** with no event component: props are the VCALENDAR's property lines.
5. **A VEVENT with a VALARM** that has TRIGGER/ACTION: the VALARM's lines are not in props.
6. **A VTIMEZONE before the VEVENT, and one after it:** each lands in zones and none of its lines are in props. Also check a VTIMEZONE whose STANDARD holds `DTSTART` and `RRULE`: those must not reach props. This is the misread the mission fixes.
7. **Bare properties with a VTIMEZONE beside them** and no event component: props are the bare lines, and the zone is collected.
8. **Lowercase and mixed-case delimiters:** `begin:vevent`, `Begin:VTimezone`, `END:vevent`. Names compare after ASCII upper-casing.
9. **A delimiter with parameters,** for example `BEGIN;X-FOO=1:VEVENT`. It is still a delimiter, because the probe accepts `:` or `;` after the name. The component name is the value.
10. **Deep zone-free nesting (post-plan review 4):** a VEVENT holding nine levels of balanced `X-` components with only COMMENT lines. It is accepted, and props are the VEVENT's own lines.

**Structural errors, in both modes (FR-003, D-E).** `splitComponents` has no mode, so it is the same function:
- `END:VEVENT` with no BEGIN;
- `BEGIN:VEVENT` never closed;
- mismatched names (`BEGIN:VEVENT` … `END:VTODO`);
- two VEVENTs;
- a VEVENT and a VTODO;
- two VCALENDARs;
- bare DTSTART beside a VEVENT;
- a VCALENDAR with its own RRULE and a VEVENT inside it.

Each error names the BEGIN/END line or lines involved: name and line number.

**Inside a VTIMEZONE (post-plan review 4):**
- **Accepted:** STANDARD and DAYLIGHT, one level deep.
- **Errors:**
  - a VALARM inside a VTIMEZONE;
  - a STANDARD inside a STANDARD;
  - an `X-` component inside a VTIMEZONE (R-3: any nested component other than STANDARD or DAYLIGHT);
  - a VTIMEZONE inside a VEVENT. The RFC puts it in VCALENDAR or at top level; an error is the library's choice here, so record it in a comment.

**Probe (R-4):**
- **No allocation:** `testing.AllocsPerRun` on the no-delimiter fast path for a 6-line input is 0.
- **Malformed lines untouched:** a zone-free text with a malformed line returns that slice unchanged, so the parse error stays the existing code's (WP04 checks the text against v1.14.0).
- **Mutation check:** make the probe call `splitContentLine`, then record that the allocation test turns red (R-9).

### T002 Probe and fast path

`isDelimiter(line string) bool` checks for an ASCII prefix that case-folds to `BEGIN` or `END`, immediately followed by `:` or `;`. It allocates nothing and never upper-cases the whole line. Without such a line, `splitComponents` returns `lines, nil, "", nil`.

Mind the cost: the probe runs once per line on every parse. One length check and a byte compare is enough. Don't build strings.

### T003 Structural pass

- **Walk:** walk the lines once, with a stack slice of open component names, not recursion, so the cost is linear (data-model).
- **Delimiters:** for a delimiter line, get the name with `splitContentLine`, then take its value as the component name, ASCII upper-cased. A parameter on BEGIN/END is ignored.
- **Candidate selection (data-model "Component structure", FR-002):**
  - bare properties at depth 0; or
  - exactly one VEVENT, VTODO or VJOURNAL, at depth 0 or directly inside the single VCALENDAR; or
  - the single VCALENDAR's own properties when it holds no event component.
- **What is never a candidate:**
  - lines of any other component (VALARM, VTIMEZONE, `X-` components, VFREEBUSY, VAVAILABILITY and so on);
  - VCALENDAR properties, once an event component exists. VERSION and PRODID are ignored then.
- **Error text:** plain `error` values, for example `components: END:VTODO at line 7 does not match BEGIN:VEVENT at line 1`. Keep the brief's vocabulary: unbalanced, unmatched END, more than one candidate component.

### T004 VTIMEZONE collection

- **Collected:** a VTIMEZONE at depth 0, or directly inside the VCALENDAR, is collected whole as a `vtzSource`.
- **Not checked here:** duplicate TZIDs (WP04) and VTIMEZONE validation (WP03).
- **Nesting inside a VTIMEZONE:** STANDARD or DAYLIGHT at one level only. Anything else is an error here, so WP03 can assume the shape.
- **Not candidates:** lines between a VTIMEZONE's BEGIN and END never reach props, whatever their names.
- **Order:** zones are returned in source order.

### T005 WP01 gates

- `go test ./...`, `go test -race ./...`, `go vet ./...` and `gofmt -l .`.
- Go 1.16.15: `go build ./... && go vet ./...`, plus `go test .` if the session allows it. Record which.
- Record T001's red run and the probe mutation (T001) in the review notes.

## Definition of Done

- Only `components.go` and `components_test.go` change.
- T001 passes. The fast path allocates nothing. Every structural error names the lines involved.
- `splitComponents` and `vtzSource` have doc comments stating the contract WP03 and WP04 rely on.

## Reviewer guidance

- Check that the probe never allocates and never touches a line that is not a delimiter.
- Check candidate selection against data-model "Component structure", row by row.
- Check that VCALENDAR properties are dropped once an event component exists, and kept as the candidate when none does.
- Check that lines inside a VTIMEZONE or VALARM can never reach props, including STANDARD's DTSTART and RRULE.
