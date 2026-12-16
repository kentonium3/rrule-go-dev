---
work_package_id: WP03
title: Evidence and record
dependencies:
- WP02
requirement_refs:
- FR-008
- NFR-001
- NFR-002
- NFR-003
- NFR-004
- C-002
- C-004
- C-005
planning_base_branch: feat/cancellation
merge_target_branch: feat/cancellation
branch_strategy: Planning artifacts for this mission were generated on feat/cancellation. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/cancellation unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-stop-evaluation-01M9ZB9X
base_commit: 65458d17aa27f8c2c59ff62496e0e2d3e8570bee
created_at: '2026-12-16T16:02:21.920338+00:00'
subtasks:
- T014
- T015
- T016
- T017
- T018
- T019
phase: Phase 3 - Evidence
history:
- at: '2026-12-16T15:22:11Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/repro/17-cancellation/
create_intent:
- docs/repro/17-cancellation/main.go
- docs/repro/17-cancellation/README.md
- rrule_context_bench_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- docs/repro/17-cancellation/**
- rrule_context_bench_test.go
- CHANGELOG.md
- docs/issues/17-cancellation.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP03 – Evidence and record

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md`, `plan.md` (D-6), `research.md`, `contracts/api.md`;
- WP01's and WP02's code and review records, including WP01's T001, T007 and R-8 numbers;
- the prior differentials `docs/repro/15-until-every-zone/` and `docs/repro/16-everyday-queries/`
  (driver layout, v1.12.2 module copy, refusal policy, mutant runner) and their READMEs.

---

## Objective

Prove that nothing existing changed (FR-008, C-002), that the new methods equal the existing ones
when not stopped, that the costs meet NFR-002 and NFR-003, and that stop latency meets NFR-001.
Then record it all in the brief and the CHANGELOG.

## Context & Constraints

- Reuse the 15/16 differential pattern: `//go:build ignore` programs, a baseline driver built
  against a copy of the published v1.12.2 module, a candidate driver against the working tree, a
  fixed seed, and named exclusions only for cases v1.12.2 cannot finish within its timeout.
- No library code changes in this WP. If evidence shows a defect, stop, report it to the lead, and
  fix it in WP01's or WP02's files through a review cycle, not here.
- Public repo hygiene: no session IDs, bus content or home paths in repro output, READMEs or the
  brief. Write relative paths.

## Branch Strategy

Planning branch `kitty/mission-stop-evaluation-01M9ZB9X`; final merge target `feat/cancellation`.
Execution worktrees are allocated per computed lane from `lanes.json`; in this `single_branch`
mission the WP runs in the repository-root checkout.

```bash
spec-kitty agent action implement WP03 --agent claude --mission stop-evaluation-01M9ZB9X
```

## Subtasks & Detailed Guidance

### Subtask T014 – Differential driver and runner

Cases from a fixed seed (at least 1,000 random plus the fixtures of 15 and 16): rules and sets with
DST gaps and folds (America/New_York, Europe/London, Pacific/Apia, Australia/Lord_Howe), COUNT,
UNTIL, BYSETPOS, duplicate BY values, BYEASTER (including out-of-range offsets), RDATE, and DATE
and DATE-TIME EXDATE.

Comparisons:
1. **Candidate vs v1.12.2:** `Iterator` drained (capped, for example 2,000 values) and `String()`
   equal the published v1.12.2 module's. This covers the dedupe (D-3) and FR-008.
2. **New vs existing, same tree:** under `Background`, an uncancelled `WithCancel` and a
   `WithDeadline` an hour away: `IteratorContext` drained equals `Iterator`, errFn nil;
   `BetweenContext` on three random windows equals `Between`, error nil.
3. **Coverage counts:** print accepted, non-empty, empty, refused and excluded counts. At least 90%
   of cases must be accepted and non-empty.

Print `RESULT: PASS` only if every comparison holds.

### Subtask T015 – Six targeted mutants

Each mutant is a small patch applied to a temporary copy of the tree (as in 16's runner), and each
must make T014 or the unit tests report a difference:
1. the Set does not pass its signal to the rule;
2. a child false is taken as exhaustion while stopped;
3. no delivery check;
4. `stop()` keeps `remain`;
5. the error is relabelled after the end (errFn returns `ctx.Err()` after a natural end);
6. the dedupe drops a value.

Mutants 1 to 5 are not visible to the uncancelled differential, so the runner also replays the
poll-coverage and linearization tests against each mutant. Report which check caught each.

### Subtask T016 – Benchmarks

`rrule_context_bench_test.go`, with `-benchmem`, `-count=10`:
- short UTC rules and an RDATE-only Set, including construction;
- a sparse sub-daily rule;
- a far `Between` window on a dense rule;
- the New York DAILY BYSETPOS rule;
- the advisory's dense rule (from `docs/issues/14-period-buffer.md`);
- the #38 submitter's two rules (from the brief).

NFR-002: `Iterator` and existing methods on the candidate vs v1.12.2 (run the same benchmark file
against a v1.12.2 worktree; benchstat), ≤ 2% and equal B/op and allocs/op. NFR-003: uncancelled
`WithCancel` `IteratorContext` vs `Iterator` on the candidate, ≤ 5%. Report geomean and worst.

### Subtask T017 – Opt-in latency measurement

`TestContextStopLatency`, skipped unless `RRULE_LATENCY=1`. For each benchmark rule and the
poll-coverage workloads, start a drain in a goroutine, cancel after a random 1 to 50 ms, and
measure cancel-to-return. 20 runs each, `GOMAXPROCS` ≥ 2, idle machine. Report max and p95 per rule
against 10 ms. CI does not run it.

### Subtask T018 – Gates

`go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty), the suite on Go
1.16.15, `FuzzIterate` and `FuzzIterateZoned` 60 s each, golden comparator 12 against v1.12.2, and
`go run ./tools/changelog check`.

### Subtask T019 – CHANGELOG and brief

- CHANGELOG Unreleased, "Added": `IteratorContext` and `BetweenContext` on `RRule` and `Set`, linking
  https://github.com/kentonium3/rrule-go/issues/38, with one sentence on what a stop covers and the
  documented exclusions. "Changed" only if the dedupe needs a note (it shouldn't: output is
  identical; a performance note under "Fixed" is fine).
- Brief `docs/issues/17-cancellation.md`: a Verification section (differential counts, mutants and
  what caught each, benchmarks, latency table with the machine, gates, R-8 and calibration numbers
  from WP01), Known limits (R-7 exclusions), and the feature-row edits for the release step.

## Definition of Done

- `RESULT: PASS`; every mutant detected; NFR-002 and NFR-003 within bounds; latency max ≤ 10 ms on
  every rule, or the miss reported to the lead with its cause.
- All gates pass; the brief and CHANGELOG are complete.

## Reviewer Guidance

1. Does the differential compare against the published v1.12.2 module, not the working tree?
2. Are the three contexts really exercised (log a count per context)?
3. Does each mutant produce a failure, and is the catching check named?
4. Are benchmark comparisons like for like (same machine, same flags, `-count=10`)?
5. Is every exclusion named, with its reason?
