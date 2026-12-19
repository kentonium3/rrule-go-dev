# 25: VTIMEZONE definitions

**Public milestone:** 1.15.0 (kentonium3/rrule-go milestone 9). This is the last RFC 5545 gap. Kent resumed development for it on 2026-12-19; development pauses after it ships, and denial-of-service fixes stay in scope after that.

**Status:** design. This brief is the design input to the mission's specify step. The decisions marked **Kent** are his; the rest are recommendations that the plan and its Codex review can still change.

## Summary

A calendar file can define its own time zones in VTIMEZONE components (RFC 5545 §3.6.5) instead of naming IANA zones. rrule-go cannot read them today:

- A TZID must be a zone `time.LoadLocation` can load, or one a `Parser.Resolver` maps. A caller holding a VTIMEZONE has no way to turn it into a `*time.Location`.
- The parser does not know about components. It ignores `BEGIN` and `END` lines, takes the **first** DTSTART and the **last** RRULE it sees, and reads every RDATE and EXDATE, wherever they are. So text containing a VTIMEZONE can be misread without an error. This text:

  ```
  BEGIN:VTIMEZONE
  TZID:Foo
  BEGIN:STANDARD
  DTSTART:19701025T030000
  RRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU
  TZOFFSETFROM:+0200
  TZOFFSETTO:+0100
  END:STANDARD
  END:VTIMEZONE
  DTSTART;TZID=Europe/Berlin:20250101T090000
  RRULE:FREQ=DAILY;COUNT=2
  ```

  parses, in both modes, as `DTSTART:19701025T030000` / `RRULE:FREQ=DAILY;COUNT=2`, and yields 1970-10-25 and 1970-10-26 (measured on dev main `6d26b00`, 2026-12-19). `StrToRRule` rejects the same text with `invalid RRULE string`.

The milestone does two things:
- it reads a VTIMEZONE definition into a `*time.Location`;
- it makes the parser read components as components.

## Conditions and likelihood

- **Definitions:** any caller whose calendar source carries its own zones. Outlook and Exchange write Windows names (`Eastern Standard Time`) with a VTIMEZONE, and some feeds use private names (`/example.com/Zone-1`). `Parser.Resolver` already covers the Windows names with a hand-written map. A VTIMEZONE covers every name, including ones nobody mapped.
- **Misread:** any caller that passes exported event text with its VTIMEZONE to `StrToRRuleSet` or `Parser.RRuleSet`. The result is wrong whenever the VTIMEZONE comes first, or has an RRULE, RDATE or EXDATE line, which almost every VTIMEZONE does.

## Prior art: python-dateutil

dateutil 4.0.0 has `dateutil.tz.tzical`, read for this brief. Its design:

- **API.** `tzical` is a separate reader. It parses a file's VTIMEZONEs, and `get(tzid)` returns a `tzinfo`. It is not wired into `rrulestr`; a caller passes zones to `rrulestr` through its `tzinfos` mapping. That is this brief's standalone function plus `Parser.Resolver`.
- **Evaluation.** Each observance becomes an `rrulestr` set (DTSTART, RRULE, RDATE, and also EXRULE and EXDATE, which the RFC does not allow there). For each lookup, it calls `before(dt)` on every observance and picks the latest onset, with a ten-entry cache. That lazy approach is not open to Go: a `*time.Location` cannot compute offsets on demand, so it must be compiled (see the constraint below).
- **Before the first onset:** it uses the first STANDARD observance's TZOFFSETTO. libical uses the earliest onset's TZOFFSETFROM.
- **Strictness:** it rejects any property it does not know, including the `X-` properties the RFC allows. It reads UNTIL with `ignoretz`, so a UTC UNTIL is compared as a local time. It sets no limits on the work.

What to borrow:
- the API split;
- generating onsets with the library's own recurrence engine;
- dateutil as a second implementation to test against (it is already in the scratchpad venv), with its known differences listed.

What not to borrow:
- comparing onsets in local wall time (this design compares UTC instants);
- EXRULE and EXDATE in observances;
- rejecting `X-` properties;
- unbounded work.

## What RFC 5545 requires

- **§3.6.5:**
  - A VTIMEZONE has exactly one TZID and at least one STANDARD or DAYLIGHT sub-component. LAST-MODIFIED and TZURL are optional and do not affect offsets.
  - Each sub-component (an *observance*) has exactly one DTSTART, TZOFFSETFROM and TZOFFSETTO. It should have at most one RRULE, and may have any number of RDATE, TZNAME, COMMENT, `X-` and IANA properties.
  - The observance's DTSTART is its first onset. It is a local DATE-TIME (no TZID, no `Z`), read in TZOFFSETFROM. RDATE onsets are local DATE-TIMEs read the same way.
- **§3.3.10:** an observance RRULE's UNTIL, if present, is a UTC DATE-TIME. This is unlike an event RRULE, whose UNTIL with a floating DTSTART must be floating.
- **Offsets:** from each onset until the next onset of any observance, the offset is TZOFFSETTO. Observances' lifetimes overlap; a DAYLIGHT observance is daylight saving time. UTC offsets may carry seconds, and `-0000` is not allowed (§3.3.14).
- **§3.2.19:** each TZID in an iCalendar object must have a VTIMEZONE in that object. That VTIMEZONE defines the TZID there, even when the name looks like an IANA name.
- **§3.8.3.1:** the TZID property value is TEXT, and a leading `/` marks a globally unique name. A TZID parameter refers to it by the same string.
- **Before the earliest onset:** the RFC says nothing.
- **RFC 7808:** TZUNTIL and TZID-ALIAS-OF are not RFC 5545. They are read and ignored like any other unknown property.

## Constraint: how Go makes a `*time.Location`

The iterator works in `time.Time` with a `*time.Location`. Go makes a location only through `time.FixedZone`, `time.LoadLocation` or `time.LoadLocationFromTZData`. So a VTIMEZONE becomes a location by **compiling it to TZif data** (RFC 8536) and loading that. Checked against Go 1.16.15, the oldest supported Go:

- **Version 2 data:** `LoadLocationFromTZData` reads it, with 64-bit transition times, and uses the footer TZ string for times after the last transition.
- **Footer rule times:** Go accepts them signed, with hours up to 168, and with minutes and seconds (`zoneinfo.go:378-388`, `:496`). That is wider than TZif version 2 allows; signed and extended times need version 3 (RFC 8536 §3.3.1). The design below writes no footer, so this does not arise.
- **Abbreviations:** a footer can quote them with `<…>`, but Go stops a quoted name at the first `>` (`zoneinfo.go:360-366`).
- **Encoding limits:** transition type indexes and abbreviation offsets are single bytes (`zoneinfo_read.go:243-269`, `:298-301`). That allows at most 256 zone types and a small abbreviation table.
- **Times before the first transition:** Go uses zone type 0 only when no transition refers to it. Otherwise it falls back to a DST heuristic (`zoneinfo.go:189-227`).
- **Naming:** the location's `String()` is the name passed in. The writer quotes a TZID only when it kept the name as parse metadata (`str.go:756`, `rruleset.go:97`), as it does today for Resolver results. A compiled zone must keep the same metadata, for DTSTART and for the floating dates and PERIOD values that inherit it, so a name such as `Custom,Name` is written quoted. The tests read such output back with the definition supplied again. A location from `ParseVTimezone` used in code (`time.Date`, then `NewRRule`) has no such metadata, and today's writer puts its name out unquoted (`str.go:522`). The plan chooses between quoting it there and documenting the limit, and a round-trip test covers the choice.

## Design

### 1. Components (unconditional; this is an RFC fix)

The parser reads text structurally first, then reads properties:

1. **A structural pass** splits the content lines into components by BEGIN/END, and checks that they balance and nest.
2. **Selecting the component:** the set's properties come from one component.
   - **Bare text** (no BEGIN lines outside VTIMEZONE blocks): the bare properties form the component, as today.
   - **Wrapped text:** a VEVENT, VTODO or VJOURNAL forms the component, optionally inside a VCALENDAR. A VCALENDAR whose own properties include the set's (DTSTART, RRULE and so on, with no event component) parses today, and is kept: those properties form the component.
   - **More than one candidate component:** an error. The plan confirms this.
3. **VTIMEZONE components** anywhere in the text are collected before any TZID is resolved, so a VTIMEZONE after the properties that use it works.
4. **Other nested components** (VALARM, and any others) are skipped. Their lines are never the set's properties.

This applies to every entry point that reads multi-line rule or set text, with and without `Lenient`: `StrToROption`, `StrToROptionInLocation`, `StrToRRule`, `StrToRRuleSet`, `StrSliceToRRuleSet`, `StrSliceToRRuleSetInLoc`, `Parser.ROption`, `Parser.RRule`, `Parser.RRuleSet` and `Parser.RRuleSetFromLines`. The ROption entry points already accept DTSTART plus RRULE text, so they get the same location identity, forward references and validation, and still honour a supplied default location. `StrToDates*` and `StrToDtStart` take one property value and are unchanged. Single-rule text with a VTIMEZONE then parses where it errors today.

**Compatibility matrix** (the spec turns this into tests). Text with no component delimiter (no BEGIN or END line) is not in it, and stays byte-identical:

| Input today | Today | After |
|---|---|---|
| VTIMEZONE first, or with RRULE/RDATE/EXDATE lines | Mixes the VTIMEZONE's lines into the set, without an error | The set's own lines, with the zone defined |
| VTIMEZONE after the event, observances with DTSTART only | Correct for an IANA TZID | Same occurrences unless the definition differs from IANA (see 3) |
| One VEVENT or VCALENDAR wrapper, no VTIMEZONE | Correct | Same; golden cases cover it |
| VALARM or another nested component with no DTSTART, RRULE, RDATE or EXDATE | Correct | Same |
| Unbalanced BEGIN/END (including an END with no BEGIN), or two candidate components | Accepted, read as a mix of the components' lines; sometimes the intended result, when the mixed lines happen to agree | Error in both modes (D-E) |

**Lenient mode (Kent: D-E):** the last row changes stored text that parses today. Lenient keeps the v1.10.0 rule acceptance agreed with downstream users, but this is structure, not rule acceptance, and the old reading is ambiguous: which DTSTART and RRULE win depends on line order, not on the components. The recommendation is an error in both modes. Downstream users are told before acceptance.

### 2. Reading a VTIMEZONE (Kent: D-A)

These rules apply to every VTIMEZONE:

- **Validation:**
  - exactly one TZID, at least one observance, and in each observance exactly one DTSTART, TZOFFSETFROM and TZOFFSETTO;
  - DTSTART and RDATE are local DATE-TIMEs (no DATE, no PERIOD, no UTC, no TZID);
  - UNTIL is UTC;
  - offsets are `+HHMM` or `+HHMMSS` (or `-`), with hours 00 to 23 and minutes and seconds 0 to 59 (so `+2400` is invalid); `-0000` and `-000000` are rejected (§3.3.14);
  - more than one RRULE in an observance is an error (the RFC says SHOULD; the error is a library choice, recorded as such);
  - unknown properties, including `X-` properties and RFC 7808 properties, are ignored;
  - every error names the TZID and the property.
- **TZID matching:** the property value is TEXT-decoded, a parameter value is unquoted, and the two are compared exactly and case-sensitively, keeping any leading `/`.
- **Duplicate definitions:** two VTIMEZONEs with the same TZID in one text are an error.

**D-A (Kent): which entry points read VTIMEZONEs.** Component handling (1) happens regardless. The open question is what may be done with the definitions:

- **(a) Both (recommended):**
  - **Automatic:** the parser uses VTIMEZONEs found in the text it parses.
  - **Standalone:** one exported function, working name `ParseVTimezone(text string) (*time.Location, error)`, for callers who store zones apart from rule text. It returns a location named by the TZID, and the caller supplies it through `Parser.Resolver`, as dateutil's callers do with `tzinfos`.

  This is the only new exported identifier, so 1.15.0 is a minor release.
- **(b) Automatic only:** no new API, but a caller whose zones are stored separately must splice the text back together.
- **(c) Standalone only:** VTIMEZONEs in parsed text are skipped, and a TZID that is not an IANA name fails as today.

### 3. Precedence (Kent: D-B)

RFC 5545 decides this: §3.2.19 makes the object's VTIMEZONE the definition of its TZID. So by default, a TZID defined in the parsed text uses that definition, even when `time.LoadLocation` could load the name. TZIDs not defined in the text resolve as today: `time.LoadLocation`, then `Parser.Resolver`, in that order.

**D-B (Kent):** confirm the RFC reading, or choose IANA-first as an explicit conformance exception. IANA-first gives better history for producers that send a truncated VTIMEZONE (only the current rules) under an IANA name.

### 4. Supported zone profile (Kent: D-C)

The library already documents a limit (`docs/limitations.md`, "Timezone data and unusual transitions"). The civil-time resolver (`civil_time.go:96`) supports locations whose offset stays within 24 hours of UTC and changes at most once in any 72 hours. That covers every IANA zone. A user-supplied VTIMEZONE can break it, for example with two offset changes inside 72 hours, which hides both from the resolver.

The resolver's comment also says jumps are shorter than a day (`civil_time.go:96-100`), and the iterator merges a gap's duplicates only with the following day (`rrule.go:1426-1439`). So the profile checked here is:

- every offset is within 24 hours of UTC;
- each transition changes the offset by at most 24 hours (Pacific/Apia's December 2011 change was exactly 24 hours, and `rrule_dst_test.go` already exercises it);
- consecutive transitions are more than 72 hours apart.

The tests exercise gap and fold resolution, BYSETPOS, ordering and UNTIL at each accepted boundary.

**D-C (Kent):**
- **(a) Reject at compile time (recommended):** a VTIMEZONE whose effective timeline breaks the profile is an error naming the onsets. This is the smallest fix, and every IANA zone's history fits the profile, so a VTIMEZONE generated from IANA data always compiles. Producers that invent other shapes are rejected.
- **(b) Accept as today's custom TZif data is accepted:** with the documented risk of wrong offsets near the transitions.
- **(c) Widen the resolver:** new machinery for an exotic case, against the design guardrails.

Under (a), the same check also bounds the work (5).

### 5. Compiling

1. **Onsets:**
   - **Generation:** each observance's onsets come from its DTSTART, RRULE and RDATEs, generated with an internal recurrence path. It evaluates the rule in a fixed zone at the observance's TZOFFSETFROM, so the rule's own zone never changes under it.
   - **UNTIL:** compared with each onset's UTC instant. An onset exactly at UNTIL is included.
   - **Horizon:** the generic iterator's default end (DTSTART plus about 292 years, `rrule.go:209-215`) does not apply. Open observances run to an explicit horizon. The supported domain is instants up to the end of UTC year 9999. Expansion stops when each observance is exhausted (DTSTART only, finite RDATEs, COUNT, UNTIL, or a rule that never matches), or at its first onset after 10000-01-04 00:00 UTC, whichever comes first. The guard date matters because an onset early in local year 10000 can fall in UTC year 9999 and must be included. An example is a January 1 fall-back at 00:30 local, `+0200` to `+0100`, which is 9999-12-31 22:30 UTC. The 72-hour guard also covers the civil-time resolver's sampling window. The boundary tests include that case.
2. **Timeline:**
   - **Order:** onsets are sorted by UTC instant, so the source order does not matter.
   - **Ties:** equivalent onsets at the same instant (same offset, DST flag and name) count once. Conflicting ones are an error. Tied earliest onsets must also have the same TZOFFSETFROM, since that sets the offset before them; if they differ, that is an error too.
   - **Dropped onsets:** an onset that changes none of offset, DST flag or name is dropped.
   - **Consistency:** an onset whose TZOFFSETFROM differs from the offset then in force is read with its own TZOFFSETFROM, as the RFC defines. No transition is invented to bridge the two. The spec records this.
3. **Before the first onset:** the earliest onset's TZOFFSETFROM applies, with the DST flag of the opposite observance kind and a numeric abbreviation. It is encoded as a zone type 0 that no transition refers to, so Go uses it whatever the DST heuristic would choose. This follows libical, not dateutil, which uses the first STANDARD observance's TZOFFSETTO. The tests record the difference.
4. **Abbreviations:**
   - **Source:** TZNAME if present; with several TZNAMEs (one per language), the first.
   - **Fallback:** the numeric offset, such as `+0130`.
   - **Limits:** zone types and the abbreviation table stay within TZif's byte limits; exceeding them is an error.
5. **No footer:** every transition is written out explicitly, to the horizon, in TZif version 2 with an empty footer. That is about 16,000 transitions for an ordinary zone, roughly 150 KB of TZif. A POSIX footer would be smaller, but proving it equivalent is hard. It would need exactly one STANDARD and one DAYLIGHT, scalar rule parts, no other future onsets, and care at UTC-year boundaries, because Go chooses footer rules by the query's UTC year and also consults the footer at the last table transition (`zoneinfo.go:178-182`, `:305-315`). It is a possible later optimization, not part of 1.15.0. Times after the horizon keep the last offset.
6. **Identity:**
   - **Per parse:** one parse compiles each definition once and shares that one immutable location among DTSTART, RDATE, EXDATE and PERIOD values. This keeps #41's same-location fast path for sets.
   - **No cache:** there is no cache across parses, so two calendars with different definitions of the same name, parsed at the same time, never mix.
   - **Clone:** preserves the pointer, as for any location.

### 6. Limits (denial of service)

The input is untrusted calendar text. Compiling is bounded by budgets that count work, not just output. The budgets apply only to VTIMEZONE components and their compilation. Text with no VTIMEZONE meets no new limit, so zone-free input, including long ignored properties, parses as today. Parser-wide input limits are a separate denial-of-service question, outside this milestone.

- **Input:** at most N VTIMEZONEs per text, observances per VTIMEZONE, RDATEs per observance, properties per component, and nesting depth.
- **Bytes:** limits on each VTIMEZONE's size, its unfolded line lengths and its observances' RRULE list lengths, checked before any allocation that grows with them: unfolding, TEXT decoding, splitting values and building recurrences. This preprocessing counts toward the aggregate budget too.
- **Observance RRULEs:**
  - **Frequency:** FREQ=YEARLY only. Every producer writes yearly rules, and a yearly rule up to year 9999 scans at most about 2.9 million candidate days. Other frequencies are an error, which is a recorded library choice.
  - **Candidate budget:** the scan also has its own budget, so a sparse rule (such as a BYSETPOS that matches rarely) cannot scan without producing onsets.
- **Onsets:** a cap on generated onsets before duplicates are removed, and on transitions after.
- **Whole parse:** an aggregate budget, so many zones that are each within limits do not add up to unbounded work.
- **Measurement:** the plan sets the numbers and measures compile time and memory for the worst accepted input. Exceeding any budget is an error, never a truncation.

The yearly-only rule is a limit on accepted VTIMEZONEs, so it is part of D-C.

### 7. Writing text back (Kent: D-D)

`String()` writes `TZID=<name>`.

- **Unknown names:** for a name that `time.LoadLocation` cannot load, reading the output alone needs the zone again: from the original text, `Parser.Resolver`, or `ParseVTimezone`.
- **IANA names:** for a definition that shadows an IANA name, re-reading the output alone loads the IANA zone. The Resolver is never asked, so the embedded rules are lost.

**D-D (Kent):**
- **(a) Name only (recommended):** write the name, as today, and document that callers must keep the VTIMEZONE with the text to keep its meaning. `String()` stays a rule/set writer, and its output for text without a VTIMEZONE is byte-identical.
- **(b) Write the VTIMEZONE back:** `Set.String()` writes each VTIMEZONE the set uses before its lines, when the parser compiled it. The round trip is then exact, but the set has to keep each definition, and output with a VTIMEZONE changes shape.

## Testing

- **Golden:** byte-identical occurrences and `String()` against v1.14.0 for all existing golden cases. New golden cases cover the unchanged rows of the compatibility matrix.
- **Matrix:** a red-then-green test for each changed row, including the example above.
- **IANA oracle:** for each IANA zone, write a VTIMEZONE from its transitions over 1970 to 2037 and compile it. Its first observance is an initial onset before 1970 that sets the zone's offset, DST flag and abbreviation in force on 1970-01-01. Compare `Offset`, DST and abbreviation with `time.LoadLocation` from 1970 onward, at each transition, either side of it, and between transitions. The convention for times before the first onset is tested separately.
- **Zone-free limits:** zone-free text beyond each VTIMEZONE limit (a long COMMENT, many ignored properties) still parses, as on v1.14.0.
- **dateutil:** `tzical` as a differential check on hand-built and generated zones (scratchpad venv only). The known differences listed above (before the first onset, UNTIL, `X-` properties) are expected.
- **Producer samples:** Outlook/Exchange Windows-name zones, Google, Apple and `vzic` shapes, written by hand from the published formats. No third-party files are copied in.
- **Edge cases:**
  - an onset at UNTIL and one second after it;
  - observances in a different source order;
  - equivalent and conflicting ties;
  - a TZOFFSETFROM chain mismatch;
  - offsets with seconds, `-0000`, `-000000`, `+2400` and `-240000`;
  - before the first onset, with the first observance STANDARD and with it DAYLIGHT;
  - zone type reuse;
  - tied earliest onsets with different TZOFFSETFROM, in both source orders;
  - the profile boundaries (a jump of exactly 24 hours, as at Apia in 2011, and just over; 72-hour spacing and just under), with gap and fold resolution, BYSETPOS and UNTIL;
  - onsets after the year 2300 and at both horizon ends;
  - finite observances (DTSTART only, RDATE only, COUNT) and a yearly rule that never matches, each compiling successfully;
  - a forward-referenced VTIMEZONE;
  - quoted TZIDs and a leading `/`.
- **Integration:**
  - #41's S1 fast path with VTIMEZONE locations;
  - concurrent parses with different definitions of one name;
  - Clone;
  - DATE RDATE and EXDATE in a VTIMEZONE zone;
  - the Resolver call order unchanged for undefined TZIDs.
- **Go 1.16:** the whole suite on Go 1.16.15.
- **Limits and fuzz:**
  - tests for sparse, impossible, duplicate-heavy, many-zone, long-line and long-list inputs, each under budget;
  - a fuzz target over VTIMEZONE text asserting no panic, and that a compiled location's offsets agree with its observances.

## Out of scope

- Writing VTIMEZONE from a `*time.Location`, unless D-D chooses (b) for parsed definitions.
- Fetching TZURL.
- Reading calendars with several events.
- RFC 7808 properties, beyond ignoring them.
- Years outside 0 to 9999, except that nothing crashes or hangs there.

## Decisions for Kent

- **D-A (entry points):** both the automatic reading and one exported `ParseVTimezone` (recommended); automatic only; or the function only.
- **D-B (precedence):** the text's VTIMEZONE defines its TZID, as RFC 5545 §3.2.19 requires (recommended); or IANA first, as a recorded conformance exception.
- **D-C (accepted zones):** reject VTIMEZONEs outside the library's documented zone profile (offsets within 24 hours of UTC, jumps of at most 24 hours, at most one change in 72 hours) and observance RRULEs other than yearly (recommended); accept them with the documented risk; or widen the resolver.
- **D-D (writing back):** `String()` writes the TZID name only, and callers keep the VTIMEZONE (recommended); or `Set.String()` writes the VTIMEZONEs it compiled.
- **D-E (Lenient and structure):** unbalanced BEGIN/END and multiple candidate components become errors in Lenient mode too (recommended); or Lenient keeps reading them as today. Either way default mode rejects them. This changes some stored text that parses today.
