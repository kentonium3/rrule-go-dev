# 13: Non-ASCII case folding, and RRULE text without a colon

Reported 2026-12-12 by the Vikunja maintainers' review of the v1.12.0 upgrade. No public issue yet.
Patch release v1.12.1, approved by Kent 2026-12-12; released 2026-12-12 (public PR kentonium3/rrule-go#36). Vehicle: kitty-light.
Golden baseline: v1.12.0, through the v1.11.1 comparator in `docs/repro/12-calendar-text-interop`
(see Verification).

**Normative rule:** RFC 5545 section 2 says names, parameters and enumerated values are
case-insensitive. Its ABNF follows RFC 5234 section 2.3, where case-insensitivity applies to
US-ASCII letters only. RFC 5545 section 3.1: a content line is
`name *(";" param) ":" value`, so the colon is required.

## 1. Non-ASCII letters fold into keywords

Measured on v1.12.0, both parsing modes, every entry point:

| Text | v1.11.1 | v1.12.0 |
|---|---|---|
| `FREQ=DAıLY;COUNT=2` (U+0131 dotless i) | `undefined frequency: DAıLY` | accepted as DAILY |
| `FREQ=WEEKLY;BYDAY=ſU;COUNT=2` (U+017F long s) | `undefined weekday: ſU` | accepted as SU |
| `FREQ=DAILY;UNTıL=20270105T000000Z` | `unknown RRULE property: UNTıL` | accepted as UNTIL |
| `FREQ=DAILY;COUNT=2;DTſTART=…` | `unknown RRULE property: DTſTART` | accepted as DTSTART |

**Cause.** v1.12.0 made names and values case-insensitive with `strings.ToUpper`. Unicode case
mapping turns U+0131 into `I` and U+017F into `S` (the only two non-ASCII runes Go upper-cases
to ASCII, checked over every rune), so text that is not a keyword becomes one. The same applies to property names, parameter names and VALUE.

**Chain and likelihood.** It needs one of a few lookalike letters inside rule text. No calendar
client writes them. The realistic source is hostile or corrupted input, which is accepted as a
valid rule instead of being rejected. It does not crash or hang. Low likelihood, but it breaks
the RFC and the rule that every change from v1.11.1 is listed, so it is in scope.

**Fix.** Fold ASCII letters only (`a`-`z` to `A`-`Z`) wherever v1.12.0 upper-cases names,
parameter names or values to recognise them. The sites, in `str.go`: rule-part names and the
FREQ, WKST, BYDAY, UNTIL and DTSTART values (`strToROptionWithLenient`); the VALUE parameter and
date values (`parseDates`, `parseDtStart`); property names (`splitContentLine`); parameter names
(`paramParts`); and the RRULE name in single-rule text (`ruleText`, now an ASCII-only
comparison). The two `bad format` messages in `splitContentLine` only print an unparseable line,
as v1.11.1 did, and keep `strings.ToUpper`. TZID values are never folded.

**Result.** A name or value containing U+0131 or U+017F is no longer a keyword. It behaves as
any other unrecognised name or value does in v1.12.0:
- an unknown rule part or value is rejected (`unknown RRULE property: UNTıL`,
  `undefined frequency: DAıLY`, `undefined weekday: ſU`);
- an unknown parameter is ignored, as RFC 5545 requires, so `DTSTART;TZıD=America/New_York:…`
  is read in the default location;
- an unknown property in set text is ignored, as `DTéSTART:` is in v1.11.1 and v1.12.0.
  (v1.11.1 rejected `DTſTART:` before any DTSTART line, but only because it upper-cased the
  whole line and garbled the name; after a DTSTART line it ignored it.)
- `VALUE=DATE-TıME` is an unsupported VALUE.

**Diagnostics.** ASCII input keeps v1.12.0's results and error texts exactly; for example
`FREQ=bogus` still reports `undefined frequency: BOGUS`. A rejected value that contains
non-ASCII letters prints them as written instead of Unicode-upper-cased: `FREQ=é` reports
`é` (v1.12.0 printed `É`).

## 2. An RRULE line without a colon

`RRULE;FREQ=DAILY;COUNT=2` has no colon, so it has no value; the text after the semicolon is
read as parameters.

| Entry point | v1.11.1 | v1.12.0 | v1.12.1 (Kent, 2026-12-12) |
|---|---|---|---|
| Set text, default parsing | accepted | accepted | rejected: non-conforming |
| Set text, `Lenient` | accepted | accepted | accepted (as v1.11.1) |
| Single-rule text (`StrToRRule`, `StrToROption…`, `Parser.ROption`, `Parser.RRule`), both modes | `wrong format` | accepted | `wrong format` (as v1.11.1) |

**Cause.** `propertyValue` returns the text after the name when no colon follows the
parameters: "as earlier versions passed it on". That matched v1.11.1's set parser, but v1.12.0
also routes single-rule text through it.

**Fix.** `propertyValue` reports a missing colon to its callers instead of passing the text on.
Quote errors are lexed first and keep precedence: `RRULE;X-A="a:FREQ=DAILY` still reports
`RRULE: unterminated quoted parameter value`. A quoted colon is not a separator
(`RRULE;X-A="a:b";FREQ=DAILY` has no colon); a colon after quoted parameters is
(`RRULE;X-A="a:b":FREQ=DAILY` is valid).
- Single-rule entry points, both shapes (one RRULE line in `ruleText`; DTSTART plus RRULE lines
  in the multi-line branch of `strToROption`), both modes: `wrong format`, v1.11.1's text. This
  includes `RRULE;X-A=1;FREQ=…`, which v1.12.0 reports as `unknown RRULE property: X-A`.
- An RRULE value in set text that itself starts with `RRULE;` (`RRULE:RRULE;FREQ=DAILY`) is
  single-rule text to the inner parse: `wrong format` in both modes, as v1.11.1 (v1.12.0
  accepted it; found in the pre-merge review).
- Set text, `Lenient`: the legacy reading, as v1.11.1: the text after the name is parsed as the
  rule, so `RRULE;FREQ=DAILY;COUNT=2` is accepted and `RRULE;X-A=1` still fails with
  `unknown RRULE property: X-A`.
- Set text, default parsing: the legacy reading first. If it fails, its error is returned
  unchanged (v1.11.0's convention: errors earlier versions raised keep their text and do not
  wrap). If it succeeds, the line fails with
  `invalid RRULE line "<line>": RRULE has no ':' before its value (RFC 5545 section 3.1)`,
  wrapping `ErrNonConformingRule`, so the strict-then-lenient fallback still works.
  `conformanceError` gains a section, defaulting to 3.3.10 so every existing text is unchanged,
  and the `ErrNonConformingRule` doc comment names section 3.1 for this case.
- EXRULE is unchanged: it is ignored, and its legacy check keeps the legacy reading and its
  case-sensitive keys.

This narrows what default parsing accepts in set text. The Vikunja lead is told before release
(their filter refuses such text already).

**Out of scope, for Kent.** DTSTART, RDATE and EXDATE lines without a colon
(`DTSTART;20270101T090000Z`) are accepted by both v1.11.1 and v1.12.0 in every mode. They break
the same RFC rule. Rejecting them in default parsing would be a separate decision.

## Acceptance

- Each row of section 1 behaves as in the Result list, in both modes, at every entry point:
  the single-rule shapes, `StrToRRuleSet`, `StrSliceToRRuleSet…`, `Parser.RRuleSet` and
  `RRuleSetFromLines`, plus WKST, parameter names, VALUE, property names and RDATE/EXDATE values.
- `freq=daily`, `byday=su` and the other ASCII lower-case forms still parse (v1.12.0 behaviour).
- The section 2 table holds for every entry point and mode.
- A test fails on v1.12.0 before each fix.
- Every other input behaves exactly as v1.12.0: occurrences, `String()` output and error texts.

## Verification

- New unit tests, red on v1.12.0 first.
- New rows in `docs/repro/12-calendar-text-interop/corpus-content-lines.json` for both
  problems. The comparator still compares against v1.11.1: the new section 1 rows and the
  single-rule section 2 rows must equal v1.11.1 without an override, and the default-mode set
  row gets an override. Because v1.12.0 passes this comparator with the same 73 overrides,
  passing it again proves every existing corpus row is unchanged from v1.12.0.
- `FuzzParseContentLines` keeps its ASCII, TZID, quote and EXRULE exclusions and runs for
  60 s on the machine's Go (1.27); Go 1.16.15 runs the unit tests.
- `go test ./...`, `-race`, `go vet`, gofmt, Go 1.16.15, changelog check.

## Changelog

`### Fixed` in Unreleased:
- non-ASCII letters no longer fold into keywords;
- single-rule text without a colon is rejected again, as in v1.11.1.

`### Changed`:
- default set parsing rejects an RRULE line without a colon; `Lenient` still accepts it;
- a rejected value with non-ASCII letters prints them as written.

Design reviewed 2026-12-12 by Codex (gpt-6.1-sol, read-only): four major and two minor findings,
folded in above. The named point-cut agents are not available in this session.

## Review record

Vehicle: kitty-light. Implemented by Claude Opus 5.5 (claude-opus-5-5). Both review
checkpoints were run by Codex (gpt-6.1-sol, read-only), a different vendor's model, on
2026-12-12. The named point-cut agents were not available in this session.

- Post-plan (design) review: four major and two minor findings, all folded into this brief.
- Pre-merge review, round 1: one major and one minor finding. The major one, `RRULE:RRULE;FREQ=…`
  in set text, was resolved by documenting and testing it: the patch gives v1.11.1's result.
  The minor one was fixed in MIGRATION.md.
- Pre-merge review, round 2: no findings.

Evidence: the new tests fail on v1.12.0. Unit, `-race`, Go 1.16.15 and `go vet` pass. The
golden comparator passes against v1.11.1 with 75 overrides (73 plus two). `FuzzParseContentLines`
passed a 60 s run (18.4M executions).
