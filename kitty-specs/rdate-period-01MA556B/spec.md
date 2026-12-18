# Mission Specification: RDATE values of type PERIOD

**Mission Branch**: `feat/rdate-period`
**Created**: 2026-12-18
**Status**: Draft
**Input**: Public issue [kentonium3/rrule-go#56](https://github.com/kentonium3/rrule-go/issues/56), milestone 1.14.0, planned in #34. Kent scheduled it on 2026-12-18 (decision D45). Kent added [kentonium3/rrule-go#58](https://github.com/kentonium3/rrule-go/issues/58) as this mission's first work package on 2026-12-18 (decision D48): RDATE and EXDATE times in a daylight-saving gap or fold resolve to the wrong instant.

## Intent Summary

- **Who:** a Go program that reads calendar text, such as an imported or subscribed feed, into a recurrence set.
- **When:** the text has an RDATE whose values are periods: `RDATE;VALUE=PERIOD:<start>/<end>` or `<start>/<duration>`.
- **Today:** v1.13.0 rejects the whole set, in default and Lenient parsing, with `RDATE: unsupported VALUE=PERIOD`. The program loses the whole event.
- **Outcome:** the set parses. Each period's start is an occurrence, merged with the rule's occurrences and other RDATEs, and EXDATE can remove it. `Set.String()` writes each period back as PERIOD, so the text parses back to the same set.
- **Also in scope (#58):** RDATE, EXDATE and `StrToDates` date-times at a local time inside a gap or fold resolve as DTSTART does: the offset before a gap, and the first occurrence in a fold (RFC 5545 §3.3.5).
- **Invariant:** text without a PERIOD value gives byte-identical occurrences and `String()` output to v1.13.0, except for RDATE and EXDATE date-times inside a gap or fold.
- **Lead decisions** (Kent delegates requirement calls to the lead; recorded as Decision Moments 2026-12-18):
  - An invalid period is rejected in both modes.
  - There is no new exported API.
  - Only RDATE lines in rule-set text accept PERIOD.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A feed with period RDATEs parses and yields its occurrences (Priority: P1)

A program reads an event whose RDATE lists extra occurrences as periods, and expects those start times among the occurrences.

**Why this priority**: today the whole event is lost, so this is the defect the mission exists to fix.

**Independent Test**: parse a set with an RRULE and a PERIOD RDATE in each mode and compare `All()` with the expected start times.

**Acceptance Scenarios**:

1. **Given** `DTSTART:20260101T090000Z`, `RRULE:FREQ=WEEKLY;COUNT=2` and `RDATE;VALUE=PERIOD:20260110T090000Z/20260110T100000Z`, **When** it is parsed with `Parser{}` or `Parser{Lenient: true}`, **Then** `All()` returns 2026-01-01 09:00, 2026-01-08 09:00 and 2026-01-10 09:00 UTC.
2. **Given** the same set with `RDATE;VALUE=PERIOD:20260110T090000Z/PT1H`, **When** it is parsed, **Then** the occurrences are the same.
3. **Given** `RDATE;TZID=Europe/Berlin;VALUE=PERIOD:20260110T090000/20260110T100000`, **When** it is parsed, **Then** the occurrence is 09:00 in Berlin.
4. **Given** one RDATE line with several comma-separated periods, **When** it is parsed, **Then** every period's start is an occurrence.
5. **Given** a period whose start equals an RRULE occurrence or another RDATE, **When** the set is iterated, **Then** that instant appears once.
6. **Given** an EXDATE equal to a period's start, **When** the set is iterated, **Then** that start is excluded.

---

### User Story 2 - The set writes periods back and reads back the same (Priority: P1)

A program stores or forwards the set's text and expects the periods to survive.

**Why this priority**: without it, saving and reloading the event turns periods into plain date-times or loses their ends, and a round trip changes the text.

**Independent Test**: parse, call `String()`, parse the output with the same Parser, and compare occurrences and text.

**Acceptance Scenarios**:

1. **Given** a parsed set with a PERIOD RDATE in either form, with or without TZID, **When** `String()` is called, **Then** the RDATE is written as `RDATE;VALUE=PERIOD`, keeping the start instant, the end form (explicit end or duration) and the end instant. A duration is written as read. An explicit end may be rewritten in UTC when that is needed to keep its instant.
2. **Given** that text, **When** it is parsed again with the same Parser and default location, **Then** the occurrences, the start and end instants, and the `String()` text are identical, except for a location whose written TZID doesn't load to the same rules (FR-003).
3. **Given** a parsed set whose RDATEs are replaced in code (`SetRDates`, `RDate`), **When** `String()` is called, **Then** values set in code are written as date-times, as in v1.13.0.
4. **Given** a parsed set with periods, **When** it is cloned with `Clone()`, **Then** the copy writes the same periods back.

---

### User Story 3 - Malformed periods are rejected with a reason (Priority: P2)

A program validating calendar input expects invalid periods to be reported, not silently accepted.

**Why this priority**: the RFC defines what a valid period is, and accepting invalid ones would hide broken input.

**Independent Test**: parse each malformed form in both modes and check the error.

**Acceptance Scenarios**:

1. **Given** a period whose end is equal to or before its start, **When** it is parsed in either mode, **Then** parsing fails with an error naming RDATE.
2. **Given** a period with a zero or negative duration, a malformed duration, a DATE start, or a value without `/`, **When** it is parsed in either mode, **Then** parsing fails with an error naming RDATE.
3. **Given** `EXDATE;VALUE=PERIOD:…`, **When** it is parsed, **Then** it is rejected as in v1.13.0.
4. **Given** `StrToDates` or `StrToDatesInLoc` with `VALUE=PERIOD`, **When** it is called, **Then** it returns the v1.13.0 error.

### Edge Cases

- **Period crossing a daylight-saving change, or a nominal duration such as `P1D`:** only the start is an occurrence. The end or duration is checked to be positive, and written back as given.
- **Period start or end in a spring-forward gap, or in a fall-back fold:** each endpoint resolves by the RFC 5545 §3.3.5 rule that FR-009 gives every RDATE value. Validity compares the resolved instants. For example, Berlin `20261025T023000/20261025T010000Z` is valid (00:30Z to 01:00Z), and New York `20260308T013000/20260308T023000` spans 06:30Z to 07:30Z.
- **Explicit end at Go's zero time** (`00000101T000000Z/00010101T000000Z`): a valid period.
- **Floating period (no `Z`, no TZID):** read in the default location, like other floating RDATE values.
- **End in UTC with a zoned start, or the reverse:** each part is read in its own form, and validity compares instants.
- **A PERIOD value mixed with a plain date-time in one `VALUE=PERIOD` property:** rejected, because RFC 5545 says each value must match the value type.
- **`VALUE=period` in lower case, or a quoted TZID:** follows the existing case-folding and quoting rules.
- **Count, Contains, AfterN, Between and IteratorContext on such a set:** a period's start behaves as any other RDATE.

## Domain Language

| Term | Meaning | Avoid |
|------|---------|-------|
| period | An RFC 5545 PERIOD value: a start with an explicit end, or a start with a positive duration | "range", "interval" (INTERVAL is a rule part) |
| period start | The DATE-TIME before the `/`; it is the occurrence | "begin" |
| period end form | How the period's end was written: an explicit end, or a duration | |

## Requirements *(mandatory)*

### Functional Requirements

| ID | Requirement | Status | Delivery | No-op passable? |
|----|-------------|--------|----------|-----------------|
| FR-001 | Rule-set parsing (`Parser.RRuleSet`, `Parser.RRuleSetFromLines`, `StrToRRuleSet` and the `StrSliceToRRuleSet` functions) accepts `RDATE;VALUE=PERIOD` lines in default and Lenient modes, in the explicit-end form and the start-plus-duration form, with or without TZID, with one or more comma-separated periods. | Draft | build | no |
| FR-002 | Each valid period contributes its start as an RDATE occurrence. It is ordered, de-duplicated and subject to EXDATE exactly as a DATE-TIME RDATE with the same start would be, in every query method and iterator. | Draft | build | no |
| FR-003 | `Set.String()` and `Set.Recurrence()` write each parsed period as an `RDATE;VALUE=PERIOD` line that keeps the period's start instant, its end form (explicit end or duration) and its end instant. The output, parsed again with the same Parser and the same default location, gives identical occurrences, start and end instants, and text. As for other RDATE values, the promise excludes a location whose written TZID does not load to the same rules: a fixed zone such as `time.FixedZone("CustomEast", -18000)`, whose name doesn't load, or `time.FixedZone("CET", 3600)`, whose name loads with daylight-saving rules it doesn't have. `docs/limitations.md` states this exception for every RDATE value. | Draft | build | no |
| FR-004 | A period whose end is not after its start, whose duration is not positive, whose duration or end is malformed, whose start is a DATE, or that lacks `/`, is rejected in both modes with an error that names RDATE. | Draft | build | no |
| FR-005 | `GetRDate()` returns each period's start, and `Clone()` keeps periods so that the copy writes them back. RDATEs replaced or added in code are written as in v1.13.0. | Draft | build | no |
| FR-006 | `EXDATE;VALUE=PERIOD`, and `VALUE=PERIOD` in `StrToDates` and `StrToDatesInLoc`, keep their v1.13.0 errors. | Draft | ratchet | no |
| FR-008 | An RDATE property with `VALUE=PERIOD` carries exactly one VALUE parameter; a second VALUE parameter, in either order, is rejected in both modes. Properties without `VALUE=PERIOD` keep their v1.13.0 parameter handling, duplicates included. | Draft | build | no |
| FR-009 | RDATE and EXDATE date-times read in a zone, and `StrToDates` and `StrToDatesInLoc` values, at a local time inside a spring-forward gap resolve with the offset before the gap. At a local time that occurs twice in a fall-back fold, they resolve to the first occurrence, as DTSTART already does (RFC 5545 §3.3.5, Erratum 4271; #58). Other times are unchanged. | Draft | build | no |
| FR-007 | Text without a PERIOD value gives byte-identical occurrences and `String()` output to v1.13.0, in both modes, except for the RDATE and EXDATE values FR-009 corrects. | Draft | ratchet | no |

### Non-Functional Requirements

| ID | Requirement | Status |
|----|-------------|--------|
| NFR-001 | For text without PERIOD values, `BenchmarkParse`, `BenchmarkSetIterator` and `BenchmarkSetClone` show identical allocs/op and B/op to v1.13.0. Time/op passes when benchstat over 10 runs reports no significant change, or a change within ±10% (the measured binary-layout noise, see #50). | Draft |
| NFR-002 | Parsing a set with one PERIOD RDATE uses at most one more allocation than parsing the same set with that start as a floating DATE-TIME RDATE, which already keeps per-value metadata. The same holds per value for a three-value property. | Draft |
| NFR-003 | A dedicated PERIOD fuzz target, and `FuzzParseContentLines` seeded with PERIOD sets that have a DTSTART, each run for 60 seconds without a failure. | Draft |

### Constraints

| ID | Constraint | Status |
|----|------------|--------|
| C-001 | No new exported identifier (AGENTS.md rule 3; lead decision 2026-12-18). | Draft |
| C-002 | RFC 5545 §3.3.9 and §3.8.5.2 are normative. python-dateutil output is comparison input only. | Draft |
| C-003 | Go 1.16 remains the minimum. No new dependencies. | Draft |
| C-004 | A golden comparison against v1.13.0 proves FR-007. | Draft |
| C-005 | Regression tests fail on v1.13.0 before the change (red, then green). The implementer and reviewer are different models, recorded with the date. | Draft |
| C-006 | The release note goes in CHANGELOG under Unreleased, with no downstream vendor named. | Draft |

## Success Criteria *(mandatory)*

- **SC-001**: Every acceptance scenario in User Stories 1 to 3 passes in both parsing modes. The scenarios for new behavior fail on v1.13.0; the preservation scenarios (US3 items 3 and 4, FR-006, FR-007) pass on both and are paired with a new-behavior positive control on the same fixture. — [build] · no-op passable: no
- **SC-002**: A golden comparison over the existing corpus shows zero differences from v1.13.0, apart from a listed set: the PERIOD row `cl-e2-rdate`, now accepted, and the FR-009 gap and fold rows. Each listed difference must appear. — [ratchet] · no-op passable: yes (positive control: the PERIOD scenarios of SC-001 fail on v1.13.0)
- **SC-003**: Every parsed PERIOD scenario outside the FR-003 location exception reads back from its own `String()` output with identical occurrences, start and end instants, and text. The exception fixtures document their outcome. — [build] · no-op passable: no

## Assumptions

- Calendar producers write periods as RFC 5545 specifies. Forms the RFC doesn't define, such as a DATE start, stay rejected.
- Callers needing a period's end can keep the source text. Accessors for the end would be a separate, demand-driven issue.
- RDATE handling in VTIMEZONE sub-components belongs to the 1.15.0 milestone, not this mission.
