# Tasks: Copy or revise without sharing state

**Mission**: `copy-without-sharing-01M9ZEP5` | **Spec**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)
**Planning branch**: `kitty/mission-copy-without-sharing-01M9ZEP5` | **Merge target**: `feat/copy-without-sharing`

Two work packages, in sequence. WP01 adds the signed-off `RRule.Clone` and `Set.Clone`, the
`doc.go` paragraph and their tests, test-first. WP02 proves independence over random parsed rules
and sets, shows each mutant is caught, measures the copy cost, runs the gates and records the
evidence. WP02 needs WP01's API to compile.

Before WP01 starts: M3 (rrule-go-dev#26) must have landed on `main`, and `main` must be merged into
`feat/copy-without-sharing` (C-007). This is done on the target branch, before implementation.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Red tests: rule independence, both directions, every option slice and setter | WP01 | |
| T002 | Red tests: set independence, competing appends, shared rule held by two sets | WP01 | |
| T003 | Red tests: read-back in every form; revision recipe; `ExampleRRule_Clone` | WP01 | |
| T004 | Red tests: running iterators with barriers (`-race`); edge cases | WP01 | |
| T005 | Structural guard and `TestNewRRuleSharesOrigOptions` | WP01 | |
| T006 | `clone.go`: `RRule.Clone`, `Set.Clone`, `cloneOptions`, copy helpers | WP01 | |
| T007 | `doc.go` paragraph; CHANGELOG Unreleased "Added" | WP01 | |
| T008 | Self-differential `TestCloneDifferential`: bounded generator, mutations, both directions | WP02 | |
| T009 | Mutant runner `docs/repro/18-copy/main.go` and README | WP02 | |
| T010 | Benchmarks for NFR-001, benchstat | WP02 | [P] |
| T011 | Gates, comparator 12, and the mechanical diff check | WP02 | |
| T012 | Brief: verification record, known limits, release-step feature row | WP02 | |

## Work Packages

### WP01 – RRule.Clone and Set.Clone

- **Prompt**: [tasks/WP01-clone.md](tasks/WP01-clone.md)
- **Goal**: the signed-off API, independent in both directions and keeping parsed forms, written
  test-first.
- **Priority**: P1. **Dependencies**: none.
- **Independent test**: `go test -run 'Clone|NewRRuleShares' ./...` fails to build on the base
  tree and passes after; `go test -race -run Clone ./...` is clean.
- **Requirements**: FR-001 to FR-006, NFR-002, C-001 to C-005, C-007.

Included subtasks:

T001 Red tests: rule independence (WP01)
T002 Red tests: set independence (WP01)
T003 Red tests: read-back and revision (WP01)
T004 Red tests: running iterators and edge cases (WP01)
T005 Structural guard and pinned sharing (WP01)
T006 `clone.go` (WP01)
T007 `doc.go` and CHANGELOG (WP01)

Implementation sketch: T001 to T005 first, shown red on the base tree (they fail to compile;
T005's pin test alone passes on the base tree, by design); then T006; then T007.

Risks: a shallow copy hidden by `buildRRule` aliasing (tests must not depend on it); losing nil
vs empty; an `append` writing into shared capacity; a race test whose goroutines finish before
the clone is taken.

### WP02 – Evidence: differential, mutants, benchmarks, gates and record

- **Prompt**: [tasks/WP02-evidence.md](tasks/WP02-evidence.md)
- **Goal**: show over random parsed rules and sets that a clone equals its original and stays
  independent; show every mutant is caught; measure; run the gates; record.
- **Priority**: P1. **Dependencies**: WP01.
- **Independent test**: `go run ./docs/repro/18-copy/main.go` prints `RESULT: PASS`: the tree
  passes and every mutant fails.
- **Requirements**: NFR-001, NFR-003, C-006, FR-006.

Included subtasks:

T008 Self-differential (WP02)
T009 Mutant runner (WP02)
T010 Benchmarks (WP02)
T011 Gates and mechanical diff check (WP02)
T012 Brief record (WP02)

Implementation sketch: T008, then T009 (it runs T008's test and WP01's tests on each mutant);
T010 in parallel; T011 and T012 last.

Risks: an unbounded random case (bounded by plan disposition 2); a mutant that does not compile
(the runner must report it as an error, not as caught); timing noise in benchmarks.

**Correction (2026-12-16, post-merge review).** The mutant runner command in WP02's independent test omits its required flag; the runner prints usage without it. Run it as
`go run ./docs/repro/18-copy/main.go -work <scratch dir>` (see `docs/repro/18-copy/README.md`).
