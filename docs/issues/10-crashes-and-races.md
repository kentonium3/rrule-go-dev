# 10: Year-0 DTSTART panic, and data races in concurrent iteration

GitHub issues: kentonium3/rrule-go#27 (public, P1) and kentonium3/rrule-go#28 (public, P2).
Milestone 1.11.1, a patch release. Slotted by Kent 2026-12-07; the mission was approved the same day.
Golden baseline: v1.11.0.

**Normative rules:** RFC 5545 §3.3.10 (RECUR) for what a rule produces. Go's `time` package for the
calendar: year 0 is a valid proleptic Gregorian year, and the parser accepts it.

## #27: a rule starting in year 0

Measured on v1.11.0, DTSTART `00000101T000000Z`, `COUNT=3`:

| FREQ | v1.11.0 |
|---|---|
| MONTHLY | panic: `index out of range [0] with length 0` |
| WEEKLY | panic: `index out of range [1] with length 0` |
| YEARLY | 0001-01-01, 0002-01-01, 0003-01-01: year 0 is skipped |
| DAILY | 0000-01-01, 0000-01-02, 0000-01-03: correct |

**Cause.** The iterator rebuilds its per-year tables when the year changes:
`if year != info.lastyear` in `rrule.go`. `lastyear` starts at its zero value, 0. So in year 0 the
tables are never built, and the monthly and weekly paths index empty slices. teambition/rrule-go#74
proposes a fix for the original project. It is prior art only; check it, don't trust it.

**Expected.** Every frequency produces occurrences from a DTSTART in year 0, as DAILY does. That
includes YEARLY, whose output changes deliberately.

**Likelihood.** Low for real calendars, but any service that evaluates user-supplied rules can be
crashed with one accepted rule. That puts it in scope (AGENTS.md design guardrails).

## #28: concurrent iteration of one RRule or Set

`go run -race` on v1.11.0 reports four races when one `Set` and one `RRule` are each iterated from
several goroutines at once. There are two causes:

- `Set.Iterator` sorts the set's own RDATE and EXDATE slices in place
  (`sort.Sort(timeSlice(set.rdate))` in `rruleset.go`). Concurrent iterations write the same slice.
  A single iteration also reorders what `GetRDate()`, `GetExDate()` and `String()` return afterwards.
- When an `RRule` iterator finishes, it writes the occurrence count into the rule's unexported `len`
  field (`iterator.ii.rrule.len = iterator.total`). Nothing reads that field.

**Expected.** Iterating does not modify the rule or the set. Concurrent iteration of an unchanged
rule or set is race-free. The getters and `String()` keep the order the caller gave. That is a
deliberate change from v1.11.0 only after an iteration; the public #28 text states it.

**Out of scope.** Concurrent iteration while another goroutine *modifies* the rule or set (for
example `RDate()` during `All()`). That is ordinary unsynchronised mutation, which the caller must
guard. Documenting the guarantee is in scope.

**Likelihood.** Moderate. Parsing a rule once and evaluating it from several request handlers is a
common pattern, and nothing in the API says it is unsafe.

## Compatibility

- **API:** no change to exported identifiers or signatures.
- **Golden comparison:** every rule gives byte-identical occurrences and `String()` output to v1.11.0,
  apart from the two intended changes. Those are year-0 DTSTARTs, and set getter or `String()` order
  after an iteration.
- **Parsing:** what is accepted or rejected is unchanged, so the Vikunja notice agreement is not
  triggered.
