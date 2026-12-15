# 15: UNTIL stops a scan in every time zone

Public issue: [kentonium3/rrule-go#46](https://github.com/kentonium3/rrule-go/issues/46).
Outcome `rrule-go/v1.13.0`, mission M2, outcome O2 (O5 holds throughout). Vehicle: full
spec-kitty mission. Golden baseline: v1.12.2. A performance fix only: occurrences and
`String()` output stay byte-identical to v1.12.2 for every rule.

## Defect

Issue 03 (private repair, 2026-10-25) made iteration end once a period's earliest UTC date is
later than UNTIL, but only when DTSTART's location is exactly `time.UTC`. Every other location
still reaches the end condition only when an occurrence is emitted, so a rule that matches
rarely or never scans every period up to year 9999.

Repro from #46, on v1.12.2:

```
DTSTART;TZID=America/Sao_Paulo:20250209T004301
RRULE:FREQ=MINUTELY;BYMONTH=10,5,11;BYHOUR=18,9;BYEASTER=2;UNTIL=20250210T035419Z
```

`All()` is still running after 20 s, in both parsing modes. The same rule with a UTC DTSTART
returns 0 occurrences in under 0.1 ms. The 03 cases (`docs/repro/03-until-scan`) behave the
same way in a named zone.

**Chain and likelihood.** A service evaluates a rule whose DTSTART carries a TZID, or a
`time.Location` other than `time.UTC`, which is the normal case for calendar data. The rule
has an UNTIL, and its BY parts match rarely or never after UNTIL (an Easter offset, a
narrow BYSETPOS or a BYMONTH that excludes the months near UNTIL). Each `All`, `Between`,
`Before` or iterator drain then costs a scan to year 9999: seconds to minutes of CPU for
sub-daily rules. Accidental input like this is plausible: a
rule written for a few occurrences before an end date. Deliberate input is a few dozen bytes. Impact: CPU exhaustion
per request. Nothing crashes, and output is correct once the scan ends.

## Why the stop was limited to UTC

Before v1.10.0, a candidate's instant came from `time.Date` normalization. Around historical
transitions at local midnight (America/Sao_Paulo before 2019) and Pacific/Apia's skipped
2011-12-30, local midnight could normalize to an instant before the period's civil start, so
"period start > UNTIL" was not a safe bound outside UTC. Since v1.10.0 (DST gap per Erratum
4271, issue 08), every candidate resolves through `civilDay.resolve`. A nominal clock uses
an offset in force on its own civil day. A clock in a gap uses the offset before the gap
and is shifted later. A repeated clock takes its first occurrence. An explicit DTSTART is
taken as given.

## Fix

In `prepare()`, replace the `time.UTC` check with the bound `frontier()` already computes.
`frontier()` takes the period's civil start (the cursor's day, January 1 for YEARLY, day 1 for
MONTHLY, the truncated clock for sub-daily) read as UTC, minus the largest offset in that
day's profile. It already decides when shifted gap instants are released, so the
iterator already relies on it as a lower bound on every instant the current or a later
period can produce. If that bound is after UNTIL, no candidate can be emitted and
`exhaust()` ends iteration. Any pending gap instants are drained through `emit`, which
applies UNTIL as before.

A cheap prefilter keeps iteration before UNTIL near its present cost. The civil-day profile
is computed only once the civil start, read as UTC, is within two days of UNTIL or later, and
`frontier()` reuses the last profile it built. Offsets west of UTC can make the true bound later
than the civil start. Skipping the check there only delays the stop. It cannot change the output.

**Why the output cannot change.** The stop ends iteration only when every candidate the
current and later periods could offer is after UNTIL. `emit` would reject each one and call
`finish()` at the first. Pending instants below the bound were released by the previous
`advance`. Those at or above it are after UNTIL, and `exhaust` emits none of them.
`last`, `count` and `total` therefore end in the same state.

## Acceptance

- New tests are red on v1.12.2 and green on the fix, and finish in milliseconds. They cover
  the #46 repro and named-zone variants of the 03 cases.
- Golden comparison against v1.12.2: the `docs/repro/12-calendar-text-interop` comparator
  passes. A differential against the published v1.12.2 module covers named zones
  (America/Sao_Paulo, Pacific/Apia across 2011-12-30, Australia/Lord_Howe,
  America/New_York) with UNTIL before, inside and near period boundaries, and is
  byte-identical.
- `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` and Go 1.16.15 pass.
  `FuzzIterate` and `FuzzIterateZoned` run 60 s each.
- Benchmarks of iteration before UNTIL in a named zone show no regression, and M1 can reuse
  them.
- A `CHANGELOG.md` Unreleased entry under "Fixed".

## Known limits

- The bound holds for every location whose UTC offset stays within ±24 hours and changes at
  most once in any 72 hours, the condition `newCivilDay`'s profile already relies on. In tzdata
  2026f, offsets range from −15:56:08 to +15:13:42 and offset changes are at least 6.96 days apart.
  Every `time.FixedZone` qualifies. A caller-built location outside this is an exotic case under
  AGENTS.md guardrail 5. The proof is in the mission's research (R-1).
- A rule without UNTIL uses the default UNTIL, DTSTART plus about 292 years. A never-matching
  zoned rule now stops there, as a UTC rule already did, instead of at year 9999. Bounding the
  work before that horizon is M1 (cancellation, #38).
