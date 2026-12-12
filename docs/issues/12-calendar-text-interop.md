# 12: Calendar-text interoperability

Milestone [1.12.0](https://github.com/kentonium3/rrule-go/milestone/6), a minor release. Kent chose it
as the next priority on 2026-12-11 and approved starting the design the same day, together with
Vikunja, which supplies real CalDAV client samples. No public issue exists yet; the plan proposes
issue copy for Kent's sign-off.
Golden baseline: v1.11.1.

**Normative rules:** RFC 5545 §3.1 (content lines: CRLF, folding, case-insensitive names, parameter
handling), §3.2 (parameters, including quoted values and unknown parameters), §3.2.19 (TZID),
§3.3.4 and §3.3.5 (DATE and DATE-TIME), §3.3.10 (RECUR) and §3.8.5 (RDATE and EXDATE).

## What fails today

Measured on main (v1.11.1 library code) on 2026-12-11, through `Parser{}.RRuleSet` and
`Parser{Lenient: true}.RRuleSet`. Both modes behave the same in every row.

| Input | RFC 5545 | Today |
|---|---|---|
| CRLF line endings | §3.1: lines end in CRLF | error: `parsing time "20260101T090000Z\r": extra text` |
| A folded line (CRLF or LF followed by a space or tab) | §3.1: unfold before parsing | error: `bad format COUNT=2` |
| Lower-case names, e.g. `rrule:freq=daily` | §3.1: names are case-insensitive | error: `unknown RRULE property: freq` |
| Lower-case enumerated values, e.g. `FREQ=daily` | §3.1: case-insensitive unless stated | error: `undefined frequency: daily` |
| An unknown parameter, e.g. `DTSTART;X-FOO=bar:…` | §3.2: ignore parameters it does not recognize | error: `DTSTART unsupported parameter` |
| A quoted TZID, e.g. `TZID="America/New_York"` | §3.2: parameter values may be quoted | error: `unknown time zone "America/New_York"` |
| A TZID Go cannot load, e.g. `Eastern Standard Time` | §3.2.19: the TZID names a VTIMEZONE; there is no hook to map it | error: `unknown time zone` |
| `EXDATE;VALUE=DATE:20260102` | §3.8.5.1: DATE values stay DATE | parsed as midnight; `String()` writes `EXDATE:20260102T000000Z` |
| `RDATE;VALUE=DATE:20260110` | §3.8.5.2: DATE values stay DATE | parsed as midnight; `String()` writes `RDATE:20260110T000000Z` |
| `DTSTART;VALUE=DATE` with `BYHOUR=9` | §3.3.10: BYHOUR, BYMINUTE and BYSECOND MUST NOT be specified, and MUST be ignored | accepted in both modes; occurrences at 09:00 UTC |
| `BYSECOND=0,60` | §3.3.10: BYSECOND is 0 to 60 | parsed, then `NewRRule` fails: `bysecond must be between 0 and 59` |

`DTSTART;VALUE=DATE-TIME:…` and a TZID DTSTART with a TZID EXDATE already parse and print back.

## Decisions taken (Kent, 2026-12-11)

- **D17 (b), amended 2026-12-12 by D23.** With a DATE DTSTART, both modes accept BYHOUR, BYMINUTE
  and BYSECOND and ignore them, so the occurrences are the dates. RFC 5545 §3.3.10 says these rule
  parts "MUST NOT be specified" there and that they "MUST be ignored" when they are; this is why
  v1.11.0 left the form out of its rejections. (D17 was first answered as (a), reject in the default
  parser, on a card that wrongly presented (a) as the RFC reading.)
- **D19 (a), 2026-12-12.** The change alters the output of a form Lenient already accepts, so it is
  a named exception to the Vikunja agreement (Lenient evaluates v1.10.0 input identically for all of
  v1.x). Vikunja reports that it alters none of its evaluations today: it strips DTSTART itself and
  passes Lenient only the RRULE text.
- **D18 (a).** BYSECOND=60 is accepted in both modes and produces no occurrences, because Go time
  has no leap seconds. BYSECOND=0,60 behaves like BYSECOND=0. A rule whose only seconds are 60 must
  terminate without occurrences: the plan proves this against the unreachable-set guard from v1.8.3.
- **D24 (a), 2026-12-12.** Any line break (CRLF, LF or CR) followed by one space or tab is a fold, in
  both modes. The only input whose result changes is a set in which an indented line follows a line
  rrule-go ignores (an unknown property or EXRULE): it is now joined to that line. A named exception
  to the Vikunja agreement; Vikunja unfolds CalDAV text itself and is unaffected.
- **D25 (b), 2026-12-12.** A date-only EXDATE (VALUE=DATE, no TZID) excludes every occurrence on that
  date, in the occurrence's zone, when DTSTART has a time. Today it matches nothing. libical and
  ical.js do the same. A named exception to the Vikunja agreement; Vikunja refuses EXDATE on tasks.
- **D26 (a), 2026-12-12.** Adding the resolver field to `Parser` stops unkeyed `Parser{true}`
  literals from compiling; keyed `Parser{Lenient: true}` is unaffected. The changelog gives the
  migration.

## Expected

1. **Content lines.** Every set and rule parse entry point accepts CRLF endings and unfolds lines
   before parsing, in both modes.
2. **Case.** Property names, rule-part names, parameter names and enumerated values (FREQ, WKST,
   BYDAY weekdays, VALUE) are case-insensitive.
3. **Parameters.** Unknown parameters, and X- parameters, are ignored. Known parameters with a value
   the library cannot honor still fail with an error naming them. Quoted parameter values are
   unquoted.
4. **TZID resolution.** A caller-supplied resolver maps a TZID that `time.LoadLocation` cannot load
   to a `*time.Location`. This adds an exported identifier, hence the minor release; the plan
   justifies its shape. Without a resolver, behavior is unchanged.
5. **DATE values.** RDATE and EXDATE with VALUE=DATE stay DATE through parsing and `String()`.
6. **Round trip.** `Set.String()` output parses back to a set with the same occurrences and the same
   `String()`, for every set the parsers accept.
7. **D17 and D18** as decided above.

## Questions the plan must settle

1. **Where to unfold and normalize.** One content-line layer shared by every entry point, or per
   entry point. `StrToROption` and the rule-only paths take an RRULE value, not a content line;
   state what applies to them.
2. **The resolver's shape.** A field on `Parser`, a function argument, or another form, consistent
   with Go 1.16 and the v1.11.0 `Parser` API. How it interacts with `time.LoadLocation` order, the
   error when both fail, and whether `String()` writes the original TZID or the resolved location's
   name. A rule whose TZID came from the resolver must print back to something the same resolver
   parses.
3. **DATE in sets.** How a DATE RDATE or EXDATE is represented without changing exported types, how
   a DATE EXDATE excludes an occurrence, and whether DATE and DATE-TIME values may mix in one set.
4. **Strict versus Lenient.** Which of the new tolerances belong to both modes. Lenient must still
   accept and evaluate identically everything v1.10.0 accepted, apart from the named exceptions
   D19 (time parts ignored with a DATE DTSTART), D24 (an indented line after an ignored line is
   joined to it) and D25 (a date-only EXDATE with a timed DTSTART).
5. **Case-insensitive values that change meaning.** Confirm no value is case-sensitive under the RFC
   (TZID values are case-sensitive names; X- values are opaque).
6. **What stays out.** VTIMEZONE parsing, RDATE PERIOD values, and several RRULEs in one set remain
   out of scope; say so in the spec.

## Inputs

- **Vikunja CalDAV samples.** 23 captured VTODO bodies, from Fantastical for macOS (15) and
  Thunderbird 153.9.0esr (8), held privately by Vikunja and not committed here. All use CRLF. One
  Thunderbird body sends `DTSTART;TZID=America/New_York` with a full VTIMEZONE. None yet carries a
  task RRULE or a folded line; Vikunja has been asked for bodies that do. Any sample copied into
  public test data needs Vikunja's agreement first and keeps its pseudonymization.
- **Vikunja facts (2026-12-11).** Vikunja refuses EXDATE, RDATE and RECURRENCE-ID on tasks, so the
  DATE output change does not reach it. It keeps its own copy of DTSTART and TZID parsing and its own
  upper-casing of rule text, which v1.12.0 should let it remove. CalDAV unfolding stays in Vikunja.
- **python-dateutil 4.0.0** probes in `tools/features/probe/` show what users expect for several
  rows. RFC 5545 decides.

## Compatibility

- **API:** existing exported identifiers and signatures unchanged. New: the TZID resolver. Unkeyed
  `Parser{true}` literals stop compiling (D26 (a)).
- **Golden comparison:** every rule and set gives byte-identical occurrences and `String()` output to
  v1.11.1, apart from the intended changes: input that is rejected today and accepted after; DATE
  RDATE and EXDATE in `String()`; DATE-DTSTART rules with time parts (D17 (b), D19 (a));
  BYSECOND=60; date-only EXDATEs with a timed DTSTART (D25 (b)); and indented lines after ignored
  lines (D24 (a)).
- **Parsing:** acceptance widens in both modes; no form newly fails. Under
  the Vikunja agreement, tell the Vikunja lead the exact changes before the release.

## Likelihood

High for the content-line rows: every CalDAV client sends CRLF, and folding is routine for long
lines. Moderate for TZIDs Go cannot load (Outlook and Exchange use Windows zone names). Low for the
DATE RDATE and EXDATE rows and for BYSECOND=60.
