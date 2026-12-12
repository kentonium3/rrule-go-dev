# 13: Non-ASCII case folding, and RRULE text without a colon

Reported 2026-12-12 by the Vikunja maintainers' review of the v1.12.0 upgrade. No public issue yet.
Patch release v1.12.1, approved by Kent 2026-12-12. Vehicle: kitty-light.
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
parameter names or values to compare them. Error texts that print upper-cased input keep their
v1.11.1 form. Text with non-ASCII letters then fails exactly as in v1.11.1, with v1.11.1's text.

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

**Fix.**
- Single-rule entry points: an RRULE line with parameters and no colon outside quotes fails
  with v1.11.1's text, `wrong format`, in both modes. This includes
  `RRULE;X-A=1;FREQ=…`, which v1.12.0 reports as `unknown RRULE property: X-A`.
- Set text, default parsing: such a line fails with
  `invalid RRULE line "<line>": RRULE has no ':' before its value (RFC 5545 section 3.1)`,
  wrapping `ErrNonConformingRule`, so the documented strict-then-lenient fallback still works.
- Set text, `Lenient`: accepted as in v1.11.1, keeping the Lenient promise.
- EXRULE is unchanged: it is ignored, and its legacy check keeps v1.11.1's behaviour.

This narrows what default parsing accepts in set text. The Vikunja lead is told before release
(their filter refuses such text already).

**Out of scope, for Kent.** DTSTART, RDATE and EXDATE lines without a colon
(`DTSTART;20270101T090000Z`) are accepted by both v1.11.1 and v1.12.0 in every mode. They break
the same RFC rule. Rejecting them in default parsing would be a separate decision.

## Acceptance

- Each row of section 1 fails in both modes at every entry point, with v1.11.1's error text.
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
- `FuzzParseContentLines`: its lower-case invariant applies to ASCII text only, and still holds.
- `go test ./...`, `-race`, `go vet`, gofmt, Go 1.16.15, changelog check.

## Changelog

`### Fixed` in Unreleased:
- non-ASCII letters no longer fold into keywords;
- single-rule text without a colon is rejected again, as in v1.11.1.

`### Changed`:
- default set parsing rejects an RRULE line without a colon; `Lenient` still accepts it.
