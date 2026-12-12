# Research: calendar-text interoperability (v1.12.0)

Measured on the mission branch, whose library code equals v1.11.1, on 2026-12-12 unless stated.
Each entry gives the decision, the rationale and the alternatives considered.

## R-1 Where line handling applies, and the entry-point list

**Decision.** A single unexported content-line reader handles line endings, folding, names,
parameters and quoting for every text entry point. That is the four `Parser` methods, the six
`StrTo*` rule and set functions that delegate to `Parser{}`, and the helpers `StrToDtStart`,
`StrToDates` and `StrToDatesInLoc`. The helpers keep their signatures and use no resolver.

**Rationale.** The spec asks for every parse entry point (FR-001). Since v1.11.0 the `StrTo*`
functions delegate to `Parser{}`, so one reader gives every path the same behaviour by
construction. The rule-only entry points (`ROption`, `RRule` and the `StrToROption` functions)
take one RRULE value or a DTSTART line plus an RRULE line. Line endings and case apply to them.
Unfolding applies too: their two-line form is a pair of content lines, and a fold in a one-line
value is joined before the value is split. This settles the spec's assumption on the entry-point
list.

**Alternatives.** Normalising only in `RRuleSet` would leave `ROption` and `RRuleSetFromLines`
failing on the same text (rejected). Exporting a public unfolding helper adds API that C-001 does
not authorise (rejected).

## R-2 Line endings and folding

**Decision.**
- CRLF, LF and bare CR all end a line.
- A line break followed by one space or one horizontal tab is removed together with that one
  character (RFC 5545 §3.1). Any further whitespace stays in the value.
- Whitespace at the start and end of each logical line is still trimmed, as `processRRuleName`
  does today.
- Empty logical lines are still an error in sets, as today.
- In `RRuleSetFromLines`, each element is one or more physical lines. An element that begins with
  a space or tab continues the previous element, by the same rule.

**Measured.** Indented RRULE, DTSTART, RDATE and EXDATE lines fail today in both modes, for example
`invalid RRULE line "    RRULE:FREQ=DAILY;COUNT=2": unknown RRULE property: ULE:FREQ`. The set
parser takes the name from the trimmed line but slices the value from the untrimmed one. An
indented line that rrule-go ignores, an unknown property or an EXRULE, does parse today, because
it is skipped.

**D24** (whether an LF line break folds). Options were (a) every line break in both modes;
(b) CRLF always, LF only when the next line does not begin with a property name; (c) CRLF only.
*Resolved 2026-12-12 (Kent):* (a).

- Under (a), the only input whose result changes is a set in which an indented line that rrule-go
  ignores follows another line. That line now joins the one before it. The join can't change a
  result silently: the joined text either fails to parse (a count, weekday, time or date with text
  appended) or is itself an ignored line. This is the second named exception to the Lenient
  agreement.
- Vikunja unfolds CalDAV text itself before calling rrule-go, so it's unaffected.
- (b) keeps the Lenient agreement intact but adds a heuristic. A TZID folded at a word boundary
  (`TZID=America/New_` then ` York:…`) would then read as two lines in Lenient mode and fail.
- (c) misses text whose line endings were already converted to LF, which is common once text has
  passed through other software.

## R-3 Names, values and case

**Decision.**
- Property names (DTSTART, RRULE, EXRULE, RDATE, EXDATE), parameter names (TZID, VALUE and every
  other parameter) and RRULE rule-part names are case-insensitive.
- In values, the whole RRULE value is upper-cased before it is split.
- The VALUE parameter's value is compared case-insensitively.
- DATE and DATE-TIME text is upper-cased, so `T` and `Z` are accepted in lower case.
- TZID values and unknown or X- parameter values keep their case. TZID values are names looked up
  case-sensitively; X- values are opaque.

**Rationale.** RFC 5545 §2 says names and enumerated values are case-insensitive (FR-003,
FR-004). Every RRULE rule-part value is a number, an enumerated token or a date-time, so
upper-casing is exact. This includes rrule-go's inline `DTSTART=` extension, which cannot carry a
TZID.

**Compatibility.**
- Every lower-case form fails today, for example `unknown RRULE property: freq` and
  `undefined frequency: daily`. Accepting it widens acceptance and changes nothing v1.10.0
  accepted.
- `strings.ToUpper` returns its argument unchanged when there is nothing to change, so upper-case
  input costs no allocation.
- Conformance messages quote the upper-cased text. For input that is already upper case, that's
  identical to today's text.

## R-4 Parameters and quoting

**Decision.**
- A parameter list is read with RFC 5545 §3.1's grammar. A value may be a quoted string, which may
  contain `;`, `:` and `,`. The property value starts at the first colon outside quotes.
- Quoted values are unquoted (FR-006).
- On DTSTART, RDATE and EXDATE, only TZID and VALUE are honoured. Every other parameter is ignored,
  including X- and unknown IANA names (FR-005).
- VALUE accepts DATE and DATE-TIME. Any other value, such as PERIOD, fails with an error that
  names it. RDATE PERIOD values are out of scope (C-003).
- A repeated TZID or VALUE parameter keeps today's handling in both modes: the last TZID wins,
  and each VALUE is checked. Today both date parsers accept, for example,
  `RDATE;TZID=UTC;TZID=UTC:20260101T090000`, so rejecting it would narrow Lenient. *Revised
  2026-12-12 after post-plan review finding 2; the first draft rejected repeats.*
- A parameter on an RRULE or EXRULE line is ignored, as on any other property.

**Compatibility.** Today an unknown parameter fails (`DTSTART unsupported parameter`), and so does
a quoted TZID (`unknown time zone "America/New_York"`). Today's RDATE and EXDATE parser splits on
every colon, so a TZID containing a colon fails. All of these widen acceptance.

## R-5 TZID resolver (D22 (a))

**Decision.** Add this API:

```go
type TZIDResolver interface {
    ResolveTZID(name string) (*time.Location, error)
}
type TZIDResolverFunc func(name string) (*time.Location, error)
func (f TZIDResolverFunc) ResolveTZID(name string) (*time.Location, error)
```

and a field `Resolver TZIDResolver` on `Parser`. The contract is in
[contracts/parser-api.md](contracts/parser-api.md).

- Order: `time.LoadLocation(name)` first, then the resolver if loading fails (FR-007). A name Go
  can load is never passed to the resolver, so a resolver can't change any result that parses
  today.
- Failures:
  - With no resolver, the error is exactly today's.
  - If the resolver fails, the error names the TZID and includes both causes.
  - If the resolver returns a nil location with a nil error, the error names the TZID.
- The resolver is consulted for each TZID occurrence; rrule-go caches nothing.
- The location is used for evaluation, and the name as read is kept for output (R-6).
- On output, a TZID value containing `;`, `:` or `,` is written as a quoted string (RFC 5545
  §3.1.1), so `TZID="Custom:East"` round-trips. A loadable name never contains these characters,
  so today's output is unaffected. *Added after post-plan review finding 5.*

**Unkeyed literals (post-plan review finding 9).** Adding any field to `Parser` stops an unkeyed
literal such as `rrule.Parser{true}` from compiling; `rrule.Parser{Lenient: true}` is unaffected.
Go's compatibility promise excludes unkeyed struct literals of imported types, and `go vet`'s
composites check flags them. `Parser` shipped in v1.11.0 on 2026-12-07, and Vikunja uses the
keyed form. AGENTS.md rule 3 asks for source compatibility, so this needs Kent's explicit
acceptance. That is decision D26; the alternative is a separate type that wraps `Parser`.
*Resolved 2026-12-12 (Kent):* D26 (a), accept, with a changelog entry giving the keyed migration.

**Rationale.** Kent chose an interface field (D22 (a), 2026-12-11). A struct with an interface
field is still a comparable type, so the zero value and `Parser{Lenient: true}` stay comparable.
Comparing two Parsers whose resolvers hold the same non-comparable dynamic type, such as a
`TZIDResolverFunc`, panics at run time, as Go defines for interface comparison. The documentation
says so. Nothing in the library compares Parsers.

**Alternatives.** A function-typed field was rejected by D22: it makes `Parser` non-comparable at
compile time. A package-level registry was rejected because it is global mutable state and races
across callers. A `WithResolver` constructor adds API without adding power.

## R-6 Keeping the TZID as read, and DATE values

**Decision.**
- `parsedTime` gains the TZID text, set only when the name came from the resolver. Output writes
  that text, quoted where R-5 says, instead of `Location().String()`. Names Go loads keep today's
  output exactly (FR-008).
- `Set` gains two unexported slices, `rdateParsed` and `exdateParsed`, parallel to `rdate` and
  `exdate`, each holding a `*parsedTime` or nil.
  - The parser fills them: the form (DATE, UTC, floating, TZID) and the TZID text.
  - The public `RDate`, `ExDate`, `SetRDates` and `SetExDates` add nil entries.
- `Recurrence()` changes the text of exactly two kinds of entry, each only when its metadata is
  valid for the stored time (`parsedTime.valid`):
  - a DATE value read **without** a TZID is written `RDATE;VALUE=DATE:20260101` (FR-009);
  - a DATE-TIME value whose TZID came from the resolver is written with the name as read.

  The precise table, including a DATE value whose TZID came from the resolver, is in
  [data-model.md](data-model.md). Metadata records whether any TZID was read, which is separate
  from the resolver name (review 2, findings 1 and 2).

  Every other entry is written by `timeToRFCDatetimeStr` exactly as today. That includes
  `TZID=UTC` values (written `…Z`), floating values (written in their evaluation location), DATE
  values given a TZID (written as a midnight date-time in that zone), and entries from the public
  setters. Each value keeps its own line, as today. *Revised 2026-12-12 after post-plan review
  findings 1 and 6.* The first draft preserved every form's spelling. That changed today's bytes
  for UTC and floating values, and it dropped the zone of
  `RDATE;VALUE=DATE;TZID=America/Denver:20180223`, which `TestRDateValueDateStr` pins as midnight
  Denver.
- Evaluation is unchanged: a DATE value is still midnight in the set's location.

**Rationale.** Parallel unexported slices change no exported type and no method signature. The
validity check covers callers who modify a returned slice or the time. Writing per value keeps
today's one-line-per-value output, so sets without DATE values print byte-identically.

**Mixed lists.** A list may mix DATE and DATE-TIME values when VALUE is absent; each value takes
its own form from its length. Under VALUE=DATE-TIME (or no VALUE), an 8-character value is still a
DATE, as v1.11.1 parses it, and is now written as DATE. Under VALUE=DATE, a date-time value is
accepted, as v1.11.1 accepts it, and is written with its own form.

**Alternatives.** Changing `rdate` to a struct slice would alter what `GetRDate` returns
(rejected). Keeping DATE as a midnight date-time is today's round-trip defect (rejected).

## R-7 DATE EXDATE matching (FR-010)

**Measured.**
- With a DATE DTSTART, a DATE EXDATE already excludes its date: both are midnight in the set's
  location.
- With a DATE-TIME DTSTART, `EXDATE;VALUE=DATE:20260102` excludes nothing in either mode.

**Prior art, read 2026-12-12.**
- libical's `icalproperty_recurrence_is_excluded` compares date-only when the EXDATE is a DATE.
- ical.js `_compare_special` strips the occurrence's time when the EXDATE is a DATE, comparing
  the occurrence's own calendar day.
- python-dateutil compares exact datetimes.

RFC 5545 §3.8.5.1 says the EXDATE value type SHOULD match DTSTART's. It does not define the
mismatched case.

**D25.** Whether a DATE EXDATE excludes the timed occurrences on that date when DTSTART is a
DATE-TIME: (a) exact instant, as today; (b) every occurrence on that calendar date in the
occurrence's zone, a third named Lenient exception. *Resolved 2026-12-12 (Kent):* (b).

- **(b)** Exclusion compares the occurrence's civil date in its own location with the DATE
  value's civil date. "DATE" means a VALUE=DATE value read without a TZID, the same
  classification output uses, so the behaviour survives a round trip. A DATE value given a TZID
  stays a midnight instant, as today (review 2, finding 2). It applies to RRULE and RDATE occurrences alike. The writer's intent is
  unambiguous, and the two most widely used calendar libraries behave this way. Vikunja refuses
  EXDATE on tasks, so it's unaffected.
- **(a)** FR-010 holds only for DATE starts, and the timed case is documented as a known limit.

## R-8 Time parts on a DATE start (FR-012, FR-013; D17 (b), D19 (a), D23)

**Decision (revised 2026-12-12 after post-plan review findings 3, 7 and 8).**
- Ignoring happens at **evaluation**, not at parse time. The parser and `ROption` keep BYHOUR,
  BYMINUTE and BYSECOND exactly as today, with the same syntax checks, ranges and errors in each
  mode. `buildRRule` leaves them out of its evaluation copies when the options' parsed start is a
  DATE. That holds whether DTSTART was inline, on its own line or shared by a set, because all
  three paths set the parsed-start metadata.
- `String()` writes the parts back as read. Output is byte-identical to v1.11.1 for these rules,
  and the round trip holds: the default parser accepts the form, so the printed text parses to the
  same rule.
- "Ignored" means the rule evaluates as if the parts were absent:
  - For DAILY and coarser frequencies, the occurrences are the dates, at midnight in the set's
    location.
  - For HOURLY, MINUTELY and SECONDLY, they are what the same rule without the parts gives today,
    for example 00:00 then 01:00 for HOURLY. RFC 5545 defines no other reading.
  - A BYSETPOS whose only companion was a time part selects from the remaining set. Both cases
    are tested explicitly.

**Why at evaluation.** The first draft cleared the parts in the parser, which had three faults:
- It printed a BYSETPOS alone (from `FREQ=DAILY;BYSETPOS=1;BYHOUR=9`), which the strict parser
  rejects on reparse (finding 3).
- It narrowed `Parser{Lenient: true}.ROption`. That call accepts a DATE-start `BYHOUR=25` today,
  because only `NewRRule` rejects the value (finding 7).
- It claimed midnight-only occurrences for sub-daily frequencies (finding 8).

**Compatibility.**
- The D19 exception changes only the occurrences of rules that `NewRRule` builds from a DATE start
  with time parts. Parsing, `ROption` and `String()` are unchanged.
- An out-of-range value still fails in `NewRRule` exactly as today.

**RFC.** §3.3.10: these parts "MUST NOT be specified" with a DATE DTSTART, and "MUST be ignored"
when they are. Echoing the caller's text in `String()` keeps the library from rewriting stored
rules. The changelog notes that the parts have no effect.

**Scope.** Options built in code carry no DATE form and are untouched. An `ROption` copied from a
parse keeps its metadata, as v1.9.0 designed.

## R-9 Leap second (FR-014, D18)

**Decision.**
- `NewRRule`'s range check accepts BYSECOND=60, which also makes Lenient accept it.
- The evaluation copy of BYSECOND omits 60, so 60 never builds a time. Go's `time.Date` would
  otherwise normalise 60 into the next minute and produce a wrong occurrence.
- A rule whose BYSECOND is non-empty and contains only 60 is marked as having no occurrences.
  Its iterator ends at once, before the generation loop, so the v1.8.3 unreachable-set guard is
  never reached.
- `OrigOptions` keeps 60, so `String()` writes it back.
- Error text for 61 and above stays `bysecond must be between 0 and 59`. That is v1.10.0's text,
  which the strict parser already uses for its 0–60 range.

**Compatibility.** Every BYSECOND=60 input fails today in both modes, so the change only widens
acceptance. Callers building `ROption` directly also gain 60.

**Precedence with R-8.** The R-8 step runs first. When the start is a DATE, BYSECOND is ignored
whole, 60 included, so `DTSTART;VALUE=DATE:20260101` with `FREQ=DAILY;COUNT=2;BYSECOND=60` gives
two dates, not none. Tests cover this in both modes and after rebuilds (review 2, finding 3).

## R-10a Round-trip scope (FR-011)

Post-plan review finding 4 showed that "every set the parsers accept" can't hold literally:
- A set with no DTSTART is anchored at `time.Now()` when built. Its text carries no anchor, so a
  reparse later gives different occurrences.
- A set that holds only ignored lines prints empty text, which `RRuleSet` rejects as
  `empty string`.
- Text parsed with a non-UTC `defaultLoc`, or with a resolver, needs the same context to reparse.

**Decision.** The round trip is checked and promised for every accepted set that:
- has a DTSTART;
- prints non-empty text;
- is reparsed by the same `Parser` (mode and resolver) with the same `defaultLoc`.

Sets without a DTSTART are compared on their unanchored `String()` only, as the 09 driver already
records it. This is a scoping of FR-011's wording, not a change to it. *Confirmed 2026-12-12 (Kent),
provided it holds to RFC 5545.* It does: the RFC defines a recurrence set from its DTSTART (§3.8.5.3),
so a set without one has no RFC meaning to preserve; floating and date values (§3.3.4, §3.3.5 form 1)
are read in the reader's local zone, so the same `defaultLoc` is what the RFC itself assumes; and
emitted text stays RFC content lines in every case. FR-011 and story 3 are amended to match.

## R-10 Golden comparison and corpora (NFR-001, SC-001 to SC-004)

**Decision.** The round-trip pass checks the scope in R-10a. Add `docs/repro/12-calendar-text-interop/`, reusing the 09 driver and the 10
comparator pattern: candidate against the published v1.11.1, default and Lenient builds, and every
earlier corpus. It also adds:
- `corpus-content-lines.json`:
  - the brief's table rows, written with LF, CRLF, bare CR, folded (CRLF and LF), lower case,
    X- and unknown parameters, and quoted values;
  - resolver rows;
  - DATE RDATE and EXDATE;
  - DATE-start time parts;
  - BYSECOND=60 for every frequency, with COUNT, with UNTIL and with neither;
  - indented ignored lines (D24).
- `overrides.json`: every intended difference with its reason and exact expected result.
- A round-trip pass: parse, `String()`, parse again, then compare occurrences and the second
  `String()` for every accepted row of every corpus (SC-003).

The resolver rows use a fixed in-harness resolver; the baseline has no resolver and must fail on
them. Pass rules are as in the 10 README: unlisted rows byte-identical; listed rows equal their
override and differ from the baseline.

**Samples.** Vikunja's CalDAV samples stay outside the repository (C-005). SC-002 runs as a
private check that reads them in place and records only counts and pass or fail in the evidence.
If the lead later agrees to a pseudonymised copy, it moves into the corpus.

## R-11 Performance (NFR-002)

**Decision.** A fast path: when the input contains no `\r`, no line break followed by space or
tab, no lower-case ASCII letter in names, rule parts or enumerated values, and no `"`, the reader
splits exactly as today and allocates nothing extra. Interleaved runs of `BenchmarkParse`
(parse_bench_test.go) against v1.11.1 must show at most 10% slower time per operation. New
benchmark cases cover the slow path, but they have no baseline to compare against.

## R-12 Fuzzing (NFR-003)

**Decision.** Add `FuzzParseContentLines`. It mutates line endings, folds, case, parameters and
quotes over seed sets, in both modes and through all entry points, and asserts four things:
- no panic or hang;
- the CRLF form equals the LF form, and a folded form equals the unfolded form;
- lower case equals upper case, except in TZID values;
- for accepted input, the round trip of R-10.

It runs for 60 s. The existing fuzz targets stay green.

## R-13 Release notes and the Vikunja notice (FR-015, C-004)

The changelog lists:
- each acceptance widening;
- the resolver;
- the DATE output change;
- the two RFC rules;
- D24's and D25's outcomes, with the Lenient exceptions named.

The exact list goes to the Vikunja lead before the release, as C-004 requires.
