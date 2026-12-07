# Mission Specification: DST gap instances per RFC 5545 Erratum 4271

**Mission Branch**: `kitty/mission-dst-gap-erratum-4271-01M97QDR` (planning; consolidates into `fix/dst-gap-erratum-4271`, delivered as a PR to `main`)
**Created**: 2026-12-07
**Status**: Draft
**Input**: Public issue kentonium3/rrule-go#14 and brief `docs/issues/08-dst-gap-erratum.md`. Kent decided on 2026-12-07 to follow verified RFC 5545 Erratum 4271.

## Normative basis

RFC 5545 together with its verified errata is normative (charter RRULE-001, RRULE-004).

- **Erratum 4271** (Technical, verified 2015-02-17) corrects §3.3.10. An instance with an invalid
  date is ignored and not counted. An instance with a nonexistent local time "is handled as
  specified in Section 3.3.5".
- **§3.3.5, FORM #3:** a local time that does not occur "is interpreted using the UTC offset before
  the gap in local times". A local time that occurs twice "refers to the first occurrence".
- **§3.3.10 (page 45):** a computed local start time that "does not exist, or occurs more than
  once" is interpreted "in the same manner as an explicit DATE-TIME value", as in §3.3.5.
- **§3.8.5.3:** "Duplicate instances are ignored."

This reverses the skip behaviour released in v1.9.0, which followed the uncorrected §3.3.10 text.
The released v1.8.3 was wrong under both readings: it produced 01:30 EST for New York 02:30.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A spring-forward instance occurs and counts (Priority: P1)

An application expands a recurring event whose start time is in a DST zone. On the day the clocks
spring forward, the event's local time falls in the gap. The application gets the instance at the
shifted instant, and the instance uses one of the rule's COUNT.

**Why this priority**: This is the #14 defect. v1.9.0 loses an occurrence on spring-forward days,
and a calendar built on it silently drops an event that RFC 5545 says exists.

**Independent Test**: Expand the #14 rules and compare them with the expected table below.

**Acceptance Scenarios** (America/New_York; the gap is 2027-03-14 02:00 → 03:00):

1. **Given** DTSTART 2027-03-13 02:30 and `FREQ=DAILY;COUNT=3`, **When** expanded, **Then** the
   result is 03-13 02:30 EST, **03-14 03:30 EDT**, 03-15 02:30 EDT. v1.9.0 gives 03-13, 03-15, 03-16.
2. **Given** DTSTART 2027-03-07 02:30 and `FREQ=WEEKLY;COUNT=2`, **Then** the result is 03-07 02:30 EST,
   03-14 03:30 EDT. v1.9.0 gives 03-07, 03-21.
3. **Given** DTSTART 2027-02-14 02:30 and `FREQ=MONTHLY;COUNT=2`, **Then** the result is 02-14 02:30 EST,
   03-14 03:30 EDT. v1.9.0 gives 02-14, 04-14.
4. **Given** the same DAILY rule at 09:00, **Then** the result is unchanged from v1.9.0 (control).
5. **Given** Australia/Sydney DTSTART 2022-10-01 02:30 and `FREQ=DAILY;COUNT=3`, **Then** the result
   is 10-01 02:30 AEST, 10-02 03:30 AEDT, 10-03 02:30 AEDT.

### User Story 2 - Colliding instances appear once (Priority: P1)

A sub-daily rule, or a rule with several BYHOUR or BYMINUTE values, produces one candidate inside
the gap and another candidate at the instant the first one shifts to. The application gets that
instant once, and it counts once.

**Why this priority**: Without this, the shift would introduce duplicate instants. A duplicate
breaks §3.8.5.3 and the ascending, distinct result order that consumers rely on.

**Independent Test**: Expand the sub-daily and BYSETPOS rules below.

**Acceptance Scenarios**:

1. **Given** America/New_York DTSTART 2027-03-14 00:00 and `FREQ=HOURLY;COUNT=4`, **Then** the result
   is 00:00 EST, 01:00 EST, 03:00 EDT, 04:00 EDT. 02:00 shifts onto 03:00, and the duplicate is
   ignored. This happens to match v1.9.0.
2. **Given** Australia/Lord_Howe DTSTART 2027-10-03 00:00 and `FREQ=HOURLY;COUNT=4` (a 30-minute gap,
   02:00 → 02:30), **Then** the result is 00:00 +10:30, 01:00 +10:30, **02:30 +11**, 03:00 +11.
   v1.9.0 gives 00:00, 01:00, 03:00, 04:00.
3. **Given** America/New_York DTSTART 2027-03-13 00:00 and
   `FREQ=DAILY;BYHOUR=2,3;BYMINUTE=30;BYSETPOS=1;COUNT=3`, **Then** 2027-03-14 yields 03:30 EDT.
4. **Given** the same rule with `BYSETPOS=2`, **Then** 2027-03-14 yields no instance. That day's set
   has one distinct instant (decision DM-01M97QFM33KZ2FC3GK7DQRRS7K).

### User Story 3 - Everything else is unchanged (Priority: P1)

Rules and dates that never touch a spring-forward gap give byte-identical results and `String()`
output to v1.9.0.

**Why this priority**: v1.9.0 is released. Consumers should see a change only where the corrected
RFC requires one.

**Independent Test**: The golden comparison against v1.9.0 (NFR-001).

**Acceptance Scenarios**:

1. **Given** Australia/Sydney DTSTART 2023-04-01 02:30 and `FREQ=DAILY;COUNT=3` (fall-back),
   **Then** the result is 04-01 02:30 AEDT, 04-02 02:30 **AEDT**, 04-03 02:30 AEST, unchanged.
2. **Given** `FREQ=MONTHLY;BYMONTHDAY=30` across February, **Then** February is still skipped and
   not counted.
3. **Given** a floating or UTC DTSTART, **Then** results are unchanged.

### Edge Cases

- A gap instance that shifts past UNTIL is excluded, and one that shifts to before UNTIL is
  included. UNTIL compares the shifted instant.
- `Between`, `After`, `Before`, the iterator, `All` and `RRuleSet` (with RDATE and EXDATE) all see
  the shifted instant. An EXDATE equal to the shifted instant removes it.
- A DTSTART that is itself nonexistent is already interpreted per §3.3.5. That stays unchanged.
- Zones with gaps that aren't one hour (Lord_Howe, 30 minutes) shift by the actual gap length.
- Results stay in strictly ascending order with no repeated instant.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Gap instance is shifted and included | As a library consumer, I want an instance whose local time falls in a spring-forward gap to be returned at the instant given by the UTC offset before the gap, for every frequency from YEARLY to SECONDLY, so that no RFC-required occurrence is lost. | High | Open | [build] | no |
| FR-002 | Gap instance counts | As a library consumer, I want that instance to count toward COUNT, so that COUNT-bounded rules end where RFC 5545 says they end. | High | Open | [build] | no |
| FR-003 | Colliding instants appear once | As a library consumer, I want candidates that resolve to the same instant to appear once and count once, so that results never repeat an instant (§3.8.5.3). | High | Open | [build] | no |
| FR-004 | BYSETPOS ranks distinct instants | As a library consumer, I want BYSETPOS to rank a period's distinct instants, with duplicates removed before ranking, so that an ignored duplicate never takes a position. | Medium | Open | [build] | no |
| FR-005 | Every evaluation path agrees | As a library consumer, I want UNTIL, `Between`, `After`, `Before`, the iterator, `All` and `RRuleSet` to apply FR-001 to FR-004 the same way, so that the answer does not depend on which method I call. | High | Open | [build] | no |
| FR-006 | Repeated local times unchanged | As a library consumer, I want a fall-back (repeated) local time to keep resolving to its first occurrence. | Medium | Open | [ratchet] | yes — paired with the FR-001 spring-forward case in the same zone and fixture |
| FR-007 | Invalid dates still skipped | As a library consumer, I want invalid dates such as February 30 to stay ignored and uncounted. | Medium | Open | [ratchet] | yes — paired with a valid-day control from the same rule |
| FR-008 | DTSTART, floating and UTC unchanged | As a library consumer, I want DTSTART interpretation and floating or UTC rules to be unaffected. | Medium | Open | [ratchet] | yes — paired with the FR-001 zoned case built from the same rule |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Golden equivalence | Comparing v1.9.0 with the change over the golden corpus shows 0 differences in occurrences or `String()` output, except instances whose local time is nonexistent and the COUNT, BYSETPOS and UNTIL effects that follow from them. Every allowed difference is listed and explained. | Compatibility | High | Open |
| NFR-002 | Robustness | 60 seconds of the existing fuzz target find 0 panics and 0 hangs. The race detector reports 0 races. | Reliability | High | Open |
| NFR-003 | Performance | The existing benchmarks regress by at most 10% against v1.9.0. | Performance | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | API compatibility | No exported identifier is added, removed or changed. | Technical | High | Open |
| C-002 | Toolchain | Go 1.16 stays the minimum supported version, and no new dependencies are added. | Technical | High | Open |
| C-003 | Normative source | RFC 5545 and its verified errata decide every behaviour. python-dateutil and v1.9.0 are references, not authorities. | Regulatory | High | Open |
| C-004 | Release notes | `CHANGELOG.md` Unreleased states plainly that DST-zone rules now produce and count an instance on spring-forward days where v1.9.0 skipped one, cites Erratum 4271, and targets v1.10.0. | Business | High | Open |
| C-005 | Scope | One work package. Test-first: each new regression test fails on v1.9.0 before the fix. The implementer and reviewer are different models. | Business | High | Open |
| C-006 | Private delivery | The mission ends with a PR to `main` that is not merged. No public action: no comment, push or tag on kentonium3/rrule-go. | Business | High | Open |

### Key Entities

- **Candidate instance**: a wall-clock date and time that the rule's frequency and BY-parts produce
  in DTSTART's zone, before it is resolved to an instant.
- **Resolved instance**: the instant a candidate denotes. A candidate in a gap is resolved with the
  pre-gap offset; a repeated time is resolved to its first occurrence.
- **Period set**: the distinct resolved instances of one frequency period, which BYSETPOS ranks.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every acceptance scenario in User Stories 1 and 2 passes, and each one fails on v1.9.0 except those marked as matching it — [build] · no-op passable: no
- **SC-002**: The golden comparison against v1.9.0 reports 0 unexplained differences — [ratchet] · no-op passable: yes — paired with SC-001, whose scenarios prove the comparison detects gap changes
- **SC-003**: Across the test zones (New York, Sydney, Lord Howe), no result contains a repeated instant or an out-of-order instant — [build] · no-op passable: no
- **SC-004**: The consumer changelog entry exists and names Erratum 4271 and the behaviour change — [build] · no-op passable: no

## Reference behaviour: python-dateutil

Measured on 2026-12-07 with python-dateutil 4.0.0 on Python 3.13, for comparison only (C-003):

- **Shift and count:** dateutil keeps the nonexistent wall time with the pre-gap offset. For New
  York, 02:30 EST is the instant 03:30 EDT, and it is counted. This matches FR-001 and FR-002.
- **Duplicates:** dateutil does not remove them. New York `HOURLY` from 00:00 yields 07:00Z twice,
  and both count. This contradicts §3.8.5.3; FR-003 departs from dateutil on purpose.
- **BYSETPOS:** dateutil ranks before removing duplicates. `BYSETPOS=2` yields 03:30 EDT on the gap
  day. FR-004 (option A, Kent's 2026-12-07 decision) yields no instance on that day.

## Assumptions

- The expected results above are derived from the RFC text. The plan re-derives them, and the
  tests confirm them against the time-zone database the tests run with.
- Vikunja evaluates rules with a floating DTSTART in UTC, so this change should not alter its
  results. Its maintainers are told of the behaviour change before release; that is coordination,
  not a gate on this mission.
