# Mission Specification: VTIMEZONE definitions

**Mission Branch**: `kitty/mission-vtimezone-01MA87CM` (target `feat/vtimezone`)
**Created**: 2026-12-19
**Status**: Draft
**Input**: Design brief `docs/issues/25-vtimezone.md` (Codex GO in round 5, 2026-12-19) and Kent's decisions D-A to D-E. Public issue kentonium3/rrule-go#64, milestone 1.15.0.

## Intent Summary

Confirmed by Kent on 2026-12-19, through brief intake. He approved the design decisions and then the extracted requirement set.

- **Primary actor:** a Go developer who reads calendar text with rrule-go.
- **Trigger:** the calendar source defines its own time zones in VTIMEZONE components, as Outlook, Exchange and many feeds do, instead of naming IANA zones. Or the developer passes exported event text with its VTIMEZONE to the parser.
- **Desired outcome:** occurrences are computed in the zone the calendar defines.
- **Invariants:**
  - lines inside a nested component are never read as the set's own properties;
  - text with no BEGIN or END line behaves exactly as in v1.14.0;
  - compiling a VTIMEZONE is bounded in time and memory.
- **Decisions:**
  - D-A: automatic reading plus one exported `ParseVTimezone`;
  - D-B: a VTIMEZONE in the text defines its TZID, even an IANA name;
  - D-C: only zones within the documented profile, with yearly observance rules;
  - D-D: `String()` writes the TZID name only;
  - D-E: structural errors are errors in Lenient mode too.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Event text with its VTIMEZONE gives the right occurrences (Priority: P1)

A developer passes an exported event, with its VTIMEZONE, to `StrToRRuleSet`, for example an Outlook event whose TZID is `Eastern Standard Time`. Today the parser either fails to load the zone or silently takes the VTIMEZONE's DTSTART and RRULE as the event's.

**Why this priority**: today's result is silently wrong, which is worse than an error, and this is the RFC 5545 gap.

**Independent Test**: parse the brief's example, and an Outlook-shaped event, and check the occurrences against hand-computed instants.

**Acceptance Scenarios**:

1. **Given** the brief's example (VTIMEZONE first, then `DTSTART;TZID=Europe/Berlin:20250101T090000` and `RRULE:FREQ=DAILY;COUNT=2`), **When** it is parsed in either mode, **Then** the set's DTSTART is 2025-01-01 09:00 in the defined zone, its rule is the DAILY rule, and the VTIMEZONE's lines play no part in the set.
2. **Given** an event whose TZID is defined only by a VTIMEZONE in the text, appearing before or after the event's lines, **When** it is parsed, **Then** occurrences use the defined zone's offsets, including across its daylight saving changes.
3. **Given** a VTIMEZONE named `America/New_York` whose definition differs from IANA's, **When** an event using it is parsed, **Then** the text's definition is used.

---

### User Story 2 - Zones stored apart from rule text (Priority: P1)

A developer stores VTIMEZONE text separately, for example in a database column, and supplies it through `Parser.Resolver`.

**Why this priority**: callers who keep rule text and zones apart need a way to supply the zone.

**Independent Test**: build a location with `ParseVTimezone`, return it from a `TZIDResolverFunc`, and parse rule text that names it.

**Acceptance Scenarios**:

1. **Given** one VTIMEZONE's text, **When** `ParseVTimezone` is called, **Then** it returns a location whose name is the TZID and whose offsets follow the definition.
2. **Given** malformed or out-of-profile VTIMEZONE text, **When** `ParseVTimezone` is called, **Then** it returns an error naming the TZID and the property or onsets at fault.

---

### User Story 3 - Untrusted calendar text stays safe (Priority: P1)

A service parses calendar text from the internet.

**Why this priority**: denial of service on accepted input is always in scope (AGENTS.md rule 5).

**Independent Test**: feed sparse, impossible, duplicate-heavy, many-zone, long-line and long-list VTIMEZONEs, and confirm each fails or succeeds within the measured bound.

**Acceptance Scenarios**:

1. **Given** a VTIMEZONE over any limit, **When** it is parsed, **Then** parsing fails within the time and memory bound, with an error.
2. **Given** zone-free text with a very long COMMENT or many ignored properties, **When** it is parsed, **Then** it parses as in v1.14.0.

---

### User Story 4 - Existing text keeps working (Priority: P2)

A developer upgrades from v1.14.0 with stored rule text.

**Why this priority**: an upgrade must not change results for text the feature does not concern.

**Independent Test**: the golden comparison against v1.14.0 and the compatibility rows.

**Acceptance Scenarios**:

1. **Given** text with no BEGIN or END line, **When** it is parsed in either mode, **Then** occurrences and `String()` match v1.14.0 byte for byte.
2. **Given** one VEVENT or VCALENDAR wrapper without a VTIMEZONE, or a VALARM with no recurrence lines, **When** it is parsed, **Then** the result matches v1.14.0.
3. **Given** unbalanced BEGIN/END, an END with no BEGIN, or two event components, **When** it is parsed in either mode, **Then** it is an error.

### Edge Cases

- An onset exactly at the observance's UTC UNTIL (included), and one second after it (excluded).
- Observances listed in a different order give the same zone.
- An Outlook-shaped zone (every observance's DTSTART at 1601-01-01 02:00, not on its rule) compiles, and its first onset is the first rule occurrence.
- Identical simultaneous onsets count once. Conflicting simultaneous onsets are an error, and so are tied earliest onsets with different TZOFFSETFROM.
- A TZOFFSETFROM that differs from the offset then in force is read as written; no transition is invented.
- Times before the first onset take the earliest onset's TZOFFSETFROM, whichever kind of observance comes first.
- Offsets with seconds; `-0000`, `-000000`, `+2400` and `-240000` are rejected.
- A jump of exactly 24 hours is accepted (as at Apia in 2011), and one just over is rejected. Changes 72 hours apart are rejected, and just over 72 hours apart are accepted.
- After the last onset, including late in UTC year 9999 in a zone east of UTC, the last offset stays in force; nothing crashes.
- Finite observances (DTSTART only, RDATE only, COUNT) compile. So does a yearly rule that never matches when another observance yields onsets. A VTIMEZONE with no onset at all is an error.
- RDATEs after UNTIL, or before DTSTART, are onsets. An RDATE equal to a rule occurrence counts once.
- An observance RRULE with an inline `DTSTART` or `BYEASTER` part is an error.
- A quoted TZID, a TZID containing `,` `;` or `:`, and a TZID with a leading `/`.
- DATE RDATE and EXDATE values, and PERIOD RDATEs, in a defined zone.
- Two concurrent parses defining the same name differently do not mix.

## Domain Language

- **Observance**: a STANDARD or DAYLIGHT sub-component of a VTIMEZONE.
- **Onset**: an instant when an observance takes effect, read in its TZOFFSETFROM. For an observance with an RRULE, the rule's occurrences and the RDATEs. DTSTART counts only when the rule produces it, since RFC 5545 §3.8.5.3 leaves an unsynchronized DTSTART undefined, and Outlook writes `16010101T020000` for every observance. Without an RRULE, DTSTART and the RDATEs (research R-10, 2026-12-19).
- **Defined zone**: a TZID defined by a VTIMEZONE in the parsed text, as opposed to a **named zone** that `time.LoadLocation` or `Parser.Resolver` supplies.
- **Zone profile**: the shapes the library supports (`docs/limitations.md`): offsets within 24 hours of UTC, single changes of at most 24 hours, and at most one change in any 72 hours.
- **Candidate component**: the component whose properties form the rule or set (bare text, VEVENT, VTODO, VJOURNAL, or a VCALENDAR holding them directly).

## Requirements *(mandatory)*

### Functional Requirements

| ID | Requirement | Status | Delivery | No-op passable? |
|----|-------------|--------|----------|-----------------|
| FR-001 | Text is read by component. Lines between `BEGIN:<name>` and its matching `END:<name>` belong to that component and are never read as the rule's or set's DTSTART, RRULE, EXRULE, RDATE or EXDATE. VTIMEZONE components are collected, and other nested components are skipped. This applies to every entry point that reads multi-line text: `StrToROption`, `StrToROptionInLocation`, `StrToRRule`, `StrToRRuleSet`, `StrSliceToRRuleSet`, `StrSliceToRRuleSetInLoc`, `Parser.ROption`, `Parser.RRule`, `Parser.RRuleSet` and `Parser.RRuleSetFromLines`, in both modes. | Draft | build | no |
| FR-002 | The properties come from one candidate component: bare text; a VEVENT, VTODO or VJOURNAL, optionally inside a VCALENDAR; or a VCALENDAR whose own properties hold the rule lines. More than one candidate component is an error. | Draft | build | no |
| FR-003 | Unbalanced BEGIN/END lines, an END with no matching BEGIN, more than one candidate component, and two VTIMEZONEs with the same TZID are errors in both default and Lenient mode (D-E). | Draft | build | no |
| FR-004 | A TZID defined by a VTIMEZONE in the parsed text uses that definition, even when `time.LoadLocation` could load the name (D-B, RFC 5545 §3.2.19). The VTIMEZONE may come before or after the lines that use it. A TZID not defined in the text resolves as in v1.14.0: `time.LoadLocation`, then `Parser.Resolver`, called in the same order and the same number of times. | Draft | build | no |
| FR-005 | One new exported function, `ParseVTimezone(text string) (*time.Location, error)`, reads one VTIMEZONE and returns a location named by its TZID, usable through `Parser.Resolver` (D-A). | Draft | build | no |
| FR-006 | VTIMEZONE validation: exactly one TZID; at least one observance; in each observance, exactly one DTSTART, TZOFFSETFROM and TZOFFSETTO and at most one RRULE. DTSTART and RDATE are local DATE-TIME values (no DATE, PERIOD, UTC or TZID). UNTIL is a UTC DATE-TIME. Offsets follow §3.3.14: hours 00 to 23, minutes and seconds 00 to 59, and no negative zero. Unknown properties, including `X-` and RFC 7808 ones, are ignored. Every error names the TZID and the property. TZIDs match exactly and case-sensitively after TEXT decoding and parameter unquoting, keeping a leading `/`. | Draft | build | no |
| FR-007 | Offset semantics: each onset is converted to UTC with its own TZOFFSETFROM, and from each onset until the next, the offset, DST flag (DAYLIGHT) and name (first TZNAME, else the numeric offset) are the onset's. The result does not depend on source order. Equivalent simultaneous onsets count once, and conflicting ones are an error, as are tied earliest onsets with different TZOFFSETFROM. Before the earliest onset, its TZOFFSETFROM applies, with a numeric name. | Draft | build | no |
| FR-008 | An observance's rule runs until COUNT, UNTIL (an onset exactly at UNTIL is included) or the end of local year 9999, whichever comes first. Its RDATEs are onsets whatever UNTIL and COUNT say. Amended 2026-12-19 after post-plan review 1: the horizon was 10000-01-04 UTC, but the iterator ends at year 9999, and Kent's scope rule (2026-12-18) puts local year 10000 out of scope. The last offset stays in force after the last onset. A compiled zone's supported instants end at 9999-12-31 00:00 UTC, since a local year-10000 onset can govern the last UTC day (research R-2; Kent accepted this on 2026-12-19, C-004). A VTIMEZONE whose observances yield no onset at all is an error. | Draft | build | no |
| FR-009 | Only zones in the zone profile are accepted (D-C): every offset within 24 hours of UTC, each change at most 24 hours, consecutive changes more than 72 hours apart, and observance RRULEs with FREQ=YEARLY. Anything else is an error that names the onsets or the rule. | Draft | build | no |
| FR-010 | One parse makes one location per definition, shared by every DTSTART, RDATE, EXDATE and PERIOD value that refers to it. Nothing is cached between parses, so concurrent parses with different definitions of one name never mix. `Clone` keeps the same location. | Draft | build | no |
| FR-011 | `String()` writes `TZID=<name>` only, never the VTIMEZONE (D-D), quoted when the name contains `;`, `:` or `,`, for DTSTART and for the RDATE, EXDATE and PERIOD values that inherit it. The plan decides between quoting and documenting the limit for a `ParseVTimezone` location used directly in code. The documentation tells callers to keep the VTIMEZONE with the text. | Draft | build | no |
| FR-012 | Documentation: `docs/usage.md` (calendar text and VTIMEZONE), `docs/limitations.md` (components, zone profile, write-back), a CHANGELOG entry under Unreleased with migration notes for the structural errors, and the feature comparison (`docs/features.json`, regenerated `docs/features.md`). | Draft | build | no |

### Non-Functional Requirements

| ID | Requirement | Status |
|----|-------------|--------|
| NFR-001 | Golden: for every existing golden case, all of which are text with no BEGIN or END line, occurrences and `String()` are byte-identical to v1.14.0 in both modes. New golden cases cover the compatibility rows that do not change (a VEVENT or VCALENDAR wrapper without a VTIMEZONE, and a VALARM with no recurrence lines), with 0 differences. | Draft |
| NFR-002 | Bounded compilation: the plan sets explicit limits and measures the worst accepted VTIMEZONE on the dev machine. Compiling it takes at most 250 ms and allocates at most 64 MB. Input over any limit fails within the same bounds. A whole parse with the maximum number of VTIMEZONEs stays within 4 times those bounds. Text with no VTIMEZONE meets no new limit. The bounds cover what VTIMEZONE processing adds beyond what v1.14.0 already spends on the same text: reading and unfolding lines is linear in the input and unchanged, and the input's own size is the caller's to bound (Kent, 2026-12-19, plan decision on unfolding). | Draft |
| NFR-003 | Performance: parsing text with no BEGIN or END line is no more than 5% slower than v1.14.0 (benchstat geomean, 10 runs, existing parse benchmarks). `Between`, `After` and `All` on a VTIMEZONE location are no more than 15% slower than on the equivalent IANA location. | Draft |
| NFR-004 | Verification: for every IANA zone, a VTIMEZONE generated from its 1970 to 2037 transitions agrees with `time.LoadLocation` on offset, DST flag and name, with 0 mismatches at each transition, either side of it and between transitions. The full suite passes on Go 1.16.15 and the current Go, and the race detector is clean. Each new fuzz target runs 60 s with no failure. The dateutil `tzical` comparison shows no difference beyond those the plan lists. | Draft |

### Constraints

| ID | Constraint | Status |
|----|------------|--------|
| C-001 | Exactly one new exported identifier (`ParseVTimezone`); existing exported API stays source-compatible (AGENTS.md rule 3). This makes 1.15.0 a minor release. | Draft |
| C-002 | Go 1.16 stays the minimum (go.mod), and no new module dependency is added. | Draft |
| C-003 | RFC 5545 is normative (AGENTS.md rule 3). Public copy names no downstream user or vendor. | Draft |
| C-004 | The supported range is years 0 to 9999. For a zone compiled from a VTIMEZONE it ends at 9999-12-31 00:00 UTC, because an offset change at local year 10000 can govern the last UTC day and is not expanded. After that the last offset stays in force (Kent, 2026-12-19, plan decision on the last UTC day). Outside the range, nothing may crash or hang. | Draft |
| C-005 | The golden baseline is v1.14.0. | Draft |

### Key Entities

- **VTIMEZONE definition**: a TZID and its observances, each with onsets, TZOFFSETFROM, TZOFFSETTO, kind (STANDARD or DAYLIGHT) and optional names.
- **Compiled location**: the `*time.Location` built from one definition, named by its TZID.
- **Component**: a BEGIN/END block of content lines. The candidate component supplies the rule or set properties.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: the brief's misread example and an Outlook-shaped event give the hand-computed occurrences in both modes. On v1.14.0 they give the misread result or an error. — [build] · no-op passable: no
- **SC-002**: 100% of IANA zones agree with their generated VTIMEZONE from 1970 to 2037, with 0 mismatches. — [build] · no-op passable: no
- **SC-003**: 0 differences in the golden comparison against v1.14.0. — [ratchet] · no-op passable: yes — paired with SC-001's changed rows on the same harness
- **SC-004**: every over-limit input in the denial-of-service tests fails within NFR-002's bounds. — [build] · no-op passable: no

## Assumptions

- Real producers write yearly observance rules, and their zones fit the zone profile (every IANA zone's history does).
- Writing about 16,000 transitions per zone (about 150 KB of TZif) is acceptable for memory. A parse holds a bounded number of zones.
- The dateutil differences expected in advance: before the first onset (dateutil uses the first STANDARD observance's TZOFFSETTO), UNTIL (dateutil reads a UTC UNTIL as local), and `X-` properties (dateutil rejects them).

## Out of Scope

- Writing a VTIMEZONE from a `*time.Location`.
- Fetching TZURL.
- Calendars with several events.
- RFC 7808 properties beyond ignoring them.
- A POSIX footer in the compiled data (a possible later optimization).
- Input limits for text with no VTIMEZONE (a separate denial-of-service question).
