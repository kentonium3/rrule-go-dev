# 23: Start queries near their window instead of at DTSTART

**Public issue:** kentonium3/rrule-go#41, milestone 1.14.0. Kent made it conditional on 2026-12-18: it ships in v1.14.0 only if research shows a material gain with byte-identical results. The research met that bar on 2026-12-18 (see below), so it is the second mission of v1.14.0, after `rdate-period-01MA556B`.

**Mission:** created from this brief. Its spec, plan and research are authoritative once written; this brief is the entry point.

## Problem

`Between`, `After`, `AfterN` and `Contains` walk every occurrence from DTSTART until they reach the query. Cost grows linearly with the distance between DTSTART and the query, and with the rule's density. Measured on v1.13.0 code, 20 years after DTSTART with a one-month window:

| Rule | `Between` today |
|---|---|
| DAILY | 0.8 to 1.2 ms |
| HOURLY | 20 to 24 ms |
| MINUTELY | 1.2 to 1.45 s, 10.5 M allocations |
| MONTHLY | 50 to 105 µs |

The realistic case is a dashboard or calendar view showing next month for a series that began years ago.

## Research result (2026-12-18)

- **Iterator state.** Every field of the iterator was audited. Only three carry over from earlier periods:
  - the COUNT counter;
  - pending Erratum 4271 gap instants;
  - the de-duplication instant.

  The last two only reach a short distance. Everything else can be rebuilt from the cursor.
- **The approach.** A rule without COUNT can start at the INTERVAL-aligned period that begins a safe margin before the query. It then gives the same values at and after the query as the full walk.
- **Prototype gains.** About 100 lines of code and no exported API:
  - `After`, 20 years out: 980 to 2,500 times faster;
  - `Between`: 80 to 190 times faster;
  - one year out: about 10 times faster;
  - allocations: 87% fewer (geometric mean).
- **Differential test.** It compared the prototype with the unchanged full walk on 116k randomized rules, 925k queries and 36 M values, with no difference. The rules covered every frequency, BYSETPOS, BYWEEKNO, BYYEARDAY, BYEASTER, INTERVAL>1, year 0, UNTIL, DST zones and sets. Deliberately broken variants were all caught.
- **Codex's review.** Codex reviewed the research adversarially and found one counterexample. The prototype's fixed 3-day margin is wrong for a `time.FixedZone` with an offset of several days, for example −120 h:
  - with DTSTART at `2020-01-01T00:00` in that zone, DAILY, and UNTIL `20200201T000000Z`;
  - at `x` = 2020-01-20 UTC, `Contains(x)` is true on the full walk and false on the prototype.

  Such zones are accepted input; the UNTIL scan bound's contract already covers any constant fixed zone. No other counterexample was found. Codex's verdict was GO for a full mission once eligibility is corrected.

## Requirements for the mission

- **Results are byte-identical** to the full walk for every query: values, locations and `String()` output. The golden comparison against v1.13.0 must show only the differences already listed for v1.14.0.
- **Rules with COUNT** keep the full walk.
- **Eligibility must be proven for every accepted location**, including fixed zones with any offset. Where the margin can't be proven, the query falls back to the full walk.
- **Scope:** `RRule` and `Set` `Between`, `After`, `AfterN` and `Contains`, including the context-taking variants. The context-taking variants keep their cancellation checks, including during positioning.
- **Out of scope:**
  - `Iterator()`, `All()`, `Count()` and `Before`;
  - EXRULE, which is parsed but not evaluated today, and stays so;
  - the separate allocation findings (the `sort.Sort` calls per period and per Set merge step, and MONTHLY's numbered-BYDAY mask rebuild).
- **No exported API changes.** It builds with Go 1.16.
- **Evidence:**
  - a fixed-seed differential test against the full walk, run in CI;
  - a fuzz target comparing the new path with `Iterator()` from the query;
  - deterministic regressions for Codex's counterexample and its listed gaps: large fixed offsets, negative years, Apia's skipped day in 2011, Kwajalein, parsed gap DTSTARTs, parsed DATE exclusions and PERIOD metadata in sets;
  - a committed benchmark.
- **No regression above 10%** on existing benchmarks. The prototype's YEARLY `AfterN` at one year was 13 to 17% slower because it built the DTSTART year's tables before moving. Positioning before the first build should remove that.

## Review record

- **Research:** a Claude Opus 5.5 subagent did the research. Codex reviewed it adversarially on 2026-12-18: NO-GO on the claim as stated, GO for a mission with corrected eligibility.
- **Mission:** Claude Opus 5.5 implements it, and Codex reviews the plan and each work package.
