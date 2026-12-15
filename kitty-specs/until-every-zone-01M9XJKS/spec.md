# Mission Specification: UNTIL early stop in every time zone

**Mission Branch**: `kitty/mission-until-every-zone-01M9XJKS` (lands in `fix/until-every-zone`)
**Created**: 2026-12-15
**Status**: Draft
**Input**: Brief `docs/issues/15-until-every-zone.md`. Public issue kentonium3/rrule-go#46. Outcome
`rrule-go/v1.13.0`, mission M2 (outcomes O2 and O5). Work request from the rrule-library lead; the lead
confirmed the requirement set, with three additions to the differential, on 2026-12-15.

## Intent Summary (confirmed by the rrule-library lead, 2026-12-15)

A Go service evaluates RRULE text that users wrote. The DTSTART carries a time zone, which is the
normal case for calendar data, and the rule has an UNTIL. If the rule's BY parts match rarely or
never after UNTIL, a call such as `All()` or `Between()` keeps scanning periods up to the year 9999,
for seconds to minutes of CPU. The same rule with a UTC DTSTART returns at once, because since issue 03
the iterator stops once a period cannot reach UNTIL, but only when DTSTART is in UTC.

After this mission, the stop applies whatever the DTSTART's location is. Nothing else changes. Every
rule and set returns exactly the occurrences and `String()` output of v1.12.2. The rule that must
always hold is that the stop ends a rule's iterator only when no instant that period or any later one
can produce is at or before UNTIL. It never ends a set's iteration, which continues with its RDATEs.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A zoned rule past UNTIL returns promptly (Priority: P1)

A service evaluates `DTSTART;TZID=America/Sao_Paulo:20250209T004301` with
`FREQ=MINUTELY;BYMONTH=10,5,11;BYHOUR=18,9;BYEASTER=2;UNTIL=20250210T035419Z`. Today `All()` runs
for longer than 20 seconds. After the change it returns no occurrences in milliseconds, as the UTC
form already does.

**Why this priority**: it is the reported defect (#46). It costs CPU on every request that holds such
a rule.

**Independent Test**: time `All()` on the #46 rule, in both parser modes, and on the issue-03 rules
with a named-zone DTSTART.

**Acceptance Scenarios**:

1. **Given** the #46 rule, **When** `All()` is called (default and lenient parsing), **Then** it
   returns 0 occurrences in under 100 ms.
2. **Given** the issue-03 rules (DAILY with a narrow BYSETPOS, and with BYSETPOS=2..366) with DTSTART
   in America/New_York, America/Sao_Paulo, Pacific/Apia or Australia/Lord_Howe and UNTIL a month later,
   **When** `All()`, `Between()`, `Before()`, `After()` or an iterator drain runs, **Then** each finishes
   in under 100 ms with the occurrences v1.12.2 gives.
3. **Given** a `Set` whose RRULE is one of these rules, **When** it is iterated, **Then** it finishes
   in under 100 ms.

---

### User Story 2 - Nothing a caller sees changes (Priority: P1)

A service upgrades from v1.12.2. Every rule and set it evaluates gives the same occurrences, in the same
order, and the same `String()` output.

**Why this priority**: O5 is a release guarantee. A stop that ends one period early silently drops
occurrences, which is worse than the slow scan.

**Independent Test**: the golden comparator against v1.12.2, and a differential against the published
v1.12.2 module over named zones and non-IANA locations, with UNTIL placed at and around period
boundaries. A positive control (an injected early stop) shows that the differential detects a dropped
occurrence.

**Acceptance Scenarios**:

1. **Given** any rule in the comparator corpus, **When** it is evaluated, **Then** the output equals
   v1.12.2's byte for byte.
2. **Given** UNTIL exactly at a period's lower bound, or one second either side, for YEARLY, MONTHLY,
   WEEKLY (across a year end) and DAILY, in each tested zone including Apia on 2011-12-29 and
   2011-12-31, **When** the rule is evaluated, **Then** the occurrences equal v1.12.2's.
3. **Given** a set with an RRULE that stops at UNTIL, an RDATE after UNTIL, and EXDATEs on both sides of
   UNTIL, **When** it is iterated, **Then** the RDATE is still returned and the result equals v1.12.2's.

### Edge Cases

- A DTSTART location that is not a named IANA zone: `time.FixedZone` offsets of +14:00, -12:00 and
  +05:45; `time.FixedZone("UTC", 0)`, a zero-offset location that is not the `time.UTC` pointer
  (`time.LoadLocation("UTC")` returns `time.UTC` itself and is kept as a control); a floating DTSTART
  and a DATE (all-day) DTSTART, parsed with a named default location, including Apia's skipped day.
  Either the bound is shown to hold for each of these, or that location keeps the old path.
- Sub-daily periods: HOURLY, MINUTELY and SECONDLY with BYMINUTE or BYSECOND expanding below the
  cursor's clock, filtered INTERVAL jumps, and UNTIL equal to the last occurrence.
- An explicit DTSTART at the later instant of a repeated (fold) hour.
- Years 0 and 9999.
- A floating or DATE UNTIL (the forms accepted since v1.9.0).
- A spring-forward gap whose shifted instants wait to be released when UNTIL falls between the
  nominal and the shifted instant.
- A skipped civil day (Pacific/Apia, 2011-12-30) inside the period that would hold the stop.
- Historical transitions at local midnight (America/Sao_Paulo before 2019).
- COUNT and UNTIL together (lenient parsing), where COUNT ends the rule first.
- A rule with no UNTIL uses the default UNTIL, DTSTART plus about 292 years. A never-matching zoned
  rule now stops there, as a UTC rule already does, instead of scanning to the year 9999. The output
  is the same. Bounding the work before that horizon is M1 (#38).

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Stop past UNTIL in any location | As a service evaluating user rules, I want iteration of a rule with UNTIL to end once no period from the current one on can produce an instant at or before UNTIL, whatever DTSTART's location, so that a rule that rarely or never matches does not scan to the year 9999. Covers `Iterator`, `All`, `Between`, `Before`, `After` and the same calls on a `Set`, in both parser modes. | High | Open | [build] | no |
| FR-002 | Issue-03 cases in named zones | As a service, I want the issue-03 rules with DTSTART in America/New_York, America/Sao_Paulo, Pacific/Apia and Australia/Lord_Howe to finish promptly, so that the fix is not specific to one zone or to the #46 rule. | High | Open | [build] | no |
| FR-003 | Occurrences unchanged | As a caller upgrading from v1.12.2, I want every rule and set to return the same occurrences and `String()` output, so that the stop cannot drop an occurrence. Shown by the golden comparator and a differential against the published v1.12.2 module over: the four named zones; Apia across 2011-12-30; `time.FixedZone` +14:00, -12:00, +05:45 and `FixedZone("UTC", 0)`, with `time.LoadLocation("UTC")` as a control; floating and DATE DTSTART in a named default location; floating and DATE UNTIL; UNTIL exactly at the period bound and one second either side for YEARLY, MONTHLY, WEEKLY across a year end, DAILY, HOURLY, MINUTELY and SECONDLY; a later-fold DTSTART; pending gap instants on both sides of UNTIL; years 0 and 9999; sets with an RDATE after UNTIL and EXDATEs on both sides. Deterministic cases are drained completely, with none excluded. | High | Open | [ratchet] | yes — paired with a same-fixture positive control: an injected stop one period early must make the differential report a difference |
| FR-004 | UTC goldens unchanged | As a caller with UTC rules, I want the existing UNTIL goldens (`rrule_until_test.go`) to pass unchanged, so that issue 03's behaviour is kept. | High | Open | [ratchet] | yes — the FR-001 tests are the non-vacuous half on the same fixtures |
| FR-005 | Set continues after the rule stops | As a caller using a `Set`, I want the RDATEs after a stopped rule's UNTIL to still be returned, so that the stop ends only the rule's own iterator. | High | Open | [ratchet] | no — the test asserts the RDATE is present after a rule that stopped early |
| FR-006 | Locations the bound does not cover | As a maintainer, I want each non-IANA location form in FR-003 to be shown to satisfy the bound or to keep the previous path, so that the guarantee does not rest on an untested assumption. | Medium | Open | [build] | no — each form has a named test or a documented exclusion |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Prompt stop | The #46 rule and each named-zone issue-03 rule finish in under 100 ms (measured in tests on linux/amd64; v1.12.2 takes over 5 s). | Performance | High | Open |
| NFR-002 | No cost before UNTIL | New benchmarks iterating a named-zone rule before its UNTIL show no regression beyond 5% (benchstat, `-count=10`) against v1.12.2's code. M1 (#38) can reuse the benchmarks. | Performance | High | Open |
| NFR-003 | Quality gates | `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty) and the suite on Go 1.16.15 pass; `FuzzIterate` and `FuzzIterateZoned` run 60 s each with no failure. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | API and dependencies | No exported identifier is added, removed or changed. No new dependency. Go 1.16 remains the minimum. | Technical | High | Open |
| C-002 | Performance fix only | No occurrence, order or `String()` output changes for any rule whose DTSTART location keeps its UTC offsets within ±24 hours and changes them at most once in any 72 hours. That covers every zone in the IANA database and every `time.FixedZone`. RFC 5545 behaviour is unchanged. A caller-built location outside this is the known limit in Assumptions. | Technical | High | Open |
| C-003 | Independent review | The implementer is Claude Opus 5.5. Codex (gpt-6.1-sol, read-only) runs the post-plan review, the work-package review and the post-merge review. A review by the lead (also Claude Opus 5.5) is degraded and recorded as such. Each review records models and date. | Process | High | Open |
| C-004 | No public action | No tag, release or push to the public repository; no issue-closing keywords in commits. Delivery is a dev PR to `main` of the development repository, which Kent merges. | Process | High | Open |
| C-005 | Changelog | `CHANGELOG.md` gets an Unreleased entry under "Fixed", linking #46, and `go run ./tools/changelog check` passes. | Process | Medium | Open |

### Key Entities

- **Period**: the span of civil time one iterator step covers (a year, month, week, day, hour, minute
  or second, as FREQ says).
- **Period lower bound**: the earliest instant any candidate of a period, or of any later period, can
  resolve to.
- **UNTIL**: the inclusive end instant of a rule.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The #46 rule returns in under 100 ms instead of over 20 s — [build] · no-op passable: no
- **SC-002**: The differential reports 0 differences from v1.12.2 across all its cases, and reports a difference under the positive control — [ratchet] · no-op passable: no
- **SC-003**: Iteration before UNTIL is no more than 5% slower than v1.12.2 — [ratchet] · no-op passable: yes — paired with SC-001 on the same rules

## Assumptions

- The period lower bound the iterator already uses to release shifted gap instants is valid for
  every location whose offsets stay within ±24 hours and change at most once in any 72 hours. In
  the IANA database the extremes are −15:56:08 and +15:13:42, and the closest transitions are about
  four days apart. The plan checks this against the Sao_Paulo and Apia history that kept the stop
  UTC-only, and against each non-IANA form in FR-003.
- A caller-built location with two transitions within three days, or offsets more than a day apart,
  is outside the guarantee (AGENTS.md guardrail 5). The brief records this as a known limit.

## Out of Scope

- Bounding the work of rules without UNTIL before the default horizon (M1, #38: cancellation).
- `Between` starting near its window (#41).
- Any public port, tag or release (the lead does the port at release time).
