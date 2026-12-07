# Work Packages: DST gap instances per RFC 5545 Erratum 4271

**Inputs**: `kitty-specs/dst-gap-erratum-4271-01M97QDR/` — spec.md, plan.md (approved by post-plan
review 3), research.md, data-model.md, quickstart.md, decisions/, reviews/.
**Prerequisites**: plan.md (required), spec.md, research.md, data-model.md, quickstart.md.

**Tests**: Required. The charter (RRULE-002) and spec C-005 require test-first work: every new
regression test fails on v1.9.0 before the fix.

**Organization**: One work package, as charter RRULE-004 and spec C-005 require. The plan's
IC-01 explains why: D-1 to D-4 share one resolution result and one release path, so splitting
them would create competing partial designs. Ten subtasks, ordered red → green → audit → gates →
evidence → docs.

## Subtask Format: `[Txxx] [P?] Description`

- **[P]** marks a subtask that can proceed alongside others.
- Subtasks are **reference rows**, not checkboxes. Record completion with
  `spec-kitty agent tasks mark-status <Txxx> --status done`.

---

## Work Package WP01: Gap instances resolve, order and count per Erratum 4271 (Priority: P1) 🎯 MVP

**Goal**: An instance at a nonexistent local time resolves with the pre-gap offset and counts,
for every frequency. Results stay strictly ascending and duplicate-free, BYSETPOS ranks distinct
instants, and every query path agrees. Nothing else changes compared with v1.9.0.
**Independent Test**: `go test ./...` passes, with the new regression tests red on `21cc96e`
(v1.9.0) and green after; the golden comparison against v1.9.0 reports 0 unexplained differences.
**Prompt**: `tasks/WP01-gap-instances-erratum-4271.md`
**Requirement Refs**: FR-001 … FR-008, NFR-001 … NFR-003, C-001 … C-006, SC-001 … SC-004

### Included Subtasks

T001 Red regression tests T-1 to T-5 in `rrule_dst_test.go`; record red runs on v1.9.0 (WP01)
T002 Test-only reference oracle in `rrule_dst_oracle_test.go`; red tests T-6 to T-11 (WP01)
T003 D-1: gap clocks resolve with the pre-gap offset and report `shifted` (`civil_time.go`) (WP01)
T004 D-2: pending buffer, ordered release and termination contract (`rrule.go`) (WP01)
T005 D-2: per-period release frontier (`rrule.go`, `civil_time.go`) (WP01)
T006 D-3 merged gap segments for BYSETPOS; D-4 removal of `anchorCollision` (WP01)
T007 Existing-test expectation audit, with each new expectation confirmed by the oracle (WP01)
T008 [P] `FuzzIterateZoned`, `BenchmarkDSTAnnualBysetposZoned`, and the full gate set (WP01)
T009 Golden comparison against v1.9.0: `docs/repro/08-dst-gap/` comparator, corpus and sensitivity checks (WP01)
T010 [P] CHANGELOG Unreleased entry (v1.10.0) and the time-zone and design guides (WP01)

### Implementation Notes

- Order: T001–T002 (red) → T003 → T004 → T005 → T006 (green, in plan order) → T007 → T008–T010.
- Half-by-half proof: reverting D-2 alone must turn T-3 red, and reverting D-1 alone must turn
  T-1 red. Keep the evidence.
- Evidence is saved under `kitty-specs/dst-gap-erratum-4271-01M97QDR/evidence/`. The plan names
  that location; it is a mission record, not an owned source file.

### Parallel Opportunities

- T008's fuzz target and T010's documentation can be written alongside T007. Their gates run
  after T006.

### Dependencies

- None. This is the only package.

### Risks & Mitigations

- Ordering or termination regressions in `All`, queries or `RRuleSet`: mitigated by T-3, T-4 and
  T-7 together with oracle comparison and zoned fuzzing.
- Silent loss of valid occurrences: every test asserts exact sequences and lengths, not just
  ascending order.
- Performance (NFR-003): regular days keep the arithmetic fast path, and the frontier only runs
  while instants are pending.
- Unauthorised output changes: field-specific golden comparison with sensitivity checks.

---

## Dependency & Execution Summary

- **Sequence**: WP01 only.
- **Parallelization**: Within WP01 only (T008 and T010).
- **MVP Scope**: WP01 is the whole mission.

---

## Requirements Coverage Summary

| Requirement ID | Covered By Work Package(s) |
|----------------|----------------------------|
| FR-001 … FR-008 | WP01 |
| NFR-001 … NFR-003 | WP01 |
| C-001 … C-006 | WP01 |
| SC-001 … SC-004 | WP01 |

---

## Subtask Index (Reference)

| Subtask ID | Summary | Work Package | Priority | Parallel? |
|------------|---------|--------------|----------|-----------|
| T001 | Red tests T-1 to T-5 | WP01 | P1 | No |
| T002 | Oracle; red tests T-6 to T-11 | WP01 | P1 | No |
| T003 | D-1 shifted resolution | WP01 | P1 | No |
| T004 | D-2 pending buffer and termination | WP01 | P1 | No |
| T005 | D-2 release frontier | WP01 | P1 | No |
| T006 | D-3 segments; D-4 removal | WP01 | P1 | No |
| T007 | Existing-test audit | WP01 | P1 | No |
| T008 | Zoned fuzz, benchmark, gates | WP01 | P1 | Yes |
| T009 | Golden comparison | WP01 | P1 | No |
| T010 | Changelog and docs | WP01 | P1 | Yes |
