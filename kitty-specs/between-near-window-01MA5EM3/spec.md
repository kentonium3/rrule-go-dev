# Mission Specification: Start queries near their window

**Mission Branch**: `feat/between-near-window`
**Created**: 2026-12-18
**Status**: Draft
**Input**: Public issue [kentonium3/rrule-go#41](https://github.com/kentonium3/rrule-go/issues/41), milestone 1.14.0. Kent made it conditional on 2026-12-18: it ships in v1.14.0 only if research shows a material gain with byte-identical results. The research met that bar on 2026-12-18, and Codex's adversarial review gave GO for a mission once eligibility is corrected. Brief: `docs/issues/23-between-near-window.md`.

## Intent Summary

- **Who:** a Go program that asks a long-running series about a window far from its start. For example, a calendar or dashboard shows next month for a series that began years ago.
- **When:** it calls `Between`, `After`, `AfterN` or `Contains` on an `RRule` or a `Set`.
- **Today:** each call walks every occurrence from DTSTART to the query. At 20 years with a one-month window, `Between` takes about 1 ms for DAILY, 20 ms for HOURLY and 1.2 s for MINUTELY.
- **Outcome:** for a rule without COUNT, these calls start the walk at a period shortly before the query. Their cost then depends on the window, not on the distance from DTSTART.
- **Invariant:** every query returns exactly what the full walk returns: the same values, locations and order, for every accepted rule, location and set. Where equality can't be shown for a rule or location, the query keeps the full walk.
- **Lead decisions** (Kent delegates requirement calls to the lead; recorded as Decision Moments 2026-12-18):
  - COUNT rules keep the full walk.
  - There is no new exported API.
  - `Iterator`, `IteratorContext`, `All`, `Count` and `Before` are unchanged.
  - EXRULE stays parsed and not evaluated.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A query far from DTSTART is fast (Priority: P1)

A program asks a DAILY, HOURLY or MINUTELY series that began 20 years ago for next month's occurrences, or for the next occurrence after now.

**Why this priority**: this is the cost issue #41 reports. The realistic case is a recurring calendar view, which runs on every page load.

**Independent Test**: benchmarks at 1, 5 and 20 years from DTSTART, against v1.13.0.

**Acceptance Scenarios**:

1. **Given** `FREQ=DAILY` from 2006 with no COUNT, **When** `Between` is asked for a month in 2026, **Then** it returns the same occurrences as v1.13.0, and NFR-001's speedup holds.
2. **Given** `FREQ=MINUTELY;BYHOUR=9` from 2006, **When** `After(now, false)` is called, **Then** it returns the v1.13.0 result, and NFR-001's speedup holds.
3. **Given** a `Set` with that DAILY rule, an RDATE and an EXDATE, **When** `Between` is asked for a month in 2026, **Then** the result equals v1.13.0's, and NFR-001's speedup holds.

---

### User Story 2 - Every query returns exactly the full walk's result (Priority: P1)

Any accepted rule, in any location, as a rule or in a set, queried at any instant, gives the same answer as walking from DTSTART.

**Why this priority**: a shortcut that is wrong even rarely gives silently wrong calendars. That is worse than slow ones.

**Independent Test**: a differential test and a fuzz target compare each query with a reference built from the unchanged full walk, plus deterministic regressions.

**Acceptance Scenarios**:

1. **Given** Codex's counterexample, **When** `Contains`, `After` and `Between` are called at x = 2020-01-20 UTC, **Then** they return the full walk's results: true, 2020-01-20 UTC and two occurrences. The counterexample is DTSTART 2020-01-01T00:00 in `time.FixedZone("minus120h", -120*3600)`, DAILY, UNTIL 2020-02-01Z.
2. **Given** a randomized corpus over every frequency and BY* part, **When** every query runs at many instants, **Then** there are zero differences. The corpus covers BYSETPOS, BYWEEKNO, BYYEARDAY, BYEASTER, INTERVAL>1, UNTIL, year 0 and negative years, DST zones, fixed zones of any offset, sets with RDATE, EXDATE, PERIOD and DATE values, and parsed gap DTSTARTs.
3. **Given** Apia's skipped day in 2011, Kwajalein's 1993 change, and a parsed DTSTART inside a gap, **When** each query runs at instants around those changes, **Then** there are zero differences.

---

### User Story 3 - Rules the shortcut can't serve keep today's behaviour (Priority: P2)

A rule with COUNT, a query before DTSTART, or a location where the margin can't be proven uses the full walk.

**Why this priority**: COUNT depends on every earlier occurrence. Fallback keeps the invariant where proof is absent.

**Independent Test**: these cases go through the full walk and return v1.13.0's results.

**Acceptance Scenarios**:

1. **Given** `FREQ=DAILY;COUNT=10000`, **When** `After` is called near its end, **Then** it returns the 10,000th occurrence, as v1.13.0 does.
2. **Given** a query instant before DTSTART, or near DTSTART, **When** each query runs, **Then** results equal v1.13.0's.

### Edge Cases

- **A query beyond year 9999, or beyond UNTIL:** the result is the same as the full walk's: nothing, or the last occurrence.
- **INTERVAL near the largest int:** positioning arithmetic must not overflow. Where it can't be done safely, the query falls back to the full walk.
- **YEARLY BYSETPOS:** the period holding the query is kept whole, so ranking within it is unchanged.
- **BYWEEKNO weeks across a year boundary:** these follow the same period grid as the full walk.
- **Sub-daily rules with unreachable BY lists (v1.8.3) and the v1.12.2 expansion limits:** exhaustion is declared exactly as on the full walk.
- **Pending gap instants (Erratum 4271) and the de-duplication instant:** these carry across periods. The margin must cover their reach.
- **`AfterN` with n ≤ 0, `inc` true or false, and a sub-second query:** results are as documented today.
- **Set with an RDATE or EXDATE before the query, or an RDATE equal to a rule occurrence:** results are as on the full walk.

## Domain Language

| Term | Meaning | Avoid |
|------|---------|-------|
| full walk | Generating occurrences from DTSTART, as v1.13.0 does | "naive" |
| query instant | The time a query starts from: `after` for `Between`, `dt` for `After`, `AfterN` and `Contains` | |
| positioning | Starting the iterator at a period near the query instant | "seek", "jump" |
| eligible | A rule and location for which positioning is proven to equal the full walk | |
| margin | How far before the query instant the starting period must begin | |

## Requirements *(mandatory)*

### Functional Requirements

| ID | Requirement | Status | Delivery | No-op passable? |
|----|-------------|--------|----------|-----------------|
| FR-001 | `RRule.Between`, `After`, `AfterN` and `Contains` use positioning for an eligible rule (research R-1, conditions E1 to E6). Occurrence generation before the query instant is then bounded by the margin, not by the distance from DTSTART. Finding the margin costs one step per zone transition between DTSTART's year and the query, up to a fixed cap. | Draft | build | no |
| FR-002 | `Set.Between`, `After`, `AfterN` and `Contains` use positioning for each eligible member rule. RDATE and EXDATE values are merged exactly as on the full walk. | Draft | build | no |
| FR-003 | Every query that FR-001 or FR-002 serves returns exactly what the full walk returns: the same values, in the same order, with the same locations. This holds for every accepted rule, location and set, including PERIOD RDATE metadata and DATE exclusions. | Draft | ratchet | yes (positive control: FR-001's benchmark shows positioning is used) |
| FR-004 | A query uses the full walk when E1 to E6 don't all hold: for example a rule with COUNT, a query whose positioned period would be DTSTART's own, or a location whose offset floor can't be established exactly (including an ambiguous zone-segment end). Fixed zones of any offset are either proven or fall back. A fallback costs no more than v1.13.0's full walk plus the eligibility checks; a Set's tie check is a scan of its RDATEs with no iteration, and any RDATE at or after the query in a location other than the rule's means the full walk (research R-8). | Draft | build | no |
| FR-005 | `Iterator`, `IteratorContext`, `All`, `Count` and `Before` are unchanged, and so is the occurrence generation code they use. EXRULE stays parsed and not evaluated. | Draft | ratchet | yes |

### Non-Functional Requirements

| ID | Requirement | Status |
|----|-------------|--------|
| NFR-001 | At 20 years from DTSTART with a one-month window, benchstat over 6 runs reports these speedups over v1.13.0: `Between` at least 50× for DAILY and HOURLY, and at least 20× for a Set with a DAILY rule; `After` at least 100× for DAILY. A committed benchmark covers these shapes. | Draft |
| NFR-002 | Existing benchmarks show no time/op regression above 10% (benchstat, 10 runs), and no increase in allocs/op, against v1.13.0. Measured on the current stable Go toolchain, which CI uses; any placement effect on older toolchains is recorded (lead ruling 2026-12-18, research R-5). | Draft |
| NFR-003 | A fixed-seed differential test runs in `go test` and compares at least 10,000 queries with the full walk. A fuzz target comparing positioned queries with the full walk runs for 60 seconds without a failure. A one-off run of at least 10 minutes is recorded in the WP review. | Draft |

### Constraints

| ID | Constraint | Status |
|----|------------|--------|
| C-001 | No new exported identifier (AGENTS.md rule 3). | Draft |
| C-002 | Go 1.16 remains the minimum. No new dependencies. | Draft |
| C-003 | A golden comparison against v1.13.0 shows only the differences already listed for v1.14.0 (`cl-e2-rdate` and the six #58 rows). | Draft |
| C-004 | Regression tests for the counterexample fail on the prototype's fixed margin before the fix (red, then green). The implementer and reviewer are different models, recorded with the date. | Draft |
| C-005 | The release note goes in CHANGELOG under Unreleased as a performance note, with no downstream vendor named. | Draft |

## Success Criteria *(mandatory)*

- **SC-001**: NFR-001's speedups hold on the committed benchmark. — [build] · no-op passable: no
- **SC-002**: The differential test, the fuzz target and the deterministic regressions of User Story 2 report zero differences, and each one detects a deliberately broken positioning, such as a margin of zero or no INTERVAL alignment. — [ratchet] · no-op passable: yes (positive control: the broken variants fail)
- **SC-003**: The golden comparison of C-003 passes in strict mode. — [ratchet] · no-op passable: yes

## Assumptions

- Most long-running series in practice have no COUNT, or have UNTIL. COUNT rules stay on the full walk, and COUNT also bounds their cost. There is no real-world corpus to measure this.
- The separate allocation findings are out of scope and may become their own issue: the `sort.Sort` calls per period and per Set merge step, and MONTHLY's numbered-BYDAY mask rebuild.
- The research prototype and differential harness are a starting point, not trusted code.
