# Tasks: UNTIL early stop in every time zone

**Mission**: `until-every-zone-01M9XJKS` | **Spec**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)
**Planning branch**: `kitty/mission-until-every-zone-01M9XJKS` | **Merge target**: `fix/until-every-zone`

One work package: the change is one private function in one seam (`rrule.go`), and its tests,
differential and benchmarks all verify that seam. Splitting them would leave a code package with
no proof and an evidence package with nothing to prove.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Red test: zoned scans finish (#46 rule, issue-03 rules in four zones, every call, Set) | WP01 | |
| T002 | Red test: the stop position for every location form, and the default horizon | WP01 | |
| T003 | Regression tests: Set keeps RDATEs; boundaries for every frequency | WP01 | |
| T004 | Implement `pastUntil`, the shared period start, the frontier profile cache | WP01 | |
| T005 | Benchmarks outside and inside the margin and across DST; benchstat against main | WP01 | |
| T006 | Differential against v1.12.2 with tiers, positive control per group, tzdata scan | WP01 | |
| T007 | Gates: test, race, vet, gofmt, Go 1.16.15, fuzz 60 s ×2, comparator 12 | WP01 | |
| T008 | CHANGELOG entry and brief verification record | WP01 | |

## Work Packages

### WP01 – Zone-independent UNTIL stop, with its proof

- **Prompt**: [tasks/WP01-zone-independent-until-stop.md](tasks/WP01-zone-independent-until-stop.md)
- **Goal**: a rule with UNTIL stops being evaluated once no period can reach UNTIL, in every
  location, with output byte-identical to v1.12.2.
- **Priority**: P1. **Dependencies**: none.
- **Independent test**: the #46 rule returns in under 100 ms. The differential against v1.12.2
  reports no difference, and reports one in every group under the mutant.
- **Requirements**: FR-001 to FR-006, NFR-001 to NFR-003, C-001 to C-005, SC-001 to SC-003.

Included subtasks:

T001 Red test: zoned scans finish (WP01)
T002 Red test: the stop position for every location form, and the default horizon (WP01)
T003 Regression tests: Set keeps RDATEs; boundaries for every frequency (WP01)
T004 Implement `pastUntil`, the shared period start, the frontier profile cache (WP01)
T005 Benchmarks and benchstat against main (WP01)
T006 Differential against v1.12.2 (WP01)
T007 Quality gates and comparator 12 (WP01)
T008 CHANGELOG entry and brief verification record (WP01)

Implementation sketch: tests first (T001 to T003), confirmed red on the unfixed tree for T001 and
T002. Then the fix (T004), then measurement and evidence (T005 to T008).

Risks: an off-by-one between the period start and `frontier()` silently drops occurrences, which
is the reason for T003 and T006. Timing tests on a loaded machine are isolated in child processes.
