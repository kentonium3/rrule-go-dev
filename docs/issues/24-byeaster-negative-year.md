# 24: BYEASTER panics for a DTSTART before year 0

Public issue kentonium3/rrule-go#61, found 2026-12-18 by the randomized differential test written
for #41. Kent approved it for v1.14.0 as a kitty-light patch on 2026-12-18.
Golden baseline: v1.13.0, through comparator 12 (`docs/repro/12-calendar-text-interop`).

## Defect

A rule with BYEASTER whose DTSTART year is negative panics with an integer divide by zero in
`easter()` (`util.go`). It happens on ordinary iteration: `All`, `Iterator` and the query methods.

```go
r, _ := rrule.NewRRule(rrule.ROption{Freq: rrule.YEARLY, Count: 2, Byeaster: []int{0},
	Dtstart: time.Date(-99, 1, 1, 0, 0, 0, 0, time.UTC)})
r.All() // panic: runtime error: integer divide by zero
```

**Cause.** `easter()` is the anonymous Gregorian algorithm, written for non-negative years. Go's
`/` and `%` truncate toward zero, so for a negative year the intermediate `h` can be −1. Then
`29/(h+1)` divides by zero. In the years −1000 to −1, 37 years panic, and many others return dates
that are not the proleptic Gregorian Easter (12 happen to be right, such as −960 and −216).

**Chain and likelihood.** Text can't express a negative year (RFC 5545 years have four digits),
and year 0 from text works. So the panic needs a program that builds a DTSTART before year 0 and
also uses BYEASTER. That makes it rare, but it is a panic on input the library accepts, so it is
in scope (AGENTS.md rule 5).

## Fix

Gregorian Easter repeats every 5,700,000 years. This formula has exactly that period: adding
5,700,000 leaves `g` unchanged, raises the `h` numerator by 24,510 (a multiple of 30) and the `j`
numerator by 7,082,250 (a multiple of 7). The period is a multiple of 400, so leap years and
weekdays repeat too. Returning the month and day in the original year therefore gives the right
`YearDay()` in Go's proleptic calendar.

For a negative year only:

```go
mapped := year % 5700000
if mapped < 0 {
	mapped += 5700000
}
```

Compute the month and day from `mapped`, and return them in the original year. Don't use the
`pymod` helper: its `r*b < 0` check overflows a 32-bit int with this modulus (year −377 gives
−377). Don't negate or take an absolute value, which fails at the minimum int. Every later
intermediate for `mapped` fits a 32-bit int. Years 0 and above take the existing path unchanged,
so their results are byte-identical.

**Checked in a probe before planning.**
- The formula matches python-dateutil's Gregorian Easter for every year from 1 to 9999.
- The formula repeats with period 5,700,000 for years 0 to 19,999.
- Every mapped negative year from −100,000 to −1 gives a date between 22 March and 25 April.

## Acceptance

1. **Red first.** The issue's example (YEARLY, BYEASTER=0, COUNT=2, DTSTART year −99) is a named
   case that panics on current `main` and passes after the fix.
2. **Exact YEARLY results over a finite matrix.**
   - Rules: YEARLY with UNTIL `0001-12-31T00:00:00Z`, and DTSTART on 1 January of each year
     from −1000 to −1. `0001-01-01T00:00:00Z` is the unset UNTIL sentinel, so don't use it. BYEASTER offsets: `{0}`, `{-1, 1}`, `{0, 0}` (a duplicate), `{-60, 60}`, and
     `{-1, 258}`, which mixes a normal offset with one outside the year.
   - Oracle: for each year Y, Easter is the reference month and day from the mapped year, placed in
     year Y. Each occurrence is that date plus the offset, kept only when it falls in year Y,
     because the YEARLY mask clips offsets to the year. The oracle removes duplicates and applies
     the DTSTART and UNTIL bounds.
   - The test asserts the exact count and the full dates, with weekday Sunday for offset 0.
3. **Other frequencies.** For the same rules with DTSTART years −400, −100, −4 and −1 through
   year 1, MONTHLY, WEEKLY and DAILY return the same dates as YEARLY. WEEKLY is the exception: a
   week crossing a year boundary may also include spill days, as it does for positive years today.
   HOURLY gets a short UNTIL smoke test. Each case is bounded by UNTIL, with INTERVAL 1. This
   equality holds for this matrix only; it is not a general rule for every offset.
4. **Helper boundaries.** `easter()` is tested directly at years −5,700,001, −5,700,000,
   −5,699,999, −400, −100, −4, −1 and the minimum 32-bit int. For each it returns the mapped
   month and day in the original year, on a Sunday, with no panic on GOARCH=386.
5. **Known limit, not in scope, and documented by this patch.** Iterating rules whose years are far below −5,000,000 can stop
   early on 32-bit platforms, because of separate pre-existing `int` arithmetic (`MAXYEAR-year`
   in YEARLY advance, and `daysRemaining`). This fix doesn't change that. Add a note to
   `docs/limitations.md` saying so.
6. **No change for years 0 and above:** comparator 12 in strict mode shows no new difference, and
   the existing BYEASTER tests pass unchanged.
7. **Gates:** `go test ./...`, `-race`, `vet`, `gofmt`, GOARCH=386, and the suite on Go 1.16.15.
   `FuzzIterate` runs for 60 s, though its DTSTART years are positive, so criteria 2 to 4 are the
   evidence for this defect.
8. **CHANGELOG:** under Unreleased, a Fixed entry naming #61.

## Vehicle

Kitty-light. Codex reviews this brief before code (post-plan) and the diff before the PR
(pre-merge). The implementer and the reviewer are different models, and both are recorded with
the date. The patch lands on dev `main` through its own PR, then joins the v1.14.0 public port.
