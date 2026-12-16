# 15: UNTIL stops a scan in every time zone

**Status: released in v1.13.0 on 2026-12-16.**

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

A cheap prefilter keeps iteration before UNTIL near its present cost. The exact check runs
only once the period's civil start, read as UTC, is within two days of UNTIL or later. The rule
stores that threshold as an integer civil key (`RRule.untilKey`, set with UNTIL), so a period
before it costs a few integer compares. `frontier()` caches its day's bound in the iterator
(`boundDay`, `boundAt`, apart from the expansion's profile), and computes it from the same two
offsets `newCivilDay` samples (`boundOffset`), without `newCivilDay`'s search for the gap.
`TestUntilZoneFrontierProfile` keeps the two equal. Offsets west of UTC can make the true bound
later than the civil start. Skipping the check there only delays the stop. It cannot change the
output.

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
  2026f, offsets range from −15:56:08 to +15:13:42 and offset changes are at least 3.99 days apart (Africa/Freetown, 1939).
  A constant offset qualifies at any size, so every `time.FixedZone` does (the `pastUntil`
  comment; corrected 2026-12-16, kentonium3/rrule-go#54). A caller-built location outside this is an exotic case under
  AGENTS.md guardrail 5. The proof is in the mission's research (R-1).
  - **Consequence outside the bound** (kentonium3/rrule-go#54). The example location is at
    +01:00 only from 08:00 to 10:00 UTC on 2026-01-04, built from TZif data.
    - **The early stop can drop an occurrence at or before UNTIL** (CodeRabbit): with DTSTART =
      UNTIL = 09:00 UTC that day.
    - **An occurrence can also get the wrong offset, without UNTIL** (Codex, checked on
      2026-12-16): `DAILY;COUNT=3` from 2026-01-03 09:30 gives 10:30+01:00 on the 4th, where
      09:30+01:00 exists. `newCivilDay`'s profile samples equal offsets at both ends of the
      window and misses the one in between.
  - The limit is stated in the package documentation (`doc.go`, Time zones) since 2026-12-16.
- A rule without UNTIL uses the default UNTIL, DTSTART plus about 292 years. A never-matching
  zoned rule now stops there, as a UTC rule already did, instead of at year 9999. Bounding the
  work before that horizon is M1 (cancellation, #38).

## Verification

Implemented by Claude Opus 5.5 (`claude-opus-5-5`, profile implementer-ivan), 2026-12-15.
Measured on Linux amd64 with Go 1.27.3 unless stated, tzdata 2026f.

**Red, then green.** `rrule_until_zone_test.go`, run on the target branch before the fix (its
`rrule.go` is byte-identical to v1.12.2):

- `TestUntilZoneScan` (the #46 rule in both parsing modes, and the 03 rules in the four named
  zones, through an iterator drain, `All`, `Between`, `Before`, `After` and a `Set`, each in a
  child process under a 10 s watchdog, at most one child per CPU): 60 cases fail, by the
  watchdog or by the 100 ms limit; the
  24 positive controls pass. After the fix all 84 pass; the slowest takes 34 µs.
- `TestUntilZoneStopsAtBound` (a never-matching DAILY rule: named zones, fixed offsets +14:00,
  −12:00, +05:45 and `FixedZone("UTC", 0)`, floating and DATE DTSTART read in Pacific/Apia on
  2011-12-29 and the skipped 2011-12-30, floating and DATE UNTIL, and no UNTIL): 24 fail; the
  `time.UTC` and `LoadLocation("UTC")` controls pass. After the fix all 26 stop at the first day
  whose frontier is after UNTIL.
- `TestUntilZoneSet`, `TestUntilZoneBoundaries` (48 rule and zone pairs, 3,150 UNTIL values at
  occurrences and period frontiers, each ±1 s, against the rule's own occurrences cut at UNTIL,
  plus the DST oracle), `TestUntilZoneEdges` (an explicit later-fold DTSTART, gap instants pending
  across UNTIL, years 0 and 9999) and `TestUntilZoneFrontierProfile` pass on both trees.
- Positive control: with the stop one day early (`frontier().Add(24 * time.Hour)`), all 48
  boundary rows, the edge rows, the set test and all 26 stop cases fail.

**Differential** (`docs/repro/15-until-every-zone`, against the published v1.12.2 module):
5,849 cases. All 4,049 fixtures equal v1.12.2, none excluded; they include later-fold DTSTARTs
given as instants in the four named zones, and DTSTARTs in years 0 and 9999. Of 1,800 seeded
random rules (1,500, plus 300 with COUNT as well as UNTIL in lenient mode, from their own seed),
1,758 equal v1.12.2; 42 did not finish on v1.12.2 within 3 s: the DST oracle checked 30, a
v1.12.2 rerun with a 10-minute limit matched 5, and 7 were checked by neither method. The
mutant differs from the candidate in every one of the 19 groups. The candidate's slowest case
took 3 ms.

The 7 rules checked by neither are sub-daily rules with BYEASTER or BYYEARDAY. v1.12.2 does not
finish them in 10 minutes, and the DST oracle does not model BYEASTER or BYYEARDAY. The fix
returns no occurrences for each, in under 1 ms, and the empty result can be confirmed by hand:

| Case | Rule | Why no occurrence exists |
|------|------|--------------------------|
| r00051 | `DTSTART;TZID=Australia/Lord_Howe:20190215T090500`, `FREQ=SECONDLY;BYMONTHDAY=15;BYDAY=TH;BYHOUR=19,12,13;BYEASTER=2;UNTIL=20190214T145959Z` | DTSTART is 2019-02-14T22:05Z, after UNTIL |
| r00228 | `DTSTART;TZID=America/New_York:20111228T045000`, `FREQ=SECONDLY;BYMONTHDAY=-22;BYHOUR=19,8;BYSECOND=35;BYYEARDAY=-255,72;UNTIL=20111228T080001Z` | DTSTART is 2011-12-28T09:50Z, after UNTIL |
| r00629 | `DTSTART;TZID=Australia/Lord_Howe:20111231T123000`, `FREQ=SECONDLY;BYMONTH=11;BYMONTHDAY=1,6;BYHOUR=22,18,10;BYSECOND=57,18;BYSETPOS=3;BYYEARDAY=137;UNTIL=20111231T031356Z` | the window is 12:30 to 14:13:56 local on 31 December, and BYMONTH=11 excludes December |
| r01211 | `DTSTART;TZID=America/Sao_Paulo:20120101T193000`, `FREQ=SECONDLY;BYMONTHDAY=-30,29,3;BYHOUR=16;BYYEARDAY=175;BYEASTER=-2;UNTIL=20120101T040001Z` | DTSTART is 2012-01-01T21:30Z, after UNTIL |
| r01309 | `DTSTART;TZID=America/Sao_Paulo:20261228T153000`, `FREQ=SECONDLY;BYDAY=WE,TU;BYHOUR=9;BYSECOND=24;BYEASTER=-1;UNTIL=20261228T030000Z` | DTSTART is 2026-12-28T18:30Z, after UNTIL |
| k00229 | `DTSTART;TZID=Australia/Lord_Howe:20110922T054400`, `FREQ=SECONDLY;BYMONTHDAY=-10;BYHOUR=12,11;BYSECOND=31,2;BYSETPOS=1,3;BYYEARDAY=102;UNTIL=20110921T211012Z;COUNT=48` | the window is 05:44 to 07:40:12 local on 22 September, and BYHOUR=12,11 (and BYMONTHDAY=-10, the 21st) exclude it |
| k00283 | `DTSTART;TZID=America/New_York:20260309T144100`, `FREQ=SECONDLY;BYMONTH=8,1,11;BYHOUR=11;BYYEARDAY=342;UNTIL=20260309T065959Z;COUNT=60` | DTSTART is 2026-03-09T18:41Z, after UNTIL |

**Benchmarks** (`BenchmarkUntilZoned`, America/New_York, 60 occurrences per operation; base is
the target branch before the fix; 10 interleaved runs each, pinned to one CPU; benchstat):

| Case | Base | Fix | Change |
|------|------|-----|--------|
| daily far / margin / dst | 4.480 / 4.533 / 6.386 µs | 4.482 / 4.610 / 6.495 µs | ~ / +1.71% / +1.71% |
| hourly far / margin / dst | 5.548 / 5.554 / 7.118 µs | 5.585 / 5.648 / 7.208 µs | +0.67% / +1.69% / +1.26% |
| minutely far / margin / dst | 7.619 / 7.621 / 9.247 µs | 7.700 / 7.940 / 9.620 µs | +1.06% / +4.19% / +4.03% |
| secondly far / margin / dst | 6.704 / 6.705 / 8.320 µs | 6.755 / 6.989 / 8.583 µs | +0.75% / +4.23% / +3.15% |
| monthly far / margin / dst | 4.631 / 4.627 / 6.498 µs | 4.652 / 4.638 / 6.554 µs | +0.44% / +0.25% / +0.86% |

Geomean +1.73%; bytes and allocations per operation unchanged. `margin` runs the exact check in
every period, the worst case. Earlier drafts measured up to +10% (a `time.Date` per period, the
iterator crossing an allocation size class, and `newCivilDay`'s gap search on transition days);
the version above removes all three.

**Gates.** `go test ./...`, `go test -race ./...`, `go vet ./...` and `gofmt -l .` pass, and
`go test ./...` passes with Go 1.16.15 (rerun after the post-merge review fixes, which changed
only the tests and the repro). `FuzzIterate` (18,665,489 executions) and
`FuzzIterateZoned` (323,443) ran 60 s each without failure. Comparator
`docs/repro/12-calendar-text-interop` against v1.11.1 with its overrides: `RESULT: PASS`.
`tzscan` over tzdata 2026f: 554 zones, offsets −15:56:08 (Asia/Manila) to +15:13:42
(America/Metlakatla), largest step 24:00, offset changes at least 344,400 s (3.99 days; Africa/Freetown, 1939) apart:
the condition holds.
