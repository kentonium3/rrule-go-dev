# Tasks: RDATE values of type PERIOD, and RDATE/EXDATE gap and fold resolution

**Mission:** `rdate-period-01MA556B` · **Planning branch:** `feat/rdate-period` · **Merge target:** `feat/rdate-period`
**Inputs:** `spec.md` (FR-001 to FR-009, NFR-001 to NFR-003, C-001 to C-006, SC-001 to SC-003), `plan.md` (IC-00 to IC-03), `research.md` (R-1 to R-9), `data-model.md` (E-1 to E-3), `quickstart.md`, and the brief `docs/issues/21-rdate-period.md`.

Kent set the order on 2026-12-18 (D48): #58 is the first work package. PERIOD parsing depends on its resolution rule.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Red tests: RDATE, EXDATE and StrToDates date-times in a gap and in a fold (NY, Berlin, Lord Howe), expected UTC instants | WP01 | |
| T002 | Resolve zoned and floating DATE-TIME RDATE/EXDATE/StrToDates values with `civilFields.explicit`; keep UTC and DATE paths | WP01 | |
| T003 | Preservation tests: DATE values, UTC values, times outside transitions, EXDATE matching the corrected occurrence | WP01 | |
| T004 | `Parser.Lenient` comment lists the gap/fold correction | WP01 | |
| T005 | Red tests for PERIOD acceptance, occurrences, EXDATE, query paths, both modes | WP02 | |
| T006 | `parsedTime` repacked; `periodEnd`; size assertion (64-bit) | WP02 | |
| T007 | PERIOD value parsing: split, start and end resolution, §3.3.6 duration grammar, validity, FR-008 single VALUE | WP02 | |
| T008 | Rejection matrix and duration acceptance tables (research R-9) | WP02 | |
| T009 | PERIOD writer in `dateValueString` (R-4, E-3); `affectsOutput` | WP02 | |
| T010 | Round-trip tests with endpoint instants, location-exception fixtures, Clone/RDate/SetRDates/equal-time behavior, zero-time end | WP02 | |
| T011 | NFR-002 allocation test | WP02 | |
| T012 | `FuzzParsePeriod`; PERIOD seeds in `FuzzParseContentLines` | WP03 | [P] |
| T013 | Comparator 12: new #58 corpus rows, `cl-e2-rdate` and #58 overrides, `-strict` mode with controls | WP03 | [P] |
| T014 | `BenchmarkParseZonedDates`; benchstat against v1.13.0 (NFR-001) | WP03 | [P] |
| T015 | `docs/repro/21-rdate-period/main.go` and its v1.13.0 output | WP03 | [P] |
| T016 | Docs: limitations, usage, doc.go, StrToDates comment, features.json/md | WP03 | |
| T017 | CHANGELOG: Added (PERIOD) and Fixed (#58) | WP03 | |
| T018 | Final gates: race, vet, gofmt, Go 1.16.15, GOARCH=386, fuzz 60 s, both comparator modes | WP03 | |

## WP01: RDATE and EXDATE times in a gap or fold resolve as DTSTART does (#58)

- **Prompt:** [tasks/WP01-gap-fold-resolution.md](tasks/WP01-gap-fold-resolution.md)
- **Priority:** P1, first. **Requirements:** FR-009, FR-007 (preservation outside transitions), C-002, C-003, C-005.
- **Goal:** a zoned or floating DATE-TIME RDATE, EXDATE or `StrToDates` value inside a gap uses the offset before the gap. One inside a fold resolves to the first occurrence.
- **Independent test:** the T001 table fails on v1.13.0 and passes after.

Subtasks:

T001 Red tests for gap and fold resolution (WP01)
T002 Resolve with civilFields.explicit (WP01)
T003 Preservation tests (WP01)
T004 Parser.Lenient comment (WP01)

- **Dependencies:** none.
- **Risks:**
  - Moving DATE values: out of scope, see R-5.
  - Changing the floating-value location rules: only the resolution function changes.
  - Allocation growth on zoned values: WP03 measures it.

## WP02: RDATE values of type PERIOD (#56)

- **Prompt:** [tasks/WP02-rdate-period.md](tasks/WP02-rdate-period.md)
- **Priority:** P1. **Requirements:** FR-001 to FR-006, FR-008, NFR-002, C-001, C-002, C-003, C-005.
- **Goal:** rule-set text accepts `RDATE;VALUE=PERIOD`. Period starts are occurrences, and periods are written back with their start and end instants preserved.
- **Independent test:** the T005 and T008 tables fail on v1.13.0 and pass after. The T010 round trips hold.

Subtasks:

T005 Red tests for PERIOD acceptance (WP02)
T006 parsedTime layout and periodEnd (WP02)
T007 PERIOD value parsing and validation (WP02)
T008 Rejection and duration tables (WP02)
T009 PERIOD writer (WP02)
T010 Round-trip and metadata-behavior tests (WP02)
T011 Allocation test (WP02)

- **Dependencies:** WP01, because endpoints resolve with WP01's rule.
- **Risks:**
  - An end that changes meaning on write (R-4).
  - Allocation or B/op growth (R-3, NFR-001).
  - Duplicate VALUE handling leaking into legacy properties (R-5b).

## WP03: Evidence, comparator, docs and changelog

- **Prompt:** [tasks/WP03-evidence-docs.md](tasks/WP03-evidence-docs.md)
- **Priority:** P2. **Requirements:** FR-007, NFR-001, NFR-003, C-004, C-006, SC-002, SC-003.
- **Goal:** prove the mission's claims and document them.
- **Independent test:**
  - both comparator modes pass, with their controls;
  - the fuzz targets run 60 s clean;
  - benchstat meets NFR-001.

Subtasks:

T012 FuzzParsePeriod and seeds (WP03)
T013 Comparator 12 rows, overrides and strict mode (WP03)
T014 Zoned-dates benchmark and benchstat (WP03)
T015 Repro 21 (WP03)
T016 Docs (WP03)
T017 CHANGELOG (WP03)
T018 Final gates (WP03)

- **Dependencies:** WP01, WP02.
- **Risks:**
  - A comparator strict mode that can't fail. The doctored-output control guards against this.
  - Benchmark noise of ±10–20% (#50): use 10 runs and benchstat.

## Review

- **Implementer:** Claude Opus 5.5.
- **Per-WP reviewer:** Codex, read-only. If Codex is rate-limited, a different-model Claude reviewer takes over, and the review records the substitution.
- **After all WPs:** a Codex review of the whole mission diff before `feat/rdate-period` reaches main.
