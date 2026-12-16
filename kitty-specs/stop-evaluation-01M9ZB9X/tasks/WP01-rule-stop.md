---
work_package_id: WP01
title: Rule iterator stop, accounting and dedupe
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-005
- FR-006
- FR-009
- NFR-001
- C-001
- C-003
planning_base_branch: feat/cancellation
merge_target_branch: feat/cancellation
branch_strategy: Planning artifacts for this mission were generated on feat/cancellation. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/cancellation unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-stop-evaluation-01M9ZB9X
base_commit: 57e9e3d0f432ae2e31cf15a82b70385248b1dc34
created_at: '2026-12-16T15:26:21.397574+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
- T008
phase: Phase 1 - Rule iterator
history:
- at: '2026-12-16T15:22:11Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: rrule.go
create_intent:
- rrule_context_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- rrule.go
- rrule_context_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP01 – Rule iterator stop, accounting and dedupe

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md`, `plan.md` (D-1 to D-3 and D-6), `research.md` (R-1 to R-8),
  `data-model.md`, `contracts/api.md` and `reviews/post-plan.md` (both rounds);
- the brief `docs/issues/17-cancellation.md`.

---

## Objective

Add `(r *RRule) IteratorContext(ctx context.Context) (next Next, err func() error)` with the
contract in `contracts/api.md`, built on a `stopSignal` shared through a pointer on `rIterator`.
Charge weighted work units at every generation site so a cancelled context is seen within one
`pollUnits` budget. Deduplicate the private BY lists in `buildRRule` and drop BYEASTER offsets that
can never apply, so no single generation step is unbounded on accepted input. `Iterator()` and
every existing method keep their output and allocations exactly (FR-008, NFR-002).

## Context & Constraints

- The iterator internals are in `rrule.go`: `rIterator` (struct at about line 642), `generate`,
  `prepare`, `expand`, `advance`, `emit`, `offer`, `release`, `finish`, `exhaust`, `next`, and
  `newIterator`. `iterInfo.rebuild` and `fillTimeSet` sit above them. Read all of them before
  editing; the period-buffer fix (v1.12.2) and M2's `frontier`/`pastUntil` are recent and subtle.
- `rIterator` is 688 bytes on linux/amd64, in the 704-byte allocation class. The added `sig`
  pointer and `ended` bool must keep it at or under 704 (T007 asserts it).
- Legacy path cost: `charge` on a nil `sig` must be one nil check and a return. Keep `charge` small
  enough to inline (check with `go build -gcflags=-m 2>&1 | grep charge`).
- Do not edit `rruleset.go` or `util.go` (WP02 owns them). Do not change `between`, `all`,
  `before` or `after`.
- Go 1.16: no generics, no `min`/`max` builtins, no `math.MaxInt`; `context` is standard library.
- Public repository: no session IDs, bus content or home paths in code, tests or commits.
- Conventional Commits; scoped `git add`; never force-push or stash; no closing keywords.
- Implementer: Claude Opus 5.5. Reviewer: Codex gpt-6.1-sol, read-only (C-004). Record both.

## Branch Strategy

Planning branch `kitty/mission-stop-evaluation-01M9ZB9X`; final merge target `feat/cancellation`.
Execution worktrees are allocated per computed lane from `lanes.json`; in this `single_branch`
mission the WP runs in the repository-root checkout. Commit the WP's work before moving it to
`for_review`.

```bash
spec-kitty agent action implement WP01 --agent claude --mission stop-evaluation-01M9ZB9X
```

## Subtasks & Detailed Guidance

### Subtask T001 – Feasibility first: the NFR-003 dense benchmark

**Purpose**: plan D-6 and Codex round 2 finding 8. One non-blocking receive per delivered value is
the minimum the linearization rule allows. Prove it fits NFR-003 (≤ 5% over `Iterator`) before
building the rest.

**Steps**:
1. Add the minimal skeleton in `rrule.go`: the `stopSignal` type (plan D-1), the `sig` and `ended`
   fields on `rIterator`, and a provisional `IteratorContext` whose `next` runs the existing `next`
   followed by the delivery check (`select { case <-done: …stop… ; default: }`). No charges yet.
2. In `rrule_context_test.go`, add `BenchmarkContextFeasibility` with sub-benchmarks, each as
   `Iterator` and as an uncancelled `context.WithCancel` `IteratorContext`:
   - the cheapest dense rule: `FREQ=SECONDLY;COUNT=100000` UTC, drained;
   - `FREQ=DAILY;COUNT=10` UTC, including construction (short call);
   - `FREQ=HOURLY;COUNT=24` in America/New_York, including construction.
3. Run `go test -run '^$' -bench ContextFeasibility -benchmem -count=10 .` and benchstat the pairs.

**Decision gate**: if any pair is more than 5% slower, stop the WP and send the numbers to the lead.
The plan records a decision (relax the per-value check, or widen NFR-003) before further code. If
all pass, record the numbers in the review handoff and continue.

### Subtask T002 – Red tests: rule linearization, precedence and errFn

**Purpose**: FR-002, FR-003, FR-006 and the D-1 linearization rule.

Table-driven, in `rrule_context_test.go` (package `rrule`):
1. Uncancelled `WithCancel`: drained values equal `Iterator()`'s for a DAILY COUNT=5 rule; errFn nil.
2. COUNT=1: take the value, cancel, call `Next` → false, errFn nil (known exhaustion wins).
3. Drain a COUNT=3 rule to false, then cancel, call again → false, errFn still nil.
4. A value buffered (a BYHOUR=9,10,11 DAILY rule after the first value), cancel, `Next` → false,
   errFn `context.Canceled`; a further `Next` → false.
5. Already-cancelled context at construction → first `Next` false, errFn `Canceled`.
6. An empty rule (never matches, with COUNT) built with an already-done context → `Canceled`
   (FR-006 precedence); the same rule drained uncancelled, then cancelled → nil.
7. `WithDeadline` in the past → `context.DeadlineExceeded`.
8. `context.Background()`: equals `Iterator()`, errFn nil; nil ctx panics (`recover` in the test).
9. Two goroutines each run their own `IteratorContext` on one shared `RRule` (race test, FR-007).

Run before T004: the file must fail to compile (red). Save the summary for the review note.

### Subtask T003 – Red tests: deterministic poll coverage

**Purpose**: FR-005 and NFR-001 without wall clocks (plan D-6, Codex round 2 finding 7).

The test hook is `sig.hook func(site string, forced bool)`, set through a test-only helper, for
example `iteratorContextWithHook(r, ctx, hook)`. Sites are short constants:
`"dayset"`, `"rank"`, `"timeset"`, `"expand"`, `"advance"`, `"rebuild"`, `"release"`, `"exhaust"`,
`"deliver"`.

For each workload class, the test cancels the context inside the hook at the first **budget** poll
(`forced == false`) whose site is the named one. It fails if that site never polls. After the
cancelling poll, it counts the units charged (have `charge` report units to the hook through a
second test counter) and asserts at most one `pollUnits` budget ran. Then `Next` must return false
with `Canceled`. An uncancelled control on the same rule must produce a value or end naturally.

Workloads (rule side; the Set classes are WP02's):
- sparse period loop: `FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=30;COUNT=1` (never matches) → `"dayset"`
  or `"rebuild"`;
- dense expansion: `FREQ=YEARLY;BYHOUR=0,…,23;BYMINUTE=0,…,59` → `"expand"`;
- sub-daily attempt loop: an accepted, reachable but sparse rule that makes many `advance`
  attempts between values, for example `FREQ=MINUTELY;INTERVAL=7;BYHOUR=3;BYMINUTE=5` (confirm
  through the hook that `"advance"` polls before the first value) → `"advance"`;
- timeset rebuild: `FREQ=HOURLY;BYMINUTE=0..59;BYSECOND=0..59;BYMONTH=12` → `"timeset"`;
- pending drain: Pacific/Apia DTSTART 2011-12-29, a sub-daily rule across the 2011-12-30 gap →
  `"release"` or `"exhaust"`;
- BYSETPOS ranking: the New York YEARLY rule from R-2 → `"rank"`;
- duplicate-heavy lists: `BYYEARDAY` with 100,000 copies of 366 → must reach `"dayset"` with the
  dedupe making each period cheap (and see T006).

### Subtask T004 – IteratorContext, nextContext, stop() and the no-signal path

**Steps** (plan D-1):
1. `IteratorContext(ctx)`: nil ctx panics with a clear message; `ctx.Done() == nil` returns
   `r.Iterator()` and `func() error { return nil }`; an already-done ctx returns a `Next` that
   yields nothing and an errFn returning `ctx.Err()` (precedence); otherwise build with
   `newIterator`, attach a fresh `stopSignal`, and return `nextContext`.
2. `nextContext` follows the five steps in D-1 exactly: terminal check; known exhaustion
   (`finished && remain empty` → local `ended`, nil); `generate`; pop (empty → `ended`); delivery
   check (forced poll; closed → `stop()`, false).
3. `stop()` sets `sig.stopped`, `sig.err = ctx.Err()`, `finished`, and clears `pending`,
   `remain.storage` and `remain.backup`.
4. A rule iterator nested in a Set skips its own delivery check: add a private flag or constructor
   parameter WP02 can set (`nested bool`), defaulting to false.
5. Doc comment per `contracts/api.md`, verbatim unless the contract is wrong (then fix both, and
   say so in the review note).

### Subtask T005 – Charge sites

Per the D-2 table: `prepare` day-set filter `len(dayset)`; BYSETPOS ranking the segments and
gap-window entries built; `fillTimeSet` call sites `len(timeset)`; `expand` 1 per candidate;
`advance` 1 per sub-daily attempt; `iterInfo.rebuild` `yearlen` (charge at the call site in the
iterator, since `iterInfo` has no `sig`); `release` and `exhaust` 1 per pending instant emitted.

A charge reporting a stop returns through the existing "ended" path of that function. For
`release` and `exhaust`, stop leaves the rest unemitted (`stop()` clears them). Every charge on the
legacy path must be a no-op; the existing suite and comparator must not move.

### Subtask T006 – Deduplicate private BY lists and bound BYEASTER

**Red test first**: `TestDuplicateByValuesCostOneValue` builds `BYYEARDAY` with 100,000 copies of
366 and asserts the first 10 occurrences equal those of `BYYEARDAY=366`, and that `String()` still
prints all the copies (`OrigOptions` untouched). Add a timing-free check through the hook: units
charged per period with the duplicate list equal those with one value.

Then in `buildRRule`, deduplicate `bymonth`, `byyearday`, `byweekno`, `byeaster`, `bysetpos`,
`bymonthday`, `bynmonthday`, `byweekday`, `bynweekday` into new slices, first-seen order, using
`uniqueInts` and a `Weekday` equivalent. Never mutate `arg`'s slices in place (M4's Clone relies
on `OrigOptions` being untouched).

BYEASTER: drop offsets outside −116 to 373; if that empties a non-empty list, keep one sentinel
outside the range so the filter still rejects every day. Test: a million distinct offsets
`1000000…` yields no occurrence, quickly, as the original list did on v1.12.2 (compare with a
small sample of out-of-range offsets on v1.12.2 semantics: no occurrences).

### Subtask T007 – Size class, R-8 measurements and pollUnits calibration

1. `TestRIteratorSizeClass`: `unsafe.Sizeof(rIterator{}) <= 704` on 64-bit (skip on 32-bit).
2. R-8: measure the worst BYSETPOS selection (all 732 signed positions, dense YEARLY timeset, in
   America/New_York and Pacific/Apia) and DAILY `INTERVAL=2900000` cursor normalization from 2026.
   If either exceeds 1 ms, add a charge at that site (per position, per month) and say so.
3. R-3 calibration: time one unit on the slowest forms and set `pollUnits` so a budget stays under
   1 ms. Keep 4,096 if it fits.
4. Report all numbers and the machine in the review handoff; WP03 copies them into the brief.

### Subtask T008 – RRule.Count doc

M3 merged first, so this mission adds the reference: replace "To count under a deadline, iterate
and count." with a sentence naming `IteratorContext`, for example "To count under a deadline,
count the values of IteratorContext."

## Definition of Done

- T001's benchmark passes NFR-003, or the WP stopped at the gate with a lead decision recorded.
- `rrule_context_test.go` failed to compile before T004 and passes after; every workload class
  reaches its named site.
- `go test ./...`, `go test -race ./...`, `go vet ./...` and `gofmt -l .` pass; the existing suite
  and `docs/repro` comparator 12 are unchanged.
- The size-class test passes; R-8 and calibration numbers are in the handoff.
- No edits outside `rrule.go` and `rrule_context_test.go`.

## Risks

- A charge inside a hot loop that the compiler won't inline: check `-gcflags=-m`.
- A stop inside `release`/`exhaust` that leaves `remain` holding values: `stop()` clears it; a
  test covers it (T003 pending drain).
- BYSETPOS dedupe: `appendSelected` already merges equal instants; ranking positions are not
  renumbered. Keep a test with duplicate BYSETPOS values against the single-value result.

## Reviewer Guidance

1. Does `nextContext` follow D-1's five steps in order, with no entry poll?
2. Is `ended` local and `stopped` shared?
3. Is every D-2 site charged, and is each charge a no-op on the legacy path?
4. Does the dedupe allocate new slices and leave `OrigOptions` and `String()` untouched?
5. Does each poll-coverage test fail if its site never polls?
6. Are the T001 benchmark numbers within 5%?
