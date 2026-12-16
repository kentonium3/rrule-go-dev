# Tasks: Stop an evaluation in progress

**Mission**: `stop-evaluation-01M9ZB9X` | **Spec**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)
**Planning branch**: `kitty/mission-stop-evaluation-01M9ZB9X` | **Merge target**: `feat/cancellation`

Three work packages, in sequence. WP01 builds the rule iterator's stop (plan D-1 to D-3) and opens
with the NFR-003 feasibility benchmark, so a cost problem surfaces before the rest is built. WP02
adds the Set iterator and both `BetweenContext` methods (D-4, D-5). WP03 proves the whole change
(D-6): the differential against v1.12.2 with targeted mutants, the benchmarks for NFR-002 and
NFR-003, the latency measurement, the gates and the record.

Plan IC-01 maps to WP01. IC-02 is split into WP02 (Set code) and WP03 (evidence), because the
evidence needs both iterators and would push one package past ten subtasks.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Feasibility first: `stopSignal`, `charge`, delivery check stub and the NFR-003 dense benchmark | WP01 | |
| T002 | Red tests: rule linearization, precedence and errFn | WP01 | |
| T003 | Red tests: deterministic poll coverage per rule workload class, through the hook | WP01 | |
| T004 | `RRule.IteratorContext`, `nextContext`, `stop()` and the no-signal path | WP01 | |
| T005 | Charge sites in `prepare`, `fillTimeSet` callers, `expand`, `advance`, `rebuild`, `release`, `exhaust` | WP01 | |
| T006 | Deduplicate the private BY lists and bound BYEASTER in `buildRRule` (red test first) | WP01 | |
| T007 | Size-class assertion and R-8 measurements (BYSETPOS selection, huge-interval normalization); unit-cost calibration of `pollUnits` | WP01 | |
| T008 | `RRule.Count` doc: name `IteratorContext` for counting under a deadline | WP01 | |
| T009 | Red tests: Set linearization, shared stop and local exhaustion | WP02 | |
| T010 | Red tests: Set poll coverage (merge, EXDATE, priming) and BetweenContext | WP02 | |
| T011 | Private `set.iterator(sig)` behind `Set.Iterator`, and `Set.IteratorContext` | WP02 | |
| T012 | `BetweenContext` on RRule and Set with a context-aware `between` | WP02 | |
| T013 | `Set.Count` doc: name `IteratorContext` | WP02 | |
| T014 | Differential driver and runner in `docs/repro/17-cancellation/` (three contexts, v1.12.2 module, coverage counts) | WP03 | |
| T015 | Six targeted mutants, each detected | WP03 | |
| T016 | Benchmarks with `-benchmem`: NFR-002 against v1.12.2 and NFR-003 against `Iterator`, benchstat | WP03 | [P] |
| T017 | Opt-in latency measurement `TestContextStopLatency` and its recorded numbers | WP03 | [P] |
| T018 | Gates: test, race, vet, gofmt, Go 1.16.15, both fuzzers 60 s, comparator 12, changelog check | WP03 | |
| T019 | CHANGELOG Unreleased "Added" entry and the brief's verification record, known limits and feature-row edits | WP03 | |

## Work Packages

### WP01 – Rule iterator stop, accounting and dedupe

- **Prompt**: [tasks/WP01-rule-stop.md](tasks/WP01-rule-stop.md)
- **Goal**: `RRule.IteratorContext` meets FR-001 to FR-003, FR-005, FR-006 and FR-009 for rules,
  with deterministic evidence that every rule workload class is interruptible.
- **Priority**: P1. **Dependencies**: none.
- **Independent test**: `go test -run Context ./...` fails to build on the base tree and passes after.
- **Requirements**: FR-001, FR-002, FR-003, FR-005, FR-006, FR-009, NFR-001, C-001, C-003.

Included subtasks:

T001 Feasibility first: stopSignal, charge, NFR-003 dense benchmark (WP01)
T002 Red tests: rule linearization, precedence and errFn (WP01)
T003 Red tests: deterministic poll coverage per rule workload class (WP01)
T004 RRule.IteratorContext, nextContext, stop() and the no-signal path (WP01)
T005 Charge sites (WP01)
T006 Deduplicate private BY lists and bound BYEASTER (WP01)
T007 Size-class assertion, R-8 measurements and pollUnits calibration (WP01)
T008 RRule.Count doc names IteratorContext (WP01)

Implementation sketch: T001 alone first. If the uncancelled `IteratorContext` on the cheapest dense
rule costs more than 5% over `Iterator`, stop and report to the lead before anything else (plan
D-6). Then the red tests T002, T003 and the T006 dedupe test, then T004 to T008.

Risks: the delivery check's cost on dense rules (T001 decides); a charge site that changes
iteration (the differential in WP03 and the existing suite catch it); dedupe changing BYSETPOS
ranking (Codex round 2 found it sound; tests pin it).

### WP02 – Set iterator and window queries

- **Prompt**: [tasks/WP02-set-and-between.md](tasks/WP02-set-and-between.md)
- **Goal**: `Set.IteratorContext` and `BetweenContext` on both types, with a shared stop signal
  and local exhaustion.
- **Priority**: P1. **Dependencies**: WP01.
- **Independent test**: the Set and BetweenContext tests fail to build before and pass after.
- **Requirements**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, C-001.

Included subtasks:

T009 Red tests: Set linearization, shared stop, local exhaustion (WP02)
T010 Red tests: Set poll coverage and BetweenContext (WP02)
T011 set.iterator(sig) behind Set.Iterator, and Set.IteratorContext (WP02)
T012 BetweenContext on RRule and Set (WP02)
T013 Set.Count doc names IteratorContext (WP02)

Risks: `Set.Iterator` must stay byte-identical in behaviour and allocation (NFR-002; WP03
measures); a child false misread as exhaustion during a stop (a mutant in WP03).

### WP03 – Evidence and record

- **Prompt**: [tasks/WP03-evidence.md](tasks/WP03-evidence.md)
- **Goal**: prove FR-008, NFR-001 to NFR-004 and C-002, and record everything in the brief.
- **Priority**: P1. **Dependencies**: WP02.
- **Independent test**: `go run ./docs/repro/17-cancellation` prints RESULT: PASS, and each mutant
  run prints a detected difference.
- **Requirements**: FR-008, NFR-001, NFR-002, NFR-003, NFR-004, C-002, C-004, C-005.

Included subtasks:

T014 Differential driver and runner (WP03)
T015 Six targeted mutants (WP03)
T016 Benchmarks and benchstat (WP03)
T017 Opt-in latency measurement (WP03)
T018 Gates (WP03)
T019 CHANGELOG entry and the brief's verification record (WP03)

Parallel opportunities: T016 and T017 are independent of T014 and T015.

## MVP

WP01 alone delivers a cancellable rule iterator, which is the #38 submitter's main case.
