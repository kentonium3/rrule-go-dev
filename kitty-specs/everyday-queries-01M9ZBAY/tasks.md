# Tasks: Next N, count and membership

**Mission**: `everyday-queries-01M9ZBAY` | **Spec**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)
**Planning branch**: `kitty/mission-everyday-queries-01M9ZBAY` | **Merge target**: `feat/everyday-queries`

Two work packages, in sequence. WP01 adds the signed-off API and its unit tests, test-first. WP02
proves it against v1.12.2 (the differential with per-method positive controls), measures one walk
(benchmarks), runs the gates and records the evidence. WP02 needs WP01's API to compile.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Red tests: `AfterN` on RRule and Set (inc, n edges, large n, early end, set edges) | WP01 | |
| T002 | Red tests: `Count` and `ErrUnbounded` across construction paths and transitions | WP01 | |
| T003 | Red tests: `Contains` (locations, sub-second, zero time, set edges, DST gap and fold) | WP01 | |
| T004 | Red tests: one walk and refusal before building an iterator | WP01 | |
| T005 | Helpers `afterN`, `countOccurrences`, `isOccurrence` in `util.go`; `RRule.bounded` | WP01 | |
| T006 | Exported `ErrUnbounded` and the six methods with the signed-off doc comments | WP01 | |
| T007 | CHANGELOG Unreleased "Added" entry | WP01 | |
| T008 | Differential drivers: v1.12.2 compositions and candidate methods | WP02 | |
| T009 | Differential runner: cases, groups, comparison, refusal policy, four mutants | WP02 | |
| T010 | Benchmarks for NFR-001 and NFR-002, benchstat | WP02 | [P] |
| T011 | Gates: test, race, vet, gofmt, Go 1.16.15, fuzz 60 s ×2, comparator 12 | WP02 | |
| T012 | Brief: verification record, feature-row edits for release, known limits; repro README | WP02 | |

## Work Packages

### WP01 – Next N, count and membership on RRule and Set

- **Prompt**: [tasks/WP01-query-methods.md](tasks/WP01-query-methods.md)
- **Goal**: the signed-off API, each method equal to its composition, written test-first.
- **Priority**: P1. **Dependencies**: none.
- **Independent test**: `go test -run Query ./...` fails to build on the base tree and passes after.
- **Requirements**: FR-001 to FR-006, C-001 to C-005.

Included subtasks:

T001 Red tests: `AfterN` (WP01)
T002 Red tests: `Count` and `ErrUnbounded` (WP01)
T003 Red tests: `Contains` (WP01)
T004 Red tests: one walk and refusal before iterating (WP01)
T005 Private helpers and `RRule.bounded` (WP01)
T006 Exported API (WP01)
T007 CHANGELOG entry (WP01)

Implementation sketch: tests first (T001 to T004), shown to fail on the base tree; then T005 and
T006; then T007.

Risks: building an iterator before the n ≤ 0 or unbounded check (a Set iterator already scans
for the rule's first occurrence); a finiteness test read from `OrigOptions`; a helper name
colliding with `util.go`'s `contains`.

### WP02 – Evidence: differential, benchmarks, gates and record

- **Prompt**: [tasks/WP02-evidence.md](tasks/WP02-evidence.md)
- **Goal**: show each method equals its v1.12.2 composition, does one walk, and changes nothing
  existing; record it.
- **Priority**: P1. **Dependencies**: WP01.
- **Independent test**: the differential prints `RESULT: PASS`, and each mutant fails its own
  groups.
- **Requirements**: FR-001 to FR-006, NFR-001 to NFR-003, C-006, SC-001 to SC-004.

Included subtasks:

T008 Differential drivers (WP02)
T009 Differential runner and mutants (WP02)
T010 Benchmarks (WP02)
T011 Gates and comparator 12 (WP02)
T012 Brief record and repro README (WP02)

Implementation sketch: drivers, runner and controls (T008, T009); benchmarks alongside (T010);
then gates (T011) and the record (T012).

Risks: a differential that compares a method with itself (each side must be built against its
own tree); a control that passes when a method's records are dropped.
