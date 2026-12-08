---
work_package_id: WP02
title: Iteration does not mutate
dependencies: [WP01]
requirement_refs:
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- NFR-002
- SC-002
- SC-003
planning_base_branch: fix/crashes-and-races
merge_target_branch: fix/crashes-and-races
branch_strategy: Planning artifacts for this mission were generated on fix/crashes-and-races. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/crashes-and-races unless the human explicitly redirects the landing branch.
subtasks:
- T009
- T010
- T011
- T012
- T013
- T014
- T015
phase: Phase 2 - Iteration does not mutate
history:
- at: '2026-12-07T23:55:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: rruleset.go
create_intent:
- rrule_concurrency_test.go
- doc.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- rruleset.go
- rrule_concurrency_test.go
- doc.go
- docs/usage.md
- rrule_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP02 – Iteration does not mutate

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md`, `plan.md`, `research.md`, `data-model.md` and `quickstart.md`;
- `reviews/post-plan-review-1.md`;
- WP01's prompt and its merged code, since this WP depends on it.

---

## ⚠️ IMPORTANT: Review Feedback

- **Has review feedback?** Check the `review_ref` field in the event log
  (`spec-kitty agent tasks status`).
- **Address all feedback** before the work is complete; feedback items are the TODO list.
- **Report progress** with `spec-kitty agent tasks add-history WP02 --note "..."`.

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status
event log.]*

---

## Objectives & Success Criteria

- **FR-003, FR-004 / SC-002:** the race detector reports 0 races while one RRule and one Set are each
  iterated concurrently through every iteration method. Each result equals a single-goroutine
  result.
- **FR-005 / SC-003:** `GetRDate`, `GetExDate`, `Recurrence` and `String()` are unchanged in value and
  order by any iteration. An RRule's exported state is unchanged by iterating to COUNT.
- **FR-006:** the concurrency guarantee is documented.
- **FR-007 (#28 part):** a changelog entry.
- **NFR-002:** iteration benchmarks are within 10% of v1.11.0 (the median of interleaved runs).
- **NFR-001:** WP01's golden comparison still passes on the combined tree.

## Context & Constraints

- **Causes (R-3, R-4, R-6).**
  - `Set.Iterator` sorts `set.rdate` and `set.exdate` in place.
  - `rIterator.finish` writes `iterator.ii.rrule.len`, an unexported field that nothing reads.
  - The R-6 audit found no other write during iteration. If you find one, stop and report it; do not
    widen the scope silently.
- **Out of scope (C-003).** Modifying a rule or set while it is iterated stays unsynchronised and is
  only documented.
- **Constraints.** No exported changes, and the Go 1.16 minimum.

## Branch Strategy

- **Branches.** The planning branch and the final merge target are both `fix/crashes-and-races`.
- **Worktree.** Execution worktrees are allocated per computed lane from `lanes.json`. The claim
  waits until WP01 is approved. Implement with
  `spec-kitty agent action implement WP02 --agent claude --mission crashes-and-races-01M99E0V`.
- **Commits.** Conventional Commits ending with
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Scoped `git add`, no closing keywords,
  and no private material or absolute home paths.

## Subtasks & Detailed Guidance

### Subtask T009 – Red concurrency tests

New file `rrule_concurrency_test.go` (package `rrule`).

- **Fixture builders:** `newRule()` gives a DAILY rule with COUNT. `newSet()` gives an RRULE,
  RDATEs added out of order, and EXDATEs.
  - Each test builds its shared fixture fresh, and builds a separate expected fixture with the same
    builder.
  - Never call an iteration method on the shared fixture before the workers start.
- **Workers:** eight goroutines wait on a closed-channel barrier, then call `All`, `Between`,
  `Before`, `After` and a fully drained `Iterator` on the shared value. Each compares its result
  with the expected fixture's.
- **Cases:**
  - an RRule;
  - a Set;
  - a Set without an RRULE (dates only);
  - a shared RRule iterated directly while a Set holding it is iterated;
  - two Sets sharing one RRule.
- **Red first.** On v1.11.0 these fail under `go test -race`. Record that output. CI runs `-race`
  (`.github/workflows/ci.yml`).

### Subtask T010 – Red set-order tests

- Clone `GetRDate()`, `GetExDate()`, `Recurrence()` and `String()` before each of `All()`,
  `Between(...)`, and an `Iterator()` consumed for two values. Then compare with fresh calls. Use
  `append([]time.Time(nil), ...)` for the slices, because the getters return the backing slices.
- **RRule:** `String()`, `OrigOptions` and `Options` (`reflect.DeepEqual`) are unchanged by `All()`
  on a COUNT rule.
- **Red first:** the set-order assertions fail on v1.11.0 without `-race`.

### Subtask T011 – `Set.Iterator` sorts copies

- Replace `sort.Sort(timeSlice(set.rdate))` with a sort of
  `rdate := append([]time.Time(nil), set.rdate...)`, and do the same for `exdate`. Feed the copies
  to `timeSliceIterator`.
- Leave the rest of `Iterator`, including WP01's `haveLast`, unchanged.

### Subtask T012 – Remove the `RRule.len` write

This is an out-of-map edit to `rrule.go`; record it as "R-3, plan D-3".
- Delete `iterator.ii.rrule.len = iterator.total` in `finish` and the `len int` field of `RRule`.
- Confirm with `grep` that nothing else refers to it.
- `go vet` must stay clean.

### Subtask T013 – Documentation [P]

- **`doc.go`:** add a package comment if there is none. It gives a one-line description of the
  package and a "Concurrency" paragraph, per plan D-4:
  - iteration methods on an `RRule` or `Set` that no goroutine modifies are safe to call
    concurrently;
  - setters (`DTStart`, `Until`, `RDate`, `ExDate`, `SetRDates`, `SetExDates`, `RRule`) need the
    caller's own synchronisation, and every reader must hold the same lock for the whole query or
    iterator consumption.
  Check that no other file already declares a package comment.
- **`docs/usage.md`:** a short "Concurrency" section with the quickstart's `RWMutex` example.
- **`CHANGELOG.md`, Unreleased, Fixed** (out-of-map edit):
  - concurrent iteration of one `RRule` or `Set` is race-free;
  - iteration no longer reorders a Set's RDATE and EXDATE lists, so the getters and `String()`
    return the caller's order. Before, they returned it sorted after any iteration.
  Link #28. Run `go run ./tools/changelog check`.

### Subtask T014 – Benchmarks [P]

- Add `BenchmarkSetIterator` to `rrule_test.go`: 50 RDATEs out of order, 10 EXDATEs and a daily
  RRULE with COUNT=365, fully drained.
- Build test binaries from a v1.11.0 copy (add the same benchmark text there, in the scratch copy
  only) and from the candidate. Run them interleaved with `-count=10` for `BenchmarkIterator` and
  `BenchmarkSetIterator`.
- Report the medians and the delta in ns/op and allocs/op. The budget is at most +10% ns/op.

### Subtask T015 – Combined verification

- Rerun `docs/repro/10-crashes-and-races/main.go` (WP01's comparator) on the combined tree. It
  passes, and all its sensitivity checks are detected.
- Run the full gate set: test, race, vet, gofmt and Go 1.16.15.
- Save the evidence for the orchestrator to place under `evidence/wp02/`, with toolchain paths
  replaced by `<goroot>`.

## Definition of Done

All T009 to T015 are complete; the tests were red on v1.11.0 and are green now; the benchmarks are
within budget; the golden comparison passes; and the gates are clean.

## Risks & Mitigations

- **A test that misses the race:** isolated fixtures and a red run on v1.11.0.
- **A hidden extra write:** T009 covers every iteration method. If any race remains, stop and report
  it (R-6).

## Review Guidance

The reviewer checks:
- the copies are sorted, and the originals are untouched;
- the `len` removal is complete;
- the tests would fail on v1.11.0, and the evidence shows it;
- the documentation is accurate and its example correctly synchronised;
- the benchmarks compare the same inputs interleaved;
- the out-of-map edits are as recorded.

## Progress & Status

`spec-kitty agent tasks mark-status T009 … --status done`; `spec-kitty agent tasks add-history WP02 --note "..."`.
