# 08: Instances at a nonexistent local time follow RFC 5545 Erratum 4271

GitHub issue: kentonium3/rrule-go#14 (public). Priority P1. Decided by Kent 2026-12-07.

**Normative rule:** RFC 5545 in all cases, read together with its verified errata. Erratum 4271
(Technical, reported 2015-02-12, verified 2015-02-17) corrects §3.3.10:
<https://www.rfc-editor.org/errata/eid4271>.

## The decision

#14 asked for instances at a nonexistent local time to be skipped and not counted, quoting the
original §3.3.10 text. v1.9.0 already does that (brief 05). A comment on #14 points out that
Erratum 4271 replaced that sentence. The corrected §3.3.10 reads:

- an instance with an **invalid date** (e.g. February 30) MUST be ignored and MUST NOT be counted;
- an instance with a **nonexistent local time** "is handled as specified in Section 3.3.5".

§3.3.5 (FORM #3) interprets a nonexistent local time "using the UTC offset before the gap in local
times": `TZID=America/New_York:20070311T023000` is 03:30 EDT. The erratum's notes say this matches
the RFC's own later text on computed start times (the RRULE description) and the behaviour of
Apple Calendar and Google Calendar.

So the instance **exists, moves to the pre-gap-offset instant, and is counted**. This reverses the
skip that v1.9.0 released. v1.8.3 was wrong under both readings: it produced 01:30 EST, because Go's
`time.Date` picks the post-gap offset for a nonexistent time.

## Expected results (America/New_York, gap 2027-03-14 02:00 → 03:00)

| Rule (DTSTART local) | v1.9.0 | Expected |
|---|---|---|
| `DAILY;COUNT=3` from 2027-03-13 02:30 | 03-13 02:30 EST; 03-15 02:30 EDT; 03-16 02:30 EDT | 03-13 02:30 EST; **03-14 03:30 EDT**; 03-15 02:30 EDT |
| `WEEKLY;COUNT=2` from 2027-03-07 02:30 | 03-07; 03-21 | 03-07 02:30 EST; 03-14 03:30 EDT |
| `MONTHLY;COUNT=2` from 2027-02-14 02:30 | 02-14; 04-14 | 02-14 02:30 EST; 03-14 03:30 EDT |
| control: `DAILY;COUNT=3` at 09:00 across the gap | unchanged | unchanged |

Brief 05's Sydney row `DAILY;COUNT=3` at 02:30 from 2022-10-01 becomes 10-01 02:30 AEST;
10-02 03:30 AEDT; 10-03 02:30 AEDT. Its repeated-time (fall-back) rows are unchanged: §3.3.5 still
picks the first occurrence, and Erratum 4271 does not touch that.

## Questions the plan must settle, with RFC citations

1. **Two candidates mapping to one instant.** Across a gap, a generated 02:30 becomes 03:30, which
   can also be generated directly (`HOURLY`, `MINUTELY`, `BYHOUR=2,3`). Does the recurrence set
   hold that instant once, and which candidate does COUNT and BYSETPOS see? Find the RFC text on
   duplicate instances rather than assuming. The #14 example `DAILY;BYHOUR=2,3;BYMINUTE=30;
   BYSETPOS=1` gives 03:30 EDT on 2027-03-14 under either answer; `BYSETPOS=-1` and COUNT may not.
2. **Sub-daily frequencies.** State the expected `HOURLY` and `MINUTELY` results across the gap,
   including Australia/Lord_Howe's 30-minute shift, where BYMINUTE matters. Results must stay in
   ascending order.
3. **DTSTART.** A nonexistent DTSTART is already interpreted per §3.3.5. Confirm it is unchanged.
4. **UNTIL, `Between`, `After`, `Before`, the iterator and `RRuleSet`** all apply the same
   interpretation.

## Acceptance

- Each table row above, plus the brief-05 rows the change affects, as named regression tests that
  fail on v1.9.0 first.
- Zones: America/New_York, Australia/Sydney, Australia/Lord_Howe.
- Floating and UTC DTSTARTs are unaffected.
- **Golden comparison against v1.9.0:** a difference is allowed only for an instance whose local
  time is nonexistent, and the COUNT, BYSETPOS and UNTIL effects that follow from it. Everything
  else, including the repeated-time handling, is byte-identical.
- No exported API change. Target v1.10.0. The changelog states plainly that rules in DST zones now
  produce, and count, an instance on spring-forward days where v1.9.0 skipped one, and why
  (Erratum 4271).
- Vikunja consumes this library. Its maintainers are told of the behaviour change before release;
  that is coordination, not a gate on this mission.

## After the mission

The mission ends with a PR to `main` in this repository. Porting to the public library repo
`kentonium3/rrule-go` follows `docs/runbooks/changelog-flow.md` (an explicit file allowlist, not a
wholesale merge), needs Kent's sign-off on the exact copy, and is not part of the mission.
