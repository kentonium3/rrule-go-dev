---
work_package_id: WP02
title: Set iterator and window queries
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- C-001
planning_base_branch: feat/cancellation
merge_target_branch: feat/cancellation
branch_strategy: Planning artifacts for this mission were generated on feat/cancellation. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/cancellation unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-stop-evaluation-01M9ZB9X
base_commit: 48ee034d59096d057e5d5d1f49471164c7850c45
created_at: '2026-12-16T15:57:40.377213+00:00'
subtasks:
- T009
- T010
- T011
- T012
- T013
phase: Phase 2 - Set and window queries
history:
- at: '2026-12-16T15:22:11Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: rruleset.go
create_intent:
- context.go
- rruleset_context_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- rruleset.go
- context.go
- rruleset_context_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP02 – Set iterator and window queries

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md`, `plan.md` (D-1, D-4, D-5, D-6), `research.md` (R-4, R-7),
  `contracts/api.md` and `reviews/post-plan.md`;
- WP01's code in `rrule.go` (`stopSignal`, `charge`, `stop`, `nextContext`, the `nested` flag)
  and its review record.

---

## Objective

Add `(set *Set) IteratorContext(ctx)` and `BetweenContext(ctx, after, before, inc)` on both
`*RRule` and `*Set`, per `contracts/api.md`. The Set shares WP01's `stopSignal` with its rule's
iterator, so a stop anywhere is seen everywhere, while natural exhaustion stays local to each
iterator. `Set.Iterator()` keeps its behaviour and allocations exactly.

## Context & Constraints

- `Set.Iterator` (rruleset.go, about line 248) copies and sorts RDATE and EXDATE, builds the DATE
  EXDATE `exDays` map, primes `addGenList` and loops a closure. Move its body into a private
  `set.iterator(sig *stopSignal) Next`; `Set.Iterator()` calls it with nil. With nil, every new
  line is a no-op (a nil check).
- New exported code that is not Set-specific goes in a new `context.go`: both `BetweenContext`
  methods and the context-aware `betweenContext(next Next, errFn func() error, …)` helper. Do not
  edit `util.go`'s `between`.
- Do not edit `rrule.go` except through what WP01 exposed; if a small change there is unavoidable
  (for example a constructor for the nested rule iterator), make it, give a one-line rationale in
  the commit, and tell the reviewer.
- Go 1.16, public repo hygiene, Conventional Commits, scoped `git add`, no closing keywords.

## Branch Strategy

Planning branch `kitty/mission-stop-evaluation-01M9ZB9X`; final merge target `feat/cancellation`.
Execution worktrees are allocated per computed lane from `lanes.json`; in this `single_branch`
mission the WP runs in the repository-root checkout.

```bash
spec-kitty agent action implement WP02 --agent claude --mission stop-evaluation-01M9ZB9X
```

## Subtasks & Detailed Guidance

### Subtask T009 – Red tests: Set linearization, shared stop, local exhaustion

In `rruleset_context_test.go` (package `rrule`):
1. Uncancelled `WithCancel`: a Set with a DAILY COUNT=5 rule in America/New_York, two RDATEs (one
   between occurrences, one equal to an occurrence), a DATE-TIME EXDATE and a DATE EXDATE: drained
   values equal `set.All()`; errFn nil.
2. **Round 2 finding 1:** a COUNT=1 rule yielding 1 January and an RDATE on 2 January, uncancelled
   `WithCancel` → both values, then false, errFn nil.
3. An RDATE-only Set (no rule) → equals `All()`.
4. Cancel with a value pending → false, `Canceled`, and false again after.
5. Already-done context → nothing, `Canceled`, without building the iterator (check through the
   hook that no poll other than the construction check ran).
6. Drain to the end, cancel → nil.
7. A Set whose rule is stopped mid-search (cancel from the hook at a rule `"dayset"` poll) →
   false with `Canceled`, not exhaustion. The saved candidate is not returned.
8. `context.Background()` → equals `Iterator()`. Nil ctx panics.
9. Concurrent `IteratorContext` and `BetweenContext` on one shared `Set` from several goroutines
   under `-race` (FR-007).

### Subtask T010 – Red tests: Set poll coverage and BetweenContext

Poll coverage, same method as WP01 T003 (cancel at the first budget poll from the named site; fail
if never reached; at most one budget after):
- merge loop: a Set with 200,000 RDATEs and a sparse rule → `"merge"`;
- EXDATE loop: 200,000 EXDATEs before the first occurrence → `"exdate"`;
- priming: a never-matching rule with COUNT and no RDATEs → a rule site during priming, and the
  Set yields nothing with `Canceled`.

`BetweenContext`, rule and set:
- uncancelled equals `Between` for inc true and false, on windows before, across and after the
  schedule;
- already-done → empty non-nil slice and `Canceled`, without iterating;
- cancelled mid-window from the hook → the values collected so far (a prefix of `Between`'s) and
  `Canceled`;
- deadline in the past → `DeadlineExceeded`.

### Subtask T011 – set.iterator(sig) and Set.IteratorContext

Plan D-4, in order:
1. `IteratorContext`: nil ctx panics; `Done() == nil` → `set.Iterator()` with a nil errFn;
   already done → empty `Next`, errFn `ctx.Err()`.
2. Create the `stopSignal` before any setup.
3. Copy, classify and sort RDATE/EXDATE exactly as today (not polled: R-7 exclusion), then one
   forced poll.
4. Build the rule's iterator sharing `sig`, with `nested` set so it skips its own delivery check.
   Prime through `addGenList`; a stop during priming → empty `Next`, errFn `ctx.Err()`.
5. The closure: terminal check (`sig.stopped` or local `ended`); known exhaustion (`rlist` empty →
   local `ended`); `charge(1)` per merge turn (site `"merge"`) and per EXDATE advance (site
   `"exdate"`); after each child `Next`, if `sig.stopped`, discard the saved candidate and return
   false; a child false is exhaustion only when `sig` is not stopped; delivery check (forced,
   `"deliver"`) before returning a value.
6. Doc comment per `contracts/api.md`.

### Subtask T012 – BetweenContext on RRule and Set

Plan D-5, in `context.go`: check `done` first (already done → `[]time.Time{}`, `ctx.Err()`); else
build `IteratorContext` and run `betweenContext`, which mirrors `between` (same inclusivity and
ordering) and returns the collected slice with `errFn()`. The doc comment states that a non-nil
error means the slice is incomplete, and that appending to the result is not interrupted.

### Subtask T013 – Set.Count doc

Replace "Like RRule.Count, it walks every occurrence." guidance so it names `IteratorContext` for
counting under a deadline, matching WP01's wording on `RRule.Count`.

## Definition of Done

- The new tests fail to compile before T011/T012 and pass after.
- `Set.Iterator()`'s output is unchanged (existing suite, comparator 12), and its body is the
  nil-signal call into `set.iterator`.
- `go test ./...`, `-race`, `vet`, `gofmt -l .` pass.

## Risks

- Moving `Set.Iterator`'s body changes closure captures and could add an allocation; WP03 checks
  `allocs/op`. Run `go test -run '^$' -bench 'Set' -benchmem` before and after as a quick check.
- A child false misread as exhaustion while stopped: test 7 and WP03's mutant 2.

## Reviewer Guidance

1. Is the `stopSignal` created before priming and shared with the rule iterator?
2. Is `ended` local to the Set closure and to the rule iterator?
3. Does the Set discard its saved candidate when the child reports a stop?
4. Is there exactly one delivery check per value the Set returns, and none in the nested rule?
5. Does `BetweenContext` return a prefix of `Between`'s result when stopped?
