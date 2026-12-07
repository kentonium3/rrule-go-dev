# Work Packages: Parser conformance (public #15, #25)

**Inputs**: `spec.md`, `plan.md` (D-1 to D-5, Test plan, Golden comparison), `research.md` (R-1 to R-9),
`data-model.md` (check catalogue 0–10, value grammar), `contracts/parser-api.md`, `quickstart.md`,
`reviews/post-plan-review-{1,2,3,4}.md`.

**Tests**: required by the spec (NFR-001 to NFR-003) and the charter (RRULE-002): red first.

**Organization**: three work packages. WP01 changes the parser; it owns `str.go`, so the #25 fix,
the `Parser` API and every check stay in one package (they share one function and splitting them
would break file ownership). WP02 produces the verification evidence (golden comparison, fuzzing,
benchmarks). WP03 writes the consumer-facing docs and changelog. WP02 and WP03 depend on WP01 and
can run in parallel.

## Subtask Format: `[Txxx] [P?] Description`

- **[P]** marks a subtask safe to run in parallel with others (different files).
- Subtask completion is recorded with `spec-kitty agent tasks mark-status`, not by editing rows.

---

## Work Package WP01: Conforming parser, lenient opt-out and set errors (Priority: P1) 🎯 MVP

**Goal**: implement plan D-1 to D-5: #25 set errors in both modes; `Parser{Lenient}` and
`ErrNonConformingRule`; RFC value ranges in the text parser; checks 0–10 under the default.
**Independent test**: `go test ./...` with the new tables in `str_conformance_test.go` and
`parser_test.go`, red on v1.10.0 first.
**Prompt**: `tasks/WP01-conforming-parser-lenient-optout.md`

### Included Subtasks

T001 Red tests for #25 and the set-error form; fix the set parser to wrap with the failing line, in both modes (WP01)
T002 `parser.go`: `Parser`, `ErrNonConformingRule`, unexported conformance error type; thread `lenient` through `strToROption` and the set parser; existing functions delegate; equivalence tests (WP01)
T003 Raw-part capture in `strToROption` (part order, raw values, repeats) and checks 1 (repeated part) and 0 (value grammar), with positive controls (WP01)
T004 RFC value ranges in the default text parser (BYSECOND to 60), options-returning functions tested directly (WP01)
T005 Checks 2–4: COUNT and INTERVAL values, COUNT with UNTIL (WP01)
T006 Checks 5–10: FREQ/BY combinations and BYSETPOS (BYEASTER counts) (WP01)
T007 Unchanged paths pinned: code-built options (C-004), lowercase part names and EXRULE (C-005), DATE-start time parts kept as v1.10.0 (WP01)
T008 Ordering, mixed-fault and lenient-equality tables; existing-test audit; fuzz text paths kept green (WP01)
T009 Full gate set (test, race, vet, gofmt, Go 1.16 run) and red/green evidence (WP01)

### Implementation Notes

- One check catalogue (`data-model.md`) applied in one function; messages from the catalogue verbatim.
- EXRULE's synthetic validation always parses leniently; `NewRRule` and `ROption` unchanged.

### Parallel Opportunities

None inside WP01: every subtask edits `str.go` or its tests.

### Dependencies

None.

### Risks & Mitigations

- False rejections of RFC-valid input (worst outcome): positive controls per check; WP02's golden
  comparison over 997 existing rows.
- Existing tests or fuzz seeds that parse forbidden forms: audit them (T008), switch to
  `Parser{Lenient: true}` only where the input is genuinely forbidden, and list each change.

---

## Work Package WP02: Verification: golden comparison, fuzzing, benchmarks (Priority: P1)

**Goal**: produce NFR-001 to NFR-003 evidence: the extended golden driver and comparator against
v1.10.0 with its self-check and sensitivity checks; `FuzzParseConformance`; parse benchmarks.
**Independent test**: `go run ./docs/repro/09-parser-conformance/main.go` passes and reports each
sensitivity check detected; fuzz 60 s clean; benchmark delta within 10%.
**Prompt**: `tasks/WP02-verification-golden-fuzz-bench.md`

### Included Subtasks

T010 Extended driver (`docs/repro/09-parser-conformance/driver/`) with build-tagged parse files and the self-check against the 05-07 driver on v1.10.0 (WP02)
T011 Conformance corpus: forbidden forms, controls, DTSTART paths, no-DTSTART sets, pinned `expected_cause` rows (WP02)
T012 Comparator `main.go` with the R-8 rules and doctored-output sensitivity checks; README (WP02)
T013 [P] `FuzzParseConformance` in `str_conformance_fuzz_test.go` with an independent conformance predicate (WP02)
T014 [P] `BenchmarkParse` in `parse_bench_test.go`; interleaved comparison against v1.10.0 (WP02)
T015 Evidence: golden, fuzz and benchmark outputs under the mission's `evidence/` (recorded by the orchestrator) (WP02)

### Dependencies

Depends on WP01.

### Risks & Mitigations

- A comparator that passes a wrong change: every rule in R-8 has a doctored-output check.
- Benchmark noise: interleaved runs, `-count=10`, report medians.

---

## Work Package WP03: Consumer docs, migration guide and changelog (Priority: P2)

**Goal**: C-006: the changelog lists every rejected form; migration guidance with the
lenient fallback; usage and limitations docs updated.
**Independent test**: `go run ./tools/changelog check` passes; every check in the catalogue is
named in `CHANGELOG.md`; the quickstart example compiles as an example test.
**Prompt**: `tasks/WP03-docs-migration-changelog.md`

### Included Subtasks

T016 `CHANGELOG.md` Unreleased entry (v1.11.0): every rejected form, the lenient opt-out, #25, links to public #15 and #25 (WP03)
T017 `MIGRATION.md` section for v1.11.0: fallback pattern, finding stored rules that need migration (WP03)
T018 `docs/usage.md` parsing section and `docs/limitations.md` (code-built options not validated; `NewRRule` BYSECOND 59 limit) (WP03)
T019 `example_parser_test.go`: runnable example of the quickstart fallback (WP03)

### Dependencies

Depends on WP01.

---

## Dependency & Execution Summary

WP01 → (WP02 ∥ WP03). MVP: WP01.

## Requirements Coverage Summary

| Requirement | WPs |
|---|---|
| FR-001 to FR-007, FR-009 to FR-012 | WP01 (WP02 verifies) |
| FR-008 | WP01 |
| NFR-001, NFR-002, NFR-003 | WP02 |
| C-001 to C-005 | WP01 |
| C-006 | WP03 |
| SC-001, SC-002, SC-004 | WP01 |
| SC-003 | WP02 |

## Subtask Index (Reference)

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | #25 set errors | WP01 | |
| T002 | Parser API and plumbing | WP01 | |
| T003 | Raw parts, checks 1 and 0 | WP01 | |
| T004 | RFC value ranges | WP01 | |
| T005 | Checks 2–4 | WP01 | |
| T006 | Checks 5–10 | WP01 | |
| T007 | Unchanged paths pinned | WP01 | |
| T008 | Ordering, mixed faults, audit | WP01 | |
| T009 | Gates and evidence | WP01 | |
| T010 | Extended driver and self-check | WP02 | |
| T011 | Conformance corpus | WP02 | |
| T012 | Comparator and sensitivity | WP02 | |
| T013 | FuzzParseConformance | WP02 | [P] |
| T014 | BenchmarkParse | WP02 | [P] |
| T015 | Evidence | WP02 | |
| T016 | Changelog | WP03 | [P] |
| T017 | Migration guide | WP03 | [P] |
| T018 | Usage and limitations | WP03 | [P] |
| T019 | Example test | WP03 | [P] |
