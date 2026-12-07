# Mission Specification: Parser conformance: reject RFC 5545-forbidden rule forms

**Mission Branch**: `kitty/mission-parser-conformance-01M98RHP` (lands in `fix/parser-conformance`)
**Created**: 2026-12-07
**Status**: Draft
**Input**: Brief `docs/issues/09-parser-conformance.md`; public issues kentonium3/rrule-go#15 and kentonium3/rrule-go#25; Kent's decisions of 2026-12-07 (reject by default with a lenient opt-out; the lenient option behaves exactly like v1.10.0; the result should be developer friendly, with clear error messages that carry enough context to make sense on their own).

## Intent Summary (confirmed by Kent, 2026-12-07)

A Go application that parses recurrence-rule text, whether its users typed it or it was stored
earlier, gets an error by default for any rule form that RFC 5545 §3.3.10 forbids. The error names
the rule part and the reason, so a developer can fix the rule without reading the RFC. An
application that has stored rules can opt in to a lenient option that behaves exactly like v1.10.0,
so those rules still load and can be migrated. Parsing a rule set reports why a rule in it is
invalid. Every rule the RFC permits behaves exactly as it does in v1.10.0.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A forbidden rule is refused with a useful reason (Priority: P1)

A developer passes rule text to the library, for example `FREQ=DAILY;FREQ=WEEKLY` typed by an end
user. Today the library silently runs it as a weekly rule. After this change, parsing fails and the
error says which rule part is wrong and why (here, that FREQ appears twice), so the application can
show the user a correction instead of storing a schedule that means something else.

**Why this priority**: silent misreading is the main harm in #15: the schedule differs from what
its author wrote, and nothing signals it.

**Independent Test**: parse each forbidden form from the brief under default settings and check that
an error is returned that names the offending rule part; parse a permitted control rule from the
same fixture and check that it still succeeds.

**Acceptance Scenarios**:

1. **Given** `FREQ=DAILY;FREQ=WEEKLY`, **When** it is parsed with default settings, **Then** parsing
   fails and the error names FREQ as repeated.
2. **Given** `FREQ=DAILY;COUNT=3;UNTIL=20270201T000000Z`, **When** it is parsed with default
   settings, **Then** parsing fails and the error says COUNT and UNTIL must not both occur.
3. **Given** `FREQ=DAILY;INTERVAL=0`, **When** it is parsed with default settings, **Then** parsing
   fails and the error says INTERVAL must be a positive integer.
4. **Given** each of `FREQ=MONTHLY;BYWEEKNO=2`, `FREQ=MONTHLY;BYYEARDAY=10`,
   `FREQ=WEEKLY;BYMONTHDAY=5`, `FREQ=DAILY;BYDAY=1MO`, `FREQ=YEARLY;BYWEEKNO=2;BYDAY=1MO` and
   `FREQ=MONTHLY;BYSETPOS=1`, **When** it is parsed with default settings, **Then** parsing fails and
   the error names the rule part with its value, the frequency or combination that forbids it, and
   what is allowed (for `FREQ=WEEKLY;BYMONTHDAY=5`: BYMONTHDAY=5 cannot be used with FREQ=WEEKLY).
5. **Given** `FREQ=DAILY;COUNT=0`, **When** it is parsed with default settings, **Then** it does not
   produce an unbounded rule: the plan decides between rejection and zero instances, with an RFC
   citation.
6. **Given** a permitted rule from the same fixture (for example `FREQ=DAILY;COUNT=3`), **When** it
   is parsed with default settings, **Then** it parses and its occurrences and `String()` output are
   identical to v1.10.0.

---

### User Story 2 - Stored rules still load through an explicit lenient option (Priority: P1)

An application such as Vikunja has rules stored under v1.10.0, some of which use forbidden forms.
After upgrading, it opts in to the lenient option when it loads stored data. Every rule that
v1.10.0 accepted still loads, and evaluates exactly as it did, so the application can find and
migrate the forbidden ones instead of failing on load.

**Why this priority**: without it, upgrading would turn stored data into load failures; Kent chose
reject-by-default only together with this opt-out.

**Independent Test**: parse every forbidden form from the brief with the lenient option and compare
its occurrences and `String()` output with v1.10.0.

**Acceptance Scenarios**:

1. **Given** each forbidden form in User Story 1, **When** it is parsed with the lenient option,
   **Then** it parses, and its occurrences and `String()` output equal v1.10.0's exactly.
2. **Given** an input v1.10.0 already rejects (for example `FREQ=DAILY;INTERVAL=-1`, or
   `FREQ=DAILY;BYMONTH=13` parsed into an RRule or a set), **When** it is parsed with the lenient
   option through the same entry point, **Then** it is still rejected.
3. **Given** a rule set whose RRULE line uses a forbidden form, **When** it is parsed with the
   lenient option, **Then** the set loads and evaluates as in v1.10.0.

---

### User Story 3 - A rule set reports why a rule in it is invalid (Priority: P2)

A developer parses a rule set (DTSTART plus RRULE, RDATE and EXDATE lines). An RRULE line in it is
invalid, for example `BYMONTH=13`. Today the error reads `NewRRule failed: <nil>`, which hides the
cause. After this change, the error includes the cause, and code can retrieve the original error.

**Why this priority**: it is a smaller defect (#25), but it is in the same parsing path and makes
the new rejections from User Story 1 readable when they occur inside a set.

**Independent Test**: parse a set with an invalid RRULE line and check that the error text includes
the cause and that the original error can be unwrapped from it.

**Acceptance Scenarios**:

1. **Given** `DTSTART:20270101T000000Z` and `RRULE:FREQ=DAILY;BYMONTH=13`, **When** the set is
   parsed, **Then** the error identifies the RRULE line, includes `bymonth must be between 1 and 12`,
   and unwrapping it yields the original error.
2. **Given** a set whose RRULE line uses a forbidden form, **When** it is parsed with default
   settings, **Then** the error includes the same reason as parsing that rule on its own.

---

### Edge Cases

- A rule part repeated with the same value (`INTERVAL=2;INTERVAL=2`) is still a repeated part and
  is rejected by default.
- RFC 5545 treats rule part names as case-insensitive, but v1.10.0 rejects lowercase names
  (`unknown RRULE property: freq`). That rejects rather than misreads, so it stays unchanged here
  (C-005).
- A forbidden combination that also contains a value v1.10.0 already rejects reports a clear error;
  which of the two reasons appears first is settled in the plan, and either is acceptable.
- The lenient option must not loosen any check that v1.10.0 already enforces.
- A rule built in code from options, rather than parsed from text, uses zero to mean "not set"
  (C-004); it is not the target of this mission.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Repeated rule part rejected | As a developer, I want default parsing to reject a rule part that appears more than once (for example `FREQ=DAILY;FREQ=WEEKLY`), so that a rule never silently runs as something other than what its author wrote. | High | Open | [build] | no |
| FR-002 | COUNT with UNTIL rejected | As a developer, I want default parsing to reject a rule that has both COUNT and UNTIL, so that its end is never ambiguous. | High | Open | [build] | no |
| FR-003 | INTERVAL=0 rejected | As a developer, I want default parsing to reject `INTERVAL=0`, so that it is not silently read as 1. | High | Open | [build] | no |
| FR-004 | Forbidden combinations rejected | As a developer, I want default parsing to reject the FREQ and BY-part combinations §3.3.10 forbids: BYWEEKNO outside YEARLY; BYYEARDAY with DAILY, WEEKLY or MONTHLY; BYMONTHDAY with WEEKLY; a numbered BYDAY outside MONTHLY and YEARLY, or with YEARLY and BYWEEKNO; and BYSETPOS without another BY part. | High | Open | [build] | no |
| FR-005 | Errors give the part, the value and the reason | As a developer, I want each rejection to state, in plain words and where possible, the offending rule part with the value as written, the frequency or other part that makes it forbidden, and what is allowed instead (for example: BYMONTHDAY=5 cannot be used with FREQ=WEEKLY), so that the error makes sense on its own and I can correct the rule, or show my user how, without reading the RFC. | High | Open | [build] | no |
| FR-006 | Every text entry point applies it | As a developer, I want the same rejections from every function that parses rule text, including RRULE lines inside a rule set, so that the result does not depend on which function I call. | High | Open | [build] | no |
| FR-007 | Lenient option matches v1.10.0 | As a developer with stored rules, I want an explicit lenient option that accepts every form v1.10.0 accepts and gives identical occurrences and `String()` output, so that I can load and migrate stored rules after upgrading. | High | Open | [build] | no |
| FR-008 | Set parsing reports the cause | As a developer, I want a rule-set parse error caused by an invalid RRULE line to identify the line that failed and include and wrap the underlying cause (#25), so that I can see which rule failed and why, and inspect the cause in code. | Medium | Open | [build] | no |
| FR-009 | COUNT=0 is never silently unbounded | As a developer, I want `COUNT=0` under default parsing either rejected or evaluated as zero instances, whichever the plan shows RFC 5545 supports, so that it never silently becomes a rule without end. | Medium | Open | [build] | no |
| FR-010 | Existing rejections kept | As a developer, I want inputs v1.10.0 already rejects through a given entry point (for example `INTERVAL=-1`, or `BYMONTH=13` parsed into an RRule or a set) to stay rejected through that entry point under both default and lenient parsing. | Medium | Open | [ratchet] | yes — paired with FR-003's `INTERVAL=0` fixture, which must change from accepted to rejected |
| FR-011 | Value grammar enforced | As a developer, I want default parsing to reject rule-part values that break the RFC 5545 §3.3.10 value grammar and that v1.10.0 accepted (for example `BYHOUR=+9`, `BYHOUR=009`, `BYDAY=0MO`, `WKST=1MO`), while values the grammar allows, including leading zeros (`BYMONTH=01`, `BYDAY=+01MO`), stay accepted. | Medium | Open | [build] | no |
| FR-012 | Options parsing checks value ranges | As a developer, I want the functions that return parsed options (`StrToROption`, `StrToROptionInLocation`, `Parser.ROption`) to reject out-of-range values under default parsing, as building an RRule already does, so that a successful parse never holds a value RFC 5545 forbids; `BYSECOND=60` (a leap second) stays accepted. | Medium | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Golden equivalence | Comparing v1.10.0 with the change over the golden corpus: under default parsing, 0 differences in occurrences or `String()` output except rejections of forbidden forms, each listed; under the lenient option, 0 differences. | Compatibility | High | Open |
| NFR-002 | Robustness | 60 seconds of fuzzing over rule text finds 0 panics and 0 hangs, and every rule that parses under default settings is one §3.3.10 permits. The race detector reports 0 races. | Reliability | High | Open |
| NFR-003 | Performance | Parsing benchmarks regress by at most 10% against v1.10.0. | Performance | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | API compatibility | Existing exported types, functions, methods and signatures stay source-compatible. The lenient option is the only authorized exported addition; the plan justifies its shape and any exported error type. The release is v1.11.0. | Technical | High | Open |
| C-002 | Toolchain and dependencies | Go 1.16 remains the minimum, and no dependency is added. | Technical | High | Open |
| C-003 | RFC 5545 is normative | RFC 5545 with its verified errata decides what is forbidden; python-dateutil and earlier releases are comparison inputs only. | Regulatory | High | Open |
| C-004 | Options path unchanged by default | Rules built from options in code keep zero meaning "not set". Any new check on that path needs a justification in the plan against RRULE-001. | Technical | Medium | Open |
| C-005 | Out of scope | EXRULE handling, multiple RRULE lines in one set, and the rejection of lowercase rule part names are unchanged and stay documented limits. | Business | Medium | Open |
| C-006 | Release notes | The changelog lists every newly rejected form and names the lenient option as the migration path. Vikunja's maintainers are told before release; that is coordination, not a gate. | Business | High | Open |

### Key Entities

- **Rule text**: an RFC 5545 RECUR value, alone or as an RRULE line in a rule set.
- **Forbidden form**: a rule that §3.3.10 does not allow: a repeated part, COUNT with UNTIL, a
  non-positive INTERVAL, or a forbidden FREQ/BY combination.
- **Lenient option**: an explicit, opt-in parsing mode whose accepted inputs and results equal
  v1.10.0's.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: All ten forms listed in #15, plus `COUNT=0`, fail under default parsing with an error that names the rule part with its value and the reason it is forbidden — [build] · no-op passable: no
- **SC-002**: Under the lenient option, the same rules give occurrences and `String()` output identical to v1.10.0 — [build] · no-op passable: no
- **SC-003**: The golden comparison reports 0 unexplained differences under default parsing and 0 differences under the lenient option — [ratchet] · no-op passable: yes — paired with SC-001, whose forms must appear as listed rejections
- **SC-004**: Every invalid RRULE line tested inside a rule set produces an error that includes its cause — [build] · no-op passable: no

*Clarification (2026-12-07, analysis):* FR-011 and FR-012 record two behaviour changes the plan adopted from post-plan review 1 (findings 1 and 2) so they trace to requirements, as charter RRULE-001 asks. A third candidate, rejecting BYHOUR/BYMINUTE/BYSECOND with a DATE DTSTART, was withdrawn: RFC 5545 says such parts "MUST be ignored", so rejecting them would contradict the RFC, and ignoring them would change evaluation, which this mission does not take on (research R-1 item 10).

*Clarification (2026-12-07, post-plan review 1, finding 3):* in NFR-001 and SC-003, "differences" means occurrences, `String()` output and accept/reject outcomes. The #25 fix (FR-008) changes the error text of RRULE-line failures in sets in both modes; those rows are classified and verified against pinned causes, as `research.md` R-7 and R-8 describe.

## Assumptions

- The ten forms in #15 are the complete set of §3.3.10 prohibitions within scope; the plan re-reads
  §3.3.10 and adds any omitted prohibition it finds, citing the text.
- Applications that need stored forbidden rules can switch to the lenient option at load time;
  the library does not convert forbidden rules into permitted ones.

## Reference behaviour (measured on v1.10.0, 2026-12-07)

The brief's table records v1.10.0's result for each forbidden form. In short: repeated parts take
the last value, COUNT with UNTIL keeps both, `INTERVAL=0` is read as 1, the forbidden combinations
evaluate with results the RFC does not define, `COUNT=0` is dropped (366 results in a year), and
`INTERVAL=-1` is already rejected.
