# Mission Specification: Copy or revise without sharing state

**Mission Branch**: `kitty/mission-copy-without-sharing-01M9ZEP5` (lands in `feat/copy-without-sharing`)
**Created**: 2026-12-16
**Status**: Draft
**Input**: Brief `docs/issues/18-copy.md`. Public issue kentonium3/rrule-go#45. Outcome
`rrule-go/v1.13.0`, mission M4 (outcomes O4 and O5). Work request from the rrule-library lead; the
lead confirmed the requirement set on 2026-12-16, adding three points: name every slice-valued
option, leave `NewRRule`'s aliasing unchanged and pin it with a test, and test independence only
through the public surface.

## Intent Summary (confirmed by the rrule-library lead, 2026-12-16)

A Go developer using rrule-go holds a schedule, an `RRule` or a `Set`, and needs a revised version
of it: "this and following" edits, a new end, a moved start, a different frequency. Today every
way to derive one shares state with the original. The setters change the rule in place,
`Set.RRule` and `Set.DTStart` can change a rule other code holds, and `NewRRule(r.OrigOptions)`
returns a rule whose option slices share storage with the original's, so writing into the copy
changes the original's output and races with its iterators.

After this mission the developer copies the rule or set and changes the copy. The copy reads back
exactly as the original did, including how its dates were written (floating, DATE or TZID), until
the developer replaces a value. The rule that must always hold is independence: nothing done to the
copy reaches the original, another set holding the original, or an iterator running on it, and the
reverse; and nothing existing changes, including `NewRRule`'s aliasing, which is documented instead.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Revise a rule without touching the original (Priority: P1)

A calendar edits "this and following" occurrences of a weekly meeting. It copies the series'
rule, sets a new DTSTART on the copy, and ends the original with a new UNTIL on a second copy. The
original rule, still referenced by other views and possibly being iterated, is unchanged.

**Why this priority**: the core of #45; the setters change the rule in place today.

**Independent Test**: copy a rule, change every option of the copy, and check the original's
occurrences, `String()` and options are unchanged; then the reverse.

**Acceptance Scenarios**:

1. **Given** a rule, **When** it is copied, **Then** the copy's occurrences and `String()` equal
   the original's.
2. **Given** a copy, **When** its DTSTART or UNTIL is changed through a setter, **Then** the
   original's occurrences and `String()` are unchanged.
3. **Given** a copy, **When** a value inside any of its exported option slices is overwritten,
   **Then** the original's occurrences, `String()` and options are unchanged; and the reverse.
4. **Given** an iterator in use on the original, **When** a copy is taken and changed, **Then** the
   iterator yields what it would have yielded, with no data race.

---

### User Story 2 - Copy a set with its exceptions (Priority: P1)

An application stores a recurring event as set text with a floating DTSTART, RDATEs and a DATE
EXDATE. To offer "duplicate event", it copies the set and moves the copy's start. The original set,
its rule, and every other set that holds that rule are unchanged, and the copy still writes its
RDATEs and EXDATEs as they were read.

**Why this priority**: #45 names sets; a set's parse forms are private, so callers cannot copy a
set by hand without losing them.

**Independent Test**: copy a parsed set, change the copy's DTSTART, RRULE, RDATEs and EXDATEs, and
check the original set and its rule are unchanged; check the copy's `String()` equals the
original's before the change.

**Acceptance Scenarios**:

1. **Given** a set with an RRULE, RDATEs and a DATE EXDATE, **When** it is copied, **Then** the
   copy's occurrences and `String()` equal the original's.
2. **Given** a copy, **When** its DTSTART is changed, **Then** the original set's rule keeps its
   DTSTART (the copy holds its own copy of the rule).
3. **Given** a copy, **When** RDATEs or EXDATEs are added or replaced, **Then** the original's
   lists and output are unchanged.
4. **Given** a rule held by two sets, **When** one set is copied and the copy changed, **Then**
   neither set nor the rule changes.

---

### User Story 3 - Change other options, keeping how dates were written (Priority: P2)

A user switches a daily series to weekly. The application copies the rule, changes the frequency
and BY lists, and builds the revised rule. A floating or DATE DTSTART stays floating or DATE in the
revised rule's text.

**Why this priority**: python-dateutil's `replace(**kwargs)`; the setters cover only DTSTART and
UNTIL.

**Independent Test**: from a parsed rule with a floating DTSTART, copy, change FREQ and a BY list,
build, and check the result's `String()` keeps the floating form and the original is unchanged.

**Acceptance Scenarios**:

1. **Given** a rule with a floating, DATE or TZID DTSTART and UNTIL, **When** a copy's FREQ or BY
   list is changed and a rule is built from it, **Then** DTSTART and UNTIL read back in their
   original form, and the original rule is unchanged.

### Edge Cases

- A rule built in code (no parse forms) and a rule parsed from text in each form: floating, DATE,
  TZID, and a TZID supplied through `Parser.Resolver`.
- A rule with no UNTIL (default horizon) and one with COUNT and UNTIL (lenient parsing).
- A rule whose BYSECOND held only 60 (no occurrences).
- An empty set; a set with RDATEs only; a set with no RRULE but a DTSTART; RDATE and EXDATE lists
  mixing parsed and code-set values; DATE RDATEs.
- A set with no RRULE, and copying a copy.
- Setting the copy into a set with `Set.RRule`, which can change the given rule's DTSTART.
- `NewRRule(r.OrigOptions)` keeps sharing slices with `r`, as on v1.12.2; it is documented, not
  changed.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Copy a rule | As a developer, I want an independent copy of an `RRule` whose occurrences and `String()` equal the original's, so that I can revise a series without touching it (#45). | High | Open | [build] | no — no copy exists on v1.12.2 |
| FR-002 | Copy a set | As a developer, I want an independent copy of a `Set` that holds its own copy of the set's RRULE (never the same rule), its DTSTART, RDATEs and EXDATEs, with the same occurrences and `String()` as the original (#45). | High | Open | [build] | no |
| FR-003 | Independence | As a developer, I want changing a copy never to change the original, another set holding the original, or an iterator already running on it, and the reverse. "Changing" covers every setter (`RRule.DTStart`, `RRule.Until`, `Set.DTStart`, `Set.RRule`, `Set.RDate`, `Set.ExDate`, `Set.SetRDates`, `Set.SetExDates`) and writing into every element of every exported slice-valued option of `OrigOptions` and `Options`: `Bysetpos`, `Bymonth`, `Bymonthday`, `Byyearday`, `Byweekno`, `Byweekday` (`[]Weekday`), `Byhour`, `Byminute`, `Bysecond` and `Byeaster`, and the slices `GetRDate` and `GetExDate` return. Independence is judged through the public surface: occurrences, `String()` and `OrigOptions` contents. | High | Open | [build] | no |
| FR-004 | Read-back | As a developer, I want a copy to keep the parsed forms of DTSTART, UNTIL, RDATE and EXDATE (floating, DATE, TZID, and a resolver-supplied TZID), so that its `String()` equals the original's until I replace a value. | High | Open | [build] | no |
| FR-005 | Revise other options | As a developer, I want to change options other than DTSTART and UNTIL (FREQ, INTERVAL, a BY list) on a copy and build a rule from them, keeping DTSTART's and UNTIL's parsed forms, without affecting the original. The plan decides whether this needs an exported option editor or only documentation of the copy-then-build path. | Medium | Open | [build] | no |
| FR-006 | Existing behaviour unchanged | As a caller upgrading from v1.12.2, I want every existing method, setter, occurrence and `String()` output unchanged, including `NewRRule(r.OrigOptions)` still sharing option slices with `r`. That aliasing is documented, with the copy named as the safe path, and a test pins it so any change is deliberate. Comparator 12 passes with no new listed differences. | High | Open | [ratchet] | yes — paired with FR-001 to FR-005, whose tests are red on v1.12.2 |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Copying never iterates | Copying a rule or set does not walk occurrences. Benchmarks on linux/amd64: copying a rule takes at most 1.2× the time of building the same rule with `NewRRule` from its options, and copying a set with an RRULE and 40 RDATE/EXDATE values takes at most 1.2× that plus copying those lists. | Performance | Medium | Open |
| NFR-002 | Race-free | Taking a copy while iterators run on the original, then using the copy (setters, slice writes, iteration) concurrently with the original's iterators, reports no race under `go test -race`. | Reliability | High | Open |
| NFR-003 | Quality gates | `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty) and the suite on Go 1.16.15 pass; `FuzzIterate` and `FuzzIterateZoned` run 60 s each with no failure; comparator 12 passes. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Additive and local | New exported methods plus private helpers beside the existing code. No refactor of `Set.Iterator`, the rule iterator, `buildRRule` or the setters: M1 (#38) edits `rrule.go` and `rruleset.go` (an `rIterator` field, a private `set.iterator` helper, and deduplicating BY lists into new slices in `buildRRule`). Tests must not depend on whether `buildRRule` shares its argument's slices. | Technical | High | Open |
| C-002 | API sign-off | Each exported addition is justified in the plan (AGENTS.md rule 3); the lead signs off on names, signatures and doc comments before tasks. The plan states what the copy does about the shared-slice hazard of `NewRRule(r.OrigOptions)`. | Technical | High | Open |
| C-003 | Compatibility | Go 1.16 remains the minimum. No new dependency. RFC 5545 semantics unchanged. | Technical | High | Open |
| C-004 | Independent review | The implementer is Claude Opus 5.5. Codex (gpt-6.1-sol, read-only) runs the post-plan review, each work-package review and the post-merge review. A review by the lead (also Claude Opus 5.5) is degraded and recorded as such. Each review records models and date. | Process | High | Open |
| C-005 | No public action | No tag, release or push to the public repository; no issue-closing keywords in commits. Delivery is a dev PR to `main` of the development repository, which Kent merges. | Process | High | Open |
| C-006 | Changelog and features | `CHANGELOG.md` gets an Unreleased "Added" entry linking #45, and `go run ./tools/changelog check` passes. The `docs/features.json` row for copying a rule changes in the release step; the brief records the exact edit. | Process | Medium | Open |
| C-007 | Serialized with M3 | M3 (rrule-go-dev#26) merges first. Once it lands, `main` is merged into `feat/copy-without-sharing` before implementation starts. | Process | High | Open |

### Key Entities

- **Original**: the `RRule` or `Set` a copy is taken from.
- **Copy**: an `RRule` or `Set` that shares no mutable state with the original. It may share values
  that never change after creation, such as a parsed date's recorded form or a `*time.Location`.
- **Parsed form**: how a DTSTART, UNTIL, RDATE or EXDATE was written in text (floating, DATE,
  TZID, resolver TZID), which `String()` reproduces.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On every differential case, a copy's occurrences and text equal the original's, 0 differences — [build] · no-op passable: no
- **SC-002**: After every change to a copy, the original's occurrences and text equal their values recorded before the copy, 0 differences — [build] · no-op passable: no
- **SC-003**: Each mutant (a shallow copy of each option slice, dropped parse forms, a set copy sharing its rule, shared RDATE/EXDATE lists) is caught by the differential or the tests — [build] · no-op passable: no
- **SC-004**: Every existing call returns output identical to v1.12.2 — [ratchet] · no-op passable: yes — paired with SC-001 to SC-003

## Assumptions

- Values that never change after creation (a parsed date's recorded form, `*time.Location`,
  `time.Time`) may be shared between original and copy. Verified 2026-12-16: no code changes a
  parsed form after creating it; setters replace the reference.
- A copy is a snapshot. It does not follow later changes to the original.
- Concurrent use of one value is governed by `doc.go` as on v1.12.2: copying is a read of the
  original, so it may run alongside the original's iterators, but not alongside a setter on it.

## Out of Scope

- Changing `NewRRule`, `buildRRule` or the setters, including their aliasing (O5).
- Deep comparison or equality of rules and sets.
- Any public port, tag or release (the lead does the port at release time).
