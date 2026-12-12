# Mission Specification: Calendar-text interoperability

**Mission Branch**: `kitty/mission-calendar-text-interop-01M9KNSV` (lands in `feat/calendar-text-interop`)
**Created**: 2026-12-11
**Status**: Draft
**Input**: Brief `docs/issues/12-calendar-text-interop.md`; milestone 1.12.0 (kentonium3/rrule-go
milestone 6); Kent's decisions D16, D17 and D18 (2026-12-11); the requirement set Kent confirmed as
D21 (2026-12-11); facts and CalDAV client samples from the Vikunja lead (2026-12-11).
Amended 2026-12-12 by Kent's decisions D19 (a), D22 (a) and D23 (D17 switched to (b)).

## Intent Summary (confirmed by Kent, 2026-12-11)

A Go service receives recurrence text from calendar applications, for example over CalDAV, and parses
it with rrule-go. Today every parse entry point rejects text that RFC 5545 allows and that clients
routinely send: CRLF line endings, folded lines, lower-case names or values, unknown parameters,
quoted parameter values and time zone names Go cannot load. Date-only RDATE and EXDATE values are
read as midnight and written back as date-times, so `Set.String()` does not reproduce what was read.

After v1.12.0, both parser modes accept that text, a caller can map time zone names Go cannot load,
DATE values stay DATE, and the text a set writes parses back to the same set. Two RFC rules are
applied as Kent decided: a DATE DTSTART with time-of-day rule parts, and the leap second. Every other
input gives byte-identical occurrences and `String()` output to v1.11.1.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Rule text from a calendar client parses (Priority: P1)

A CalDAV server receives a task or event from a client. The recurrence lines end in CRLF, a long line
is folded, and a parameter the server does not know is present. The server passes the lines to
rrule-go. Today parsing fails; after the change it succeeds and gives the occurrences the text
describes.

**Why this priority**: every CalDAV client sends CRLF, and folding is routine for long lines. Each
service now has to clean the text itself, as Vikunja does.

**Independent Test**: parse the same rule set written with LF, with CRLF, folded, in lower case and
with an extra X- parameter, in both modes, and compare the occurrences.

**Acceptance Scenarios**:

1. **Given** `DTSTART:20260101T090000Z` and `RRULE:FREQ=DAILY;COUNT=2` separated and ended by CRLF,
   **When** the set is parsed, **Then** it succeeds and gives the same occurrences as the LF form.
2. **Given** the RRULE line folded after `FREQ=DAILY;` with a line break and one space, **When** the
   set is parsed, **Then** the result equals the unfolded line's.
3. **Given** `rrule:freq=daily;count=2`, **When** it is parsed, **Then** the result equals
   `RRULE:FREQ=DAILY;COUNT=2`.
4. **Given** `DTSTART;X-FOO=bar:20260101T090000Z`, **When** it is parsed, **Then** the parameter is
   ignored.
5. **Given** `DTSTART;TZID="America/New_York":20260101T090000`, **When** it is parsed, **Then** the
   result equals the unquoted TZID's.

---

### User Story 2 - A time zone name Go cannot load can be resolved (Priority: P2)

A client sends `DTSTART;TZID=Eastern Standard Time:…`, a Windows zone name. The service knows what it
means but Go's time zone database does not. The service gives rrule-go a resolver, and the rule parses
in the zone the resolver returns.

**Why this priority**: Outlook and Exchange send Windows zone names; today the only option is to
rewrite the text before parsing.

**Independent Test**: parse a TZID that `time.LoadLocation` rejects, with and without a resolver, and
print the set back.

**Acceptance Scenarios**:

1. **Given** a resolver that maps `Eastern Standard Time` to `America/New_York`, **When** a set with
   that TZID is parsed, **Then** its occurrences equal those of the same set with
   `TZID=America/New_York`.
2. **Given** no resolver, **When** the same set is parsed, **Then** the error is the same as today's.
3. **Given** a resolver that fails for a name, **When** that name is parsed, **Then** the error names
   the TZID.
4. **Given** a set parsed through the resolver, **When** `String()` is parsed again with the same
   resolver, **Then** the occurrences are the same.

---

### User Story 3 - A set reads back as it was written (Priority: P2)

A service stores the text `Set.String()` produces and parses it later. Today a date-only EXDATE comes
back as a midnight UTC date-time. After the change, DATE values stay DATE and the stored text parses
back to the same set.

**Why this priority**: stored text is what services keep; a round trip that changes value types
changes what other clients see.

**Independent Test**: for each set in the test corpus, parse, print, parse again and compare
occurrences and `String()`.

**Acceptance Scenarios**:

1. **Given** `DTSTART;VALUE=DATE:20260101`, `RRULE:FREQ=DAILY;COUNT=3` and
   `EXDATE;VALUE=DATE:20260102`, **When** the set is parsed and printed, **Then** the EXDATE is
   written as `EXDATE;VALUE=DATE:20260102` and 2026-01-02 is excluded.
2. **Given** an `RDATE;VALUE=DATE` value, **When** the set is parsed and printed, **Then** it is
   written as DATE.
3. **Given** any set the parsers accept that has a DTSTART and prints non-empty text, **When**
   `String()` is parsed again by the same `Parser` with the same default location, **Then** the
   occurrences and the second `String()` equal the first. *Amended 2026-12-12 (Kent, R-10a):
   previously "any set the parsers accept". A set with no DTSTART is anchored at the time it is
   built, and RFC 5545 §3.8.5.3 defines a recurrence set from its DTSTART; floating values are read
   in the reader's zone (§3.3.5).*

---

### User Story 4 - The RFC's time-of-day and leap-second rules apply (Priority: P3)

A rule has a DATE DTSTART and a BYHOUR part, or a BYSECOND of 60. RFC 5545 forbids the first and
allows the second. Today rrule-go honors the first and rejects the second.

*Amended 2026-12-12 (Kent, D23 and D19):* RFC 5545 §3.3.10 also says these rule parts "MUST be
ignored" when a rule violates that requirement. Both modes therefore accept the first form and
ignore its time parts; the earlier wording, in which the default parser rejected it, is superseded.

**Why this priority**: both are rare, but each is a place where the library contradicts the RFC.

**Independent Test**: parse both forms in both modes.

**Acceptance Scenarios**:

1. **Given** `DTSTART;VALUE=DATE:20260101` and `FREQ=DAILY;COUNT=2;BYHOUR=9`, **When** the default
   parser reads it, **Then** the time part is ignored and the occurrences are 2026-01-01 and
   2026-01-02 (FR-012; amended 2026-12-12 by D23, previously "fails with an error naming BYHOUR").
2. **Given** the same text, **When** Lenient reads it, **Then** the time part is ignored and the
   occurrences are 2026-01-01 and 2026-01-02 (FR-013; D19 (a), 2026-12-12).
3. **Given** `FREQ=MINUTELY;COUNT=2;BYSECOND=0,60`, **When** it is parsed and evaluated in either
   mode, **Then** it succeeds and gives the occurrences of `BYSECOND=0`.
4. **Given** `FREQ=MINUTELY;COUNT=2;BYSECOND=60`, **When** it is evaluated, **Then** it ends with no
   occurrences.

---

### Edge Cases

- A fold inside a parameter value, inside a rule-part value, or between the property name and its
  parameters. A line break followed by a space or tab is removed together with that one character.
- A fold whose continuation starts with more than one space: only the first is removed.
- Bare CR, and a final line with no line ending.
- Mixed LF and CRLF within one input.
- Case: `WKST=su`, `BYDAY=-1su`, `VALUE=date`, a lower-case TZID parameter name. TZID *values* keep
  their case, because zone names are case-sensitive.
- A quoted value containing `;`, `:` or `,`, which must not split the line.
- An unknown parameter on RDATE and EXDATE, as well as DTSTART.
- A known parameter with a value the library cannot honor, such as `VALUE=PERIOD`: still an error.
- A resolver that returns a nil location without an error.
- DATE and DATE-TIME values mixed in one RDATE or EXDATE list, or across lines.
- A DATE EXDATE in a set whose DTSTART is a DATE-TIME.
- BYSECOND=60 with every frequency, alone and with other seconds, with COUNT, UNTIL and neither.
- Rule-only entry points (an RRULE value without a property name) given CRLF or lower case.

## Requirements *(mandatory)*

### Functional Requirements

Each applies to both parser modes unless it says otherwise.

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | CRLF line endings | As a service operator, I want every rule and set parse entry point to accept CRLF line endings, so that text from calendar clients parses without cleaning. | High | Open | [build] | no |
| FR-002 | Folded lines | As a service operator, I want a line break followed by one space or tab to be removed before parsing, so that folded lines read as one line. | High | Open | [build] | no |
| FR-003 | Case-insensitive names | As a developer, I want property, rule-part and parameter names to be case-insensitive. | High | Open | [build] | no |
| FR-004 | Case-insensitive values | As a developer, I want enumerated values to be case-insensitive: FREQ, WKST, BYDAY weekdays and VALUE. | High | Open | [build] | no |
| FR-005 | Unknown parameters ignored | As a service operator, I want unknown and X- parameters to be ignored, while a known parameter whose value the library cannot honor still fails with an error that names it. | High | Open | [build] | no |
| FR-006 | Quoted parameter values | As a developer, I want quoted parameter values to be unquoted, so `TZID="America/New_York"` equals `TZID=America/New_York`. | High | Open | [build] | no |
| FR-007 | TZID resolver | As a developer, I want to supply a resolver that maps a TZID Go cannot load to a location. When both fail, the error names the TZID. With no resolver, behavior is unchanged. | Medium | Open | [build] | no |
| FR-008 | Resolved TZIDs print back | As a developer, I want a set whose TZID came from the resolver to print as text that the same resolver parses to the same occurrences. | Medium | Open | [build] | no |
| FR-009 | DATE RDATE and EXDATE kept | As a developer, I want RDATE and EXDATE values given as VALUE=DATE to stay DATE through parsing and `String()`. | Medium | Open | [build] | no |
| FR-010 | DATE EXDATE excludes | As a developer, I want a DATE EXDATE to exclude the occurrence on that date. | Medium | Open | [build] | no |
| FR-011 | Set round trip | As a developer, I want `Set.String()` output, for every set the parsers accept that has a DTSTART and prints non-empty text, to parse back, by the same `Parser` with the same default location, to the same occurrences and the same `String()`. *Amended 2026-12-12 (Kent, R-10a); previously: every set the parsers accept.* | Medium | Open | [build] | no |
| FR-012 | Default parser ignores time parts on a DATE start | As a developer, I want the default parser to accept BYHOUR, BYMINUTE and BYSECOND with a DATE DTSTART and ignore them, as RFC 5545 §3.3.10 requires. *Amended 2026-12-12 (Kent, D23, switching D17 to (b)); previously: reject with an error naming the rule part.* | Medium | Open | [build] | no |
| FR-013 | Lenient ignores time parts on a DATE start | As an operator of stored rules, I want Lenient to accept BYHOUR, BYMINUTE and BYSECOND with a DATE DTSTART and ignore them (D17; D19 (a), 2026-12-12: a named exception to the Vikunja Lenient agreement). | Medium | Open | [build] | no |
| FR-014 | Leap second | As a developer, I want BYSECOND=60 accepted; second 60 produces no occurrence, and a rule whose only second is 60 ends with none (D18). | Low | Open | [build] | no |
| FR-015 | Changelog and notices | As a library user, I want consumer-facing Unreleased entries in `CHANGELOG.md` listing every acceptance change, the new resolver, the DATE output change and the two RFC rules. | Medium | Open | [build] | no |

*Resolved 2026-12-12 (Kent, D19 (a)):* FR-013 changes the output of a form Lenient already accepts,
so it is a named exception to the Vikunja agreement (Lenient evaluates v1.10.0 input identically for
all of v1.x). The Vikunja lead reports no Vikunja evaluation changes and has no objection.

FR-015 is the repository's standing changelog convention (AGENTS.md), added to the confirmed set.

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Golden equivalence | Comparing v1.11.1 with the change over the golden corpus gives 0 differences in occurrences or `String()` output, apart from the listed intended changes: input rejected before and accepted after, DATE RDATE and EXDATE output, DATE-DTSTART rules with time parts, and BYSECOND=60. *Amended 2026-12-12 (Kent, D24 (a) and D25 (b)):* also a date-only EXDATE excluding the timed occurrences on its date, and an indented line after an ignored line joining it as a fold. | Compatibility | High | Open |
| NFR-002 | Parse performance | The existing parse benchmarks regress by at most 10% in time per operation against v1.11.1. | Performance | Medium | Open |
| NFR-003 | Robustness | 60 seconds of fuzzing over content-line input (line endings, folds, case, parameters) finds no panic or hang; `go test -race`, `go vet` and gofmt are clean; tests pass on Go 1.16.15. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | API compatibility | Existing exported identifiers and signatures are unchanged. The TZID resolver is the only authorized addition, so the release is v1.12.0. *Amended 2026-12-12 (Kent, D26 (a)):* adding `Parser.Resolver` stops unkeyed `Parser{true}` literals from compiling; the changelog gives the keyed migration. Go 1.16 stays the minimum; no dependency is added. | Technical | High | Open |
| C-002 | Lenient contract | Lenient still accepts, and evaluates identically, everything v1.10.0 accepted, apart from the named exceptions Kent decided on 2026-12-12: BYHOUR, BYMINUTE and BYSECOND are ignored with a DATE DTSTART (D19 (a)); an indented line after an ignored line is joined to it as a fold (D24 (a)); a date-only EXDATE excludes every occurrence on its date when DTSTART has a time (D25 (b)). *Amended 2026-12-12; previously D19 only.* The Vikunja lead has no objection to any of them (2026-12-12). | Business | High | Open |
| C-003 | Out of scope | VTIMEZONE parsing, RDATE PERIOD values and several RRULEs in one set. | Business | Medium | Open |
| C-004 | Vikunja notice | The Vikunja lead receives the exact acceptance and output changes before the release. | Business | High | Open |
| C-005 | Private samples | Vikunja's CalDAV samples stay private; none is copied into this repository without the lead's agreement, and any copy keeps its pseudonymization. | Business | High | Open |
| C-006 | Authority | RFC 5545 is normative. python-dateutil output is a comparison only. Implementer and reviewer of each work package are different models. | Regulatory | High | Open |

### Key Entities

- **Content line**: one logical property line after unfolding: a name, optional parameters and a
  value (RFC 5545 §3.1).
- **TZID resolver**: a caller-supplied mapping from a TZID parameter value to a time zone location,
  consulted when Go's own lookup fails.
- **DATE value**: a calendar date with no time of day (RFC 5545 §3.3.4), as opposed to a DATE-TIME.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every row of the brief's "What fails today" table that RFC 5545 allows parses in both modes and gives the expected occurrences — [build] · no-op passable: no
- **SC-002**: Each CalDAV client sample that carries recurrence lines parses without any cleaning by the caller — [build] · no-op passable: no
- **SC-003**: 100% of the sets in the round-trip corpus parse back from `String()` to the same occurrences and the same text — [build] · no-op passable: no
- **SC-004**: The golden comparison against v1.11.1 reports 0 unexplained differences — [ratchet] · no-op passable: yes — paired with SC-001, whose newly accepted rows must appear as listed differences

## Assumptions

- Vikunja's samples will include bodies with task RRULEs and folded lines; until then, the test inputs
  are written from RFC 5545's examples and the brief's table.
- No enumerated value in a recurrence rule is case-sensitive under RFC 5545; the plan confirms this.
  TZID values and X- values are not enumerated and keep their case.
- The parse entry points that take only an RRULE value (no property name) need line-ending and case
  handling but not unfolding of property lines; the plan confirms the list of entry points.

## Reference behaviour (measured on main, v1.11.1 library code, 2026-12-11)

Both modes behave the same. CRLF: `parsing time "20260101T090000Z\r": extra text`. Folded line:
`bad format COUNT=2`. `rrule:freq=daily`: `unknown RRULE property: freq`. `FREQ=daily`: `undefined
frequency: daily`. `DTSTART;X-FOO=bar`: `DTSTART unsupported parameter`. Quoted TZID: `unknown time
zone "America/New_York"`. `TZID=Eastern Standard Time`: `unknown time zone`. `EXDATE;VALUE=DATE` and
`RDATE;VALUE=DATE`: read as midnight UTC and written as `…T000000Z`. A DATE DTSTART with `BYHOUR=9`:
accepted, occurrences at 09:00 UTC. `BYSECOND=0,60`: `bysecond must be between 0 and 59`.
`DTSTART;VALUE=DATE-TIME` and a TZID DTSTART with a TZID EXDATE already parse and print back.
