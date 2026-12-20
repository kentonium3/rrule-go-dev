---
work_package_id: WP02
title: Iterator work cap and mask reuse
dependencies: []
requirement_refs:
- NFR-002
- C-002
planning_base_branch: feat/vtimezone
merge_target_branch: feat/vtimezone
branch_strategy: Planning artifacts for this mission were generated on feat/vtimezone. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/vtimezone unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-vtimezone-01MA87CM
base_commit: 13b584779c6b70843b09c45f22e5f396ffb10e2f
created_at: '2026-12-20T00:35:46.999971+00:00'
subtasks:
- T006
- T007
- T008
- T009
- T010
phase: Phase 1 - Foundations
agent: claude
history:
- at: '2026-12-20T00:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: rrule.go
create_intent:
- rrule_workcap_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- rrule.go
- rrule_workcap_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP02 – Iterator work cap and mask reuse

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read `AGENTS.md`, and this mission's `spec.md` (NFR-002), `plan.md` (IC-02) and `research.md` R-2 and R-3 in full. R-3's "Work units" and "Allocation" bullets are the design for this WP. research.md calls the calibration step "WP02"; in this breakdown that is WP03, which uses what you build here.

---

## Objective

Give the VTIMEZONE compiler (WP03) two things in `rrule.go`, without changing any public behaviour.

1. **A private, cumulative work cap.**
   - An iterator built with it stops inside one `Next`, through the existing charge path, once the units charged across a group of iterators pass a limit.
   - A group is the observances of one VTIMEZONE, and all VTIMEZONEs of one parse.
   - The caller can tell a cap stop from natural exhaustion.
2. **Mask reuse in `iterInfo.rebuild`.**
   - `nwdaymask` (`rrule.go:712`) and `wnomask` (`rrule.go:608`) are reused when their capacity covers the year, and cleared before they are filled.
   - Every other per-year allocation in `rebuild` is audited, with the result recorded.

## Branch Strategy

- **Planning branch:** `kitty/mission-vtimezone-01MA87CM`, which targets `feat/vtimezone`. Merge target: `feat/vtimezone`.
- **Where you work:** the lane worktree from `lanes.json`.
- **Command:** `spec-kitty agent action implement WP02 --agent claude --mission vtimezone-01MA87CM`

## Ground rules

- No exported identifier (C-001). Go 1.16 builds (C-002).
- **Unchanged behaviour:** `Iterator`, `IteratorContext`, `All`, `Between`, `After`, `Before`, `AfterN`, `Count`, `Contains` and the `Set` equivalents keep their results and their poll behaviour exactly.
  - Today's context tests (`rrule_context_test.go`, `rruleset_context_test.go`) and the cancellation benchmark (`rrule_context_bench_test.go`) are the guard. Don't edit them; they must pass unchanged.
- **Hot path:** the charge sites (`rrule.go:931` to `:1564`) inline `s.units++; s.units >= s.budget`. Don't add work to that inline part. The cap is checked in `spent`, which runs once per `pollUnits` (4096) units, so its precision is one budget. That is enough for a cap of millions of units.
- **Test-first (charter):** T006 is written and red before T007 to T009. Record the red run.

## Suggested shape

```go
// workCap bounds the iterator work a group of capped iterators may spend.
// limit <= 0 means no limit at this level; parent, if set, is charged too.
type workCap struct {
	used, limit int
	parent      *workCap
}

// errWorkCap is the stop reason a capped iterator records.
var errWorkCap = errors.New("rrule: work limit reached")
```

- **Field:** `stopSignal` gains `cap *workCap`.
- **`spent`:** when `cap != nil`, `spent` adds `s.units` to the cap and its parents before resetting `s.units`. If any level's `used` passes its `limit`, it latches a stop with `err = errWorkCap`, not `ctx.Err()`.
- **No context:** a capped signal may have no context. `latch` must not call `ctx.Err()` on a nil ctx, and `poll` must work with a nil `done`. A receive from a nil channel in a `select` with `default` never fires, so that already works, but say so in a comment.
- **The remainder:** units still below one budget when an iterator ends naturally must be charged too. Add a small `flush` that the compiler calls when an observance ends, so many short observances cannot each spend 4095 units for free.

The names are suggestions. Document the contract WP03 relies on: how to build a capped iterator, how to tell a cap stop, and how to flush.

## Subtasks

### T006 Tests first (`rrule_workcap_test.go`)

1. **A never-matching rule stops inside one `Next`:** `FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=30` from year 0 with a small cap, for example 50,000 units. The first `Next` returns false. The signal reports `errWorkCap`. The units charged are within one `pollUnits` of the cap.
2. **Group accounting:** two capped iterators share one zone-level cap. The second stops after the first spent most of the cap. A parse-level parent cap stops a third iterator under a different zone cap.
3. **Flush:** 100 iterators of `FREQ=YEARLY;COUNT=1` from 2000, each well under one budget, all charge the cap once flushed. Assert the total `used` is at least 100 times one iterator's units.
4. **No cap means no change:**
   - `IteratorContext` with a cancellable context gives the same values and the same `hook` poll sequence as before, on a fixed rule (use the existing `signalCreated` and `hook` test hooks);
   - a plain `Iterator` is unaffected.
5. **Mask reuse gives identical results:** compare all occurrences with a copy of the old code, kept in the test file as a reference iterator or compared against recorded expected values, for:
   - an ordinal BYDAY YEARLY rule (`BYMONTH=3;BYDAY=2SU`, `BYDAY=-1SU`, `BYDAY=1MO,-1FR`) across a leap year and a non-leap year;
   - a MONTHLY ordinal BYDAY rule over 30 years;
   - `BYWEEKNO=1;BYDAY=MO`, `BYWEEKNO=53`, `BYWEEKNO=-1` across years with 52 and 53 ISO weeks, under several WKSTs.
6. **Allocation drops:**
   - `testing.AllocsPerRun`, or a `testing.Benchmark` with `ReportAllocs`, over 1,000 years of `BYMONTH=3;BYDAY=2SU` shows the per-year mask allocation gone. Assert the bytes per year fall by at least the mask size (about 3 KB). Today's figure is about 25 MB for the Outlook shape from 1601 (R-2).
   - The same over `BYWEEKNO=1;BYDAY=MO` from year 0.
7. **Clone and concurrency:** `go test -race` on two goroutines iterating clones of one ordinal-BYDAY rule. Masks are per iterator, never shared through the `RRule`.

### T007 Cumulative cap on `stopSignal`

Implement the shape above.
- A cap stop halts through the existing `budgetSpent` and `halt` path, so buffers are cleared as for a cancellation.
- `errValue` returns `errWorkCap` after a cap stop.
- **Overflow:** keep `used` and `limit` as `int`. 64-bit is ample. On 32-bit (`GOARCH=386`) the caps WP03 sets stay far below 2^31; say so in a comment.

### T008 Capped iterator constructor

- **Constructor:** a private constructor on `*RRule`, for example `cappedIterator(cap *workCap) (next Next, sig *stopSignal)`. It builds a `contextIterator` with a `stopSignal{budget: pollUnits, cap: cap}` and no context, and runs `initIterator` as `iteratorContext` does.
- **Return value:** `nextContext`, so cap stops behave exactly as cancellation does.
- **`signalCreated`:** don't call it for capped iterators, or check that the existing tests tolerate it. Record which.

### T009 Mask reuse and audit

- **`nwdaymask`:**
  - if `cap(info.nwdaymask) >= info.yearlen`, reslice it to `yearlen` and zero it with a loop (Go 1.16 has no `clear`);
  - otherwise allocate.
- **`wnomask`:** the same, with length `yearlen+7`.
- **Why it is safe:** the masks belong to the iterator's own `iterInfo` (`rrule.go:847`, `:1909`), so reuse cannot leak between iterators. Check that no other code keeps a reference to an old mask across a rebuild, and record what you checked.
- **Audit:** list every allocation `rebuild` makes per year or month, for example the `ranges` slice for ordinal BYDAY and anything in the `byeaster` path. Mark each as fixed, bounded or left alone (with the reason) in a comment block above `rebuild` and in the review notes. Fix only what is per-year and unbounded in size, keeping the change small (AGENTS.md rule 5).

### T010 WP02 gates

- `go test ./...`, `go test -race ./...`, `go vet ./...` and `gofmt -l .`.
- `go test -run=^$ -fuzz=FuzzIterate -fuzztime=60s` (charter RRULE-002).
- **Benchmarks:** run the cancellation benchmark (`rrule_context_bench_test.go`) and the query benchmarks (`rrule_query_bench_test.go`) 10 times before and after, with benchstat. No significant regression (p < 0.05, more than 2%) is accepted without a recorded reason.
- `GOARCH=386 go test .`
- Go 1.16.15: `go build ./... && go vet ./...`, plus `go test .` if the session allows it.
- Golden: `go run ./docs/repro/12-calendar-text-interop/main.go` against a v1.14.0 baseline tree, as the comparator's README describes. 0 differences, since this WP changes no output.
- Mutation (R-9, "removing the iterator work cap"): disable the cap check in `spent` and record that T006 cases 1 to 3 turn red.

## Definition of Done

- Only `rrule.go` and `rrule_workcap_test.go` change.
- T006 passes, and the context and query tests pass unchanged.
- The allocation figures before and after are in the review notes, together with the audit.

## Reviewer guidance

- Check that the inline charge sites are byte-for-byte unchanged, and that the cap is read only in `spent` and `flush`.
- Check `latch` and `poll` with a nil context.
- Check that the cleared masks are fully rewritten each rebuild: no stale ones leaking from the previous year, especially for the 7 extra days of `wnomask`.
- Check that benchstat shows no regression for uncapped iteration.
