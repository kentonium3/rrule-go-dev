# Mission Specification: Crashes and races: year-0 DTSTART panic and concurrent iteration

**Mission Branch**: `kitty/mission-crashes-and-races-01M99E0V` (lands in `fix/crashes-and-races`)
**Created**: 2026-12-07
**Status**: Draft
**Input**: Brief `docs/issues/10-crashes-and-races.md`; public issues kentonium3/rrule-go#27 and kentonium3/rrule-go#28 (texts approved by Kent 2026-12-07); Kent's slotting of both into patch release v1.11.1, and his approval of this mission (2026-12-07).

## Intent Summary (confirmed by Kent, 2026-12-07)

A Go service evaluates recurrence rules, whether its users supplied them or it stored them earlier.
It may parse a rule or rule set once and then evaluate it from several goroutines.

Today, iterating a rule whose DTSTART is in year 0 panics (MONTHLY, WEEKLY) or silently skips year 0
(YEARLY). Iterating one RRule or Set from several goroutines at once is a data race, and a single
iteration reorders a Set's RDATE and EXDATE lists.

After v1.11.1, every frequency produces its occurrences from a year-0 DTSTART. Concurrent iteration
of an unchanged rule or set is race-free, and iterating never modifies the rule or the set. Every
other rule gives byte-identical occurrences and `String()` output to v1.11.0.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A rule starting in year 0 is evaluated, not crashed on (Priority: P1)

A service accepts a rule from a user, and the parser accepts it, but its DTSTART is in year 0. The
service evaluates it. Today that panics and can take the service down. After the fix it returns the
rule's occurrences.

**Why this priority**: a crash on accepted input is in scope at the highest priority (charter design
guardrails). One rule from any user is enough.

**Independent Test**: evaluate a year-0 rule for every frequency and compare it with the same rule
in year 400, moved back 400 years.

**Acceptance Scenarios**:

1. **Given** DTSTART `00000101T000000Z` and `FREQ=MONTHLY;COUNT=3`, **When** all occurrences are
   requested, **Then** there is no panic and the result is 0000-01-01, 0000-02-01, 0000-03-01.
2. **Given** the same DTSTART and `FREQ=YEARLY;COUNT=3`, **When** all occurrences are requested,
   **Then** the result starts at 0000-01-01, not 0001-01-01.
3. **Given** any rule the parser accepts with a DTSTART in year 0, **When** it is evaluated, **Then**
   the result equals the same rule with DTSTART in year 400, moved back 400 years.

---

### User Story 2 - One parsed rule or set can be evaluated from several goroutines (Priority: P2)

A service parses a rule set once at start-up and evaluates it from many request handlers at the
same time. Today that is a data race: results can be corrupted, and the race detector fails the
service's own tests. After the fix it is safe, and the set reads back as it was given.

**Why this priority**: a common usage pattern that the API never warned against.

**Independent Test**: iterate one RRule and one Set from several goroutines under the race detector,
and compare the set's getters before and after.

**Acceptance Scenarios**:

1. **Given** one RRule, **When** several goroutines call `All`, `Between`, `Before`, `After` and
   `Iterator` on it at once, **Then** the race detector reports nothing and each goroutine gets the
   same occurrences as a single-goroutine call.
2. **Given** one Set with an RRULE, RDATEs and EXDATEs, **When** the same is done, **Then** the same
   holds.
3. **Given** a Set whose RDATEs were added out of order, **When** it is iterated, **Then**
   `GetRDate`, `GetExDate`, `Recurrence` and `String` return the same values in the same order as
   before the iteration.

---

### Edge Cases

- A year-0 rule whose occurrences run into year 1 and later. The year tables must rebuild at each
  year change.
- Year-0 rules with BYEASTER, BYWEEKNO, BYYEARDAY, BYSETPOS and a numbered BYDAY. Year 0 is a leap
  year in the proleptic Gregorian calendar.
- A year-0 rule built in code with `NewRRule` rather than parsed.
- A Set whose RRULE is shared with another Set, or iterated directly while the Set is also iterated.
- An iterator that is abandoned before it finishes, and one that runs to its end: neither may write
  to the rule.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | No panic from a year-0 DTSTART | As a service operator, I want iterating any rule whose DTSTART is in year 0 to never panic, for every FREQ and every BY-part combination the parser accepts, so that one accepted rule cannot crash my service. | High | Open | [build] | no |
| FR-002 | Correct occurrences from year 0 | As a developer, I want a year-0 rule's occurrences to start from its DTSTART, with YEARLY including year 0, and to equal the same rule's occurrences in year 400 moved back 400 years, so that year 0 is evaluated like any other year. | High | Open | [build] | no |
| FR-003 | Concurrent RRule iteration is race-free | As a developer, I want `Iterator`, `All`, `Between`, `Before` and `After` on one unchanged RRule to be safe from several goroutines at once, with each call giving the single-goroutine result. | High | Open | [build] | no |
| FR-004 | Concurrent Set iteration is race-free | As a developer, I want the same guarantee for one unchanged Set, including its RRULE, RDATEs and EXDATEs. | High | Open | [build] | no |
| FR-005 | Iteration does not modify the rule or set | As a developer, I want `GetRDate`, `GetExDate`, `Recurrence` and `String` to return the same values, in the order I gave them, before and after any iteration. | Medium | Open | [build] | no |
| FR-006 | The concurrency guarantee is documented | As a developer, I want the package documentation to say that concurrent iteration of an unchanged RRule or Set is safe, and that modifying one while it is iterated needs my own synchronisation. | Medium | Open | [build] | no |
| FR-007 | Changelog entries | As a library user, I want consumer-facing Unreleased entries in `CHANGELOG.md` for #27 and #28, naming the YEARLY and set-order behaviour changes. | Medium | Open | [build] | no |

*Clarification (2026-12-07, Kent's ruling D6 on the decisions page):* FR-002's comparison uses year
2000 as the reference year, not year 400. Any multiple of 400 gives the same calendar, and 2000 has
familiar dates. BYEASTER rows are checked against hand-computed dates, because Easter does not
repeat on a 400-year cycle (research R-2).

*Clarification (2026-12-07, post-plan review 1, findings 1 to 3):*
- **Reference comparison.** FR-002's comparison and acceptance scenario 1.3 apply to UTC rules
  without BYEASTER. They compare the first 64 occurrences, or all of them if the rule ends sooner,
  with any UNTIL translated along with DTSTART. Year-0 rules with BYEASTER are checked against
  hand-computed dates.
- **One instant stays excluded.** Go's zero instant, 0001-01-01T00:00:00Z UTC, given as UNTIL or as
  a set's DTSTART, still means "not set", and is documented as a known limit (research R-7).
- **Duplicate at year 1.** A year-0 series that crosses that instant no longer yields a duplicate
  occurrence there (research R-8). That is part of FR-002.

*Clarification (2026-12-08, post-merge review 1, findings 1 and 2):*
- **The duplicate fix does not depend on year 0.** Any set whose sources both produce Go's zero
  instant, including a dates-only set with two RDATEs there, now returns it once; v1.11.0 returned
  it twice. This is the R-8 change, and it is listed in the golden comparison as a third intended
  difference alongside NFR-001's two.
- **The reference comparison covers the shared calendar range.** Both rules stop at year 9999, so a
  year-0 rule can reach years its year-2000 reference cannot (for example `FREQ=YEARLY;INTERVAL=9000`
  reaches year 9000). Those cases have their own exact-date tests (`TestYear0CalendarHorizon`).

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Golden equivalence | Comparing v1.11.0 with the change over the golden corpus gives 0 differences in occurrences or `String()` output, apart from the two intended changes (year-0 DTSTARTs; set order after an iteration), each listed. | Compatibility | High | Open |
| NFR-002 | Performance | Set and RRule iteration benchmarks regress by at most 10% in time per operation against v1.11.0. | Performance | Medium | Open |
| NFR-003 | Robustness | `go test -race`, `go vet` and gofmt are clean, the race detector reports 0 races in the concurrency tests, and the tests pass on Go 1.16.15. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | API compatibility | No exported identifier or signature changes, and no dependency is added. The release is v1.11.1. | Technical | High | Open |
| C-002 | Calendar authority | RFC 5545 is normative for rule semantics. Go's `time` package (proleptic Gregorian, year 0 valid) defines the calendar. | Regulatory | High | Open |
| C-003 | Out of scope | Modifying a rule or set while it is being iterated stays unsynchronised and is only documented. What parsing accepts or rejects is unchanged. | Business | Medium | Open |
| C-004 | Delivery shape | Two work packages, one per issue. The implementer and the reviewer of each are different models. | Business | High | Open |

### Key Entities

- **Year-0 rule**: a rule whose DTSTART falls in year 0 of the proleptic Gregorian calendar.
- **Unchanged rule or set**: an RRule or Set that no goroutine modifies (through `DTStart`, `RDate`,
  `ExDate`, `SetRDates`, `SetExDates`, `RRule` and similar) while it is iterated.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every frequency with a year-0 DTSTART returns its occurrences without panicking, and they equal the year-400 oracle — [build] · no-op passable: no
- **SC-002**: The race detector reports 0 races when one RRule and one Set are each iterated from several goroutines at once — [build] · no-op passable: no
- **SC-003**: A Set's getters return the caller's order after an iteration — [build] · no-op passable: no
- **SC-004**: The golden comparison against v1.11.0 reports 0 unexplained differences — [ratchet] · no-op passable: yes — paired with SC-001, whose year-0 YEARLY rows must appear as listed differences

## Assumptions

- Year 0 is the only year mishandled this way. The plan confirms the cause before any fix is
  chosen.
- The race detector's reports on v1.11.0 have exactly the two causes in the brief. The plan confirms
  there are no others by running the concurrency tests over every iteration method.

## Reference behaviour (measured on v1.11.0, 2026-12-07)

DTSTART `00000101T000000Z`, `COUNT=3`: MONTHLY panics (`index out of range [0] with length 0`); WEEKLY
panics (`index out of range [1] with length 0`); YEARLY gives 0001-01-01, 0002-01-01 and 0003-01-01;
DAILY gives 0000-01-01, 0000-01-02 and 0000-01-03. A program that runs `All()` on one Set and one
RRule from four goroutines each gets four reports from the race detector. After the program runs,
`GetRDate()` returns the RDATEs sorted, not in the order they were added. The brief records where in
the code each report points.
