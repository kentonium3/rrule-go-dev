# Implementation Plan: RDATE values of type PERIOD

**Branch**: `feat/rdate-period` (planning on `kitty/mission-rdate-period-01MA556B`) | **Date**: 2026-12-18 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/rdate-period-01MA556B/spec.md`

## Summary

Rule-set parsing accepts `RDATE;VALUE=PERIOD` values. Each value is split at `/` into a DATE-TIME start and an end, which is either a DATE-TIME or a duration. The parser checks that the period is valid under RFC 5545 §3.3.9, then stores the start as an ordinary RDATE time. The end's text is kept in the value's existing private parse metadata (`parsedTime`). Iteration doesn't change at all: a period's start is an RDATE time.

`Set.Recurrence()` sends a value whose metadata carries a period to a dedicated PERIOD writer (research R-4). The writer writes the start as a DATE-TIME RDATE is written today, then writes the end from its instant in the start's written context, so the end can't change meaning. The existing `valid(t)` check drops the period when code replaces the time, so RDATEs set in code are written exactly as in v1.13.0. No exported identifier is added.

## Engineering Alignment

- **Seam:** RDATE value parsing and writing (`parseDates`, `datesForm`, `parsedTime`, `dateValueString`). Iteration, `Clone`, `GetRDate` and the query methods need no change, because a period start is an RDATE time and `parsedTime` is immutable and shared by `Clone`.
- **Invariant:** a `parsedTime` with a period end exists only for an RDATE value read from text with `VALUE=PERIOD`, and its end is used only while `valid(t)` holds.
- **Entry points:** only rule-set RDATE lines may accept PERIOD. `parseDates` gets a flag that permits it. `StrToDates`, `StrToDatesInLoc` and EXDATE lines pass false and keep returning `unsupportedValueError`, so FR-006 holds by construction.
- **Lead decisions** (spec Decision Moments): an invalid period is rejected in both modes; there is no exported API; only RDATE accepts PERIOD.

## Technical Context

**Language/Version**: Go, module minimum `go 1.16` (tests run on Go 1.27 and Go 1.16.15; the fuzz file needs Go 1.18+)
**Primary Dependencies**: standard library only
**Storage**: N/A (in-memory values)
**Testing**:
- **Standard checks:** `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .`.
- **Unit tests:** new-behavior tests red on v1.13.0 first, and preservation tests paired with positive controls (research R-9).
- **Fuzz:** a new `FuzzParsePeriod` and `FuzzParseContentLines` with PERIOD seeds, 60 s each.
- **Golden comparison:** comparator 12 in its established v1.11.1-plus-overrides mode, and a new strict v1.13.0 mode with matching adapters and pass/fail controls (research R-8).
- **Other platforms:** a Go 1.16.15 run and a GOARCH=386 run.
**Target Platform**: any Go platform; 32-bit included
**Project Type**: single Go library package at the repository root
**Performance Goals**:
- **NFR-001:** allocs/op and B/op on `BenchmarkParse`, `BenchmarkSetIterator` and `BenchmarkSetClone` are identical, because `parsedTime` stays 112 bytes (R-3, asserted by a test). Time/op passes when benchstat over 10 runs shows no significant change, or a change within ±10%.
- **NFR-002:** measured with `testing.AllocsPerRun` against a floating DATE-TIME RDATE (R-9).
**Constraints**: no new exported identifiers; no new dependencies; byte-identical output for text without PERIOD (golden comparison against v1.13.0)
**Scale/Scope**: about 150 lines of library code in `str.go`, `civil_time.go` and `rruleset.go`, plus tests and docs

## Charter Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Directive | Check | Result |
|-----------|-------|--------|
| RRULE-001 Compatibility and minimal fixes | RFC 5545 §3.3.9 and §3.8.5.2 are followed. No signature changes and no exported additions. Text without PERIOD is byte-identical, proven by comparator 12 against v1.13.0 (the AGENTS.md baseline). The change goes at the RDATE value seam. | Pass |
| RRULE-002 Test-first and independent review | Each FR gets a table test that fails on v1.13.0. The implementer is Claude Opus 5.5; reviewers are Codex for the post-plan and pre-merge points and per WP, with a different-model fallback, recorded with dates. | Pass |
| RRULE-003 Private development and coordinated release | Work stays on the dev repo. The public port follows `docs/runbooks/changelog-flow.md`. Kent's 2026-12-15 copy rule covers the public PR. | Pass |
| RRULE-004 Scope and discipline | Scope is #56 only. #41 is a separate research effort. Scoped Conventional Commits, "Refs" and no closing keywords in dev. | Pass |

Post-design re-check: the design adds no exported identifier, adds no dependency, and changes only text-parsing and text-writing paths. Pass.

## Project Structure

### Documentation (this mission)

```
kitty-specs/rdate-period-01MA556B/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
└── tasks.md             # /spec-kitty.tasks
```

No `contracts/`: the mission adds no interface. `meta.json` records `"contracts": "none"` with its rationale.

### Source Code (repository root)

```
str.go               # parseDates: PERIOD branch for RDATE lines; period and duration validation
civil_time.go        # parsedTime: period end field; affectsOutput covers it
rruleset.go          # dateValueString: write VALUE=PERIOD and the end
period_test.go       # new: FR-001 to FR-007 table tests, round trip, allocation test
str_contentline_test.go / str_conformance_fuzz_test.go  # PERIOD fuzz seeds
docs/repro/21-rdate-period/main.go   # red-on-v1.13.0 reproduction (//go:build ignore)
CHANGELOG.md, doc.go, docs/usage.md, docs/limitations.md, docs/features.json(+md)
docs/issues/21-rdate-period.md       # issue brief, landed on feat/rdate-period before WPs start
```

**Structure Decision**: a single package at the repository root, as every earlier mission. The new test file keeps PERIOD cases together.

## Implementation Concern Map

- **IC-00 RFC gap and fold resolution for RDATE, EXDATE and `StrToDates` values (#58; Kent, D48, 2026-12-18).** Zoned and floating DATE-TIME values resolve with `civilFields.explicit`, as DTSTART does: the offset before a gap, and the first occurrence of a fold. Tests give the expected UTC instants (research R-5). The strict comparison lists the affected corpus cases as the only expected differences. This comes first; IC-01 depends on it.
- **IC-01 Parse and validate periods.** Split each `VALUE=PERIOD` value at `/`. Parse the start as a DATE-TIME (DATE refused) in the property's location. Validate the end: a DATE-TIME must be strictly after the start by instant, and a duration must follow the §3.3.6 grammar and be positive. Record a `periodEnd` (R-3). Enforce a single VALUE parameter when PERIOD is present, leaving the legacy handling alone otherwise (R-5b). Error text names RDATE, matching the E-2 and E-6 conventions. EXDATE and `StrToDates` keep refusing PERIOD.
- **IC-02 Write periods back.** `affectsOutput` returns true for a value with a period, so its metadata is kept. A dedicated PERIOD writer applies only while `valid(t)` holds; its rules are in R-4 and data-model E-3. Tests compare the original and re-parsed start and end instants, and pin the `Clone`, `RDate` (append), `SetRDates` and equal-time write-back behavior.
- **IC-03 Evidence and documentation.**
  - Red-then-green tests, round-trip tests, `Clone` and EXDATE interaction, and the allocation test.
  - `FuzzParsePeriod`, `FuzzParseContentLines` seeds, the two comparator runs with controls (R-8), a size assertion on `parsedTime`, benchstat, and the Go 1.16 and GOARCH=386 runs.
  - Docs: `docs/limitations.md` drops "`VALUE=PERIOD` RDATEs are rejected", `doc.go`, `docs/usage.md` and the `StrToDates` comment are updated, and the features row becomes `yes`.
  - The `Parser.Lenient` comment in `parser.go` lists the #58 gap and fold correction among the changes from v1.10.0 that apply in both modes.
  - CHANGELOG gets an Unreleased Added entry for PERIOD and a Fixed entry for #58.

## Complexity Tracking

None.

## Review record

- **Post-plan review 5:** Codex, 2026-12-18. **GO** for task decomposition. Spec, plan, research and data model agree.
- **Post-plan review 4:** Codex, 2026-12-18. NO-GO: SC-002 didn't list `cl-e2-rdate`, and the established comparator mode lacked #58 overrides. Both fixed (SC-002, R-8, R-8a).
- **Post-plan review 3:** Codex, 2026-12-18. NO-GO on two definitional points, no blocker:
  - DATE values would have moved at midnight transitions. Now out of scope; they keep v1.13.0 resolution (R-5).
  - The comparator corpus already has a PERIOD row expecting rejection. Its override is updated, and the strict mode lists it with the #58 rows (R-8a).
  - Minor points: the quickstart commands, the `Parser.Lenient` comment with a CHANGELOG Fixed entry, and a zoned-dates benchmark. All folded in.
- **Post-plan review 2:** Codex, 2026-12-18. NO-GO. Round-1 findings 1 and 4 to 7 were resolved, or resolved in design. Remaining:
  - Gap and fold resolution stayed inconsistent with the zero-difference criteria. Reproduced: folds also resolve wrongly for Berlin and Lord Howe, so #58 now covers folds.
  - The location exception was too narrow (`FixedZone("CET")`).
  - The rejection matrix contained valid durations.
  - US2.1 and SC-003 wording.
  - A valid zero-time end.
  - The size assertion on 386.

  All are folded into the spec (FR-003, FR-007, FR-009, US2, edge cases, SC-002, SC-003), research R-5, R-5a and R-9, data-model E-1, and IC-00.
- **Post-plan review 1:** Codex (OpenAI Codex CLI, read-only), 2026-12-18. NO-GO: one blocker (writing the end can lose its time zone context) and six major findings:
  - gap and fold resolution;
  - fixed default locations;
  - duplicate VALUE parameters;
  - the size of `parsedTime` against NFR-001;
  - the comparator configuration;
  - the test plan.

  Every finding is folded into the spec (FR-003, FR-008, NFR-001 to NFR-003, SC-001), research R-3 to R-9, data-model E-1 to E-3, and this plan. Finding 2 also turned up a separate defect in v1.13.0, kentonium3/rrule-go#58: RDATE and EXDATE times in a gap resolve an hour early. Its release slot is Kent's decision D48.
- **Implementer:** Claude Opus 5.5.
