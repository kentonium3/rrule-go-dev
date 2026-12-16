---
work_package_id: WP02
title: 'Evidence: differential, benchmarks, gates and record'
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-006
- NFR-001
- NFR-003
- C-006
- SC-001
- SC-004
- NFR-002
- SC-002
- SC-003
planning_base_branch: feat/everyday-queries
merge_target_branch: feat/everyday-queries
branch_strategy: Planning artifacts for this mission were generated on feat/everyday-queries. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/everyday-queries unless the human explicitly redirects the landing branch.
subtasks:
- T008
- T009
- T010
- T011
- T012
phase: Phase 2 - Evidence
history:
- at: '2026-12-16T12:05:38Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/repro/16-everyday-queries/
create_intent:
- docs/repro/16-everyday-queries/main.go
- docs/repro/16-everyday-queries/baseline/main.go
- docs/repro/16-everyday-queries/candidate/main.go
- docs/repro/16-everyday-queries/README.md
- rrule_query_bench_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- docs/repro/16-everyday-queries/**
- rrule_query_bench_test.go
- docs/issues/16-everyday-queries.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP02 – Evidence: differential, benchmarks, gates and record

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md`, `plan.md` (test and evidence plan, items 2 to 5), `research.md`,
  `contracts/api.md` and `reviews/post-plan.md`;
- WP01's code and tests, and `docs/repro/15-until-every-zone/` (the previous differential: its
  runner, driver and README are the pattern to follow).

---

## Objective

Prove, against the published v1.12.2 module, that `AfterN`, `Count` and `Contains` give the answer
of their compositions on every case; that a wrong answer in any one method would be caught; that
`AfterN` and `Contains` do one walk and `Count` keeps nothing; that nothing existing changed. Then
record the evidence in the brief.

## Context & Constraints

- The repro programs are `//go:build ignore` (and `// +build ignore` for Go 1.16) under
  `docs/repro/16-everyday-queries/`; they import the module, so each driver is built against its
  own tree, as in `docs/repro/15-until-every-zone/main.go` (`build()` copies the driver into the
  tree with a `go.mod` replace).
- The baseline driver must compile against v1.12.2, so it uses only `Iterator`, `All` and
  `After`. The candidate driver calls the new methods. Never compare a method with itself.
- Do not change library code in this WP. A defect found here goes back to WP01.
- Public repository hygiene as in WP01.

## Branch Strategy

Planning branch `kitty/mission-everyday-queries-01M9ZBAY`; final merge target
`feat/everyday-queries`. Repository-root checkout (`single_branch`). Commit before `for_review`.

```bash
spec-kitty agent action implement WP02 --agent claude --mission everyday-queries-01M9ZBAY
```

## Subtasks & Detailed Guidance

### Subtask T008 – Differential drivers

**Purpose**: one JSON line per case and query, from each tree.

Shared case format (JSON array):

```json
{"id": "...", "groups": ["method:AfterN", "form:set", "zone:America/New_York"],
 "lenient": true, "lines": ["DTSTART;TZID=...", "RRULE:...", "RDATE...", "EXDATE..."],
 "loc": "America/New_York", "form": "rule|set",
 "queries": [{"kind": "aftern|count|contains", "t": "RFC3339Nano", "n": 3, "inc": true}]}
```

*Superseded 2026-12-16 in implementation: one shared `driver/common.go` with `driver/baseline.go`
or `driver/candidate.go`, and a plan pass, replace the two directories below (reviews/WP02.md).*

- `baseline/main.go` (built against v1.12.2): parses with `Parser{Lenient}` and
  `RRuleSetFromLines(lines, loc)`; for `form: rule` uses `set.GetRRule()`. Answers:
  - aftern: n ≤ 0 → `[]`; else iterate `Iterator()`, skip with `After`'s test, take n.
  - count: drain `Iterator()` with a per-case time limit; report `{"count": k}` or
    `{"timeout": true}`.
  - contains: iterate to the first value at or after t; report whether it equals t.
- `candidate/main.go` (built against the candidate): `AfterN`, `Count` (report count or
  `"unbounded"` when `errors.Is(err, rrule.ErrUnbounded)`), `Contains`.
- Both print RFC 3339 UTC times and run each case under a time limit, exiting with status 3 on a
  timeout so the runner restarts after it (pattern from repro 15's driver).

### Subtask T009 – Runner, cases, groups and mutants

**Purpose**: the comparison and its positive controls.

`main.go` (flags `-baseline-tree`, `-work`, `-timeout`, `-jobs`, `-seed`):
1. **Cases**: rules and sets in America/New_York, America/Sao_Paulo, Pacific/Apia,
   Australia/Lord_Howe and UTC, each frequency, COUNT and UNTIL (both, in both orders, lenient);
   DST gap and fold days (New York 2027-03-14 and 2027-11-07; Sao Paulo 2018-11-04 midnight gap;
   Apia 2011-12-30; Lord Howe half-hour changes); sets with RDATE, DATE-TIME EXDATE, DATE EXDATE,
   RDATE+EXDATE on one instant, RDATE equal to a rule occurrence, and the equal-instant/other-date
   RDATE under a DATE EXDATE; an empty set; an RDATE-only set; the zero time as an RDATE. Plus
   seeded random rules (BY parts from small domains, as repro 15's `randomCases`), all with COUNT
   or UNTIL so the baseline finishes.
2. **Queries** per case, computed from the baseline's `All()` (run once to plan the queries):
   t at each of the first 5 occurrences and at 3 later ones, ±1 s, +500 ms, before DTSTART, after
   the end, and the zero time; n in {0, 1, 3, remaining, remaining+5}; inc both ways; one count.
3. **Unbounded policy** (separate group `policy:unbounded`): schedules with neither COUNT nor
   UNTIL, including a sparse YEARLY rule and the `empty` rule (both end quickly on v1.12.2), and a
   dense MINUTELY rule (does not). The candidate must report `"unbounded"` for every one,
   whatever the baseline's runtime. The baseline's count is not compared for this group.
4. **Groups**: `method:{AfterN,Count,Contains}` × `form:{rule,set}`, plus zones and set-edge
   groups. Every case must be compared; a baseline timeout in a non-policy case fails the run
   (cases are chosen to finish).
5. **Mutants**, each a copy of the candidate with one exact replacement that must match once:
   - M-a: `afterN`'s inc inverted;
   - M-c: `countOccurrences` adds one when it counted at least one value;
   - M-m: `isOccurrence` returns true when the first value at or after dt is the next occurrence;
   - M-u: `bounded` always true (accepts unbounded schedules).
   M-a, M-c and M-m must each make their own method's comparison fail in every
   `method:X × form:Y` group of that method; M-u must fail `policy:unbounded`. A mutant that
   leaves a group unchanged fails the run.
6. Print counts per group, the mutant detection table, and `RESULT: PASS` or exit non-zero.

### Subtask T010 – Benchmarks

**Purpose**: NFR-001 and NFR-002, in `rrule_query_bench_test.go`. It uses the new API, so it
runs on the candidate only; each method is compared with its composition in the same run.

Schedules: a DAILY rule in America/New_York (UNTIL far enough for 10,000 occurrences) and a set
(the same rule plus 20 RDATEs and 20 EXDATEs). t = the 500th occurrence.
- `AfterN/50`: `AfterN(t, 50, false)`; matched loop: skip with `After`'s test over `Iterator()`,
  append 50 to a slice with capacity 50 (the 1.2× bound); `After×50`: 50 chained
  `After(prev, false)` calls (the tenth bound).
- `Contains`: `Contains(t)` against `After(t, true)` (1.1×).
- `Count/100` and `Count/10000` (COUNT=100 and COUNT=10000): `Count()` against a drain of
  `Iterator()` that discards values (allocs/op equal), and `len(All())` for contrast.
Run `-count=10`, compare with benchstat, and record the ratios. If a bound fails, report it to
the lead rather than loosening it.

### Subtask T011 – Gates

`go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty), Go 1.16.15
(`GOTOOLCHAIN=local GOFLAGS=-mod=mod mise exec go@1.16.15 -- go test -count=1 ./...`),
`FuzzIterate` and `FuzzIterateZoned` 60 s each, comparator `docs/repro/12-calendar-text-interop`
against v1.11.1 with its overrides (`RESULT: PASS`, with no new listed differences).

### Subtask T012 – Record

- `docs/repro/16-everyday-queries/README.md`: what the differential compares, the cases and
  groups, the mutants, how to run it, and the latest results.
- `docs/issues/16-everyday-queries.md`: a `## Verification` section (implementer and model, date,
  red/green, differential counts and mutant table, benchmark ratios, gates); under Known limits,
  R-5 (32-bit `int` range of `Count`); and a `## Release step: feature matrix` section with the
  exact `docs/features.json` row edits for the release (Next N: rrulego `yes`, note
  `AfterN(dt, n, inc)`, remove `planned`; Count: `yes`, `Count() (int, error)`; Membership: `yes`,
  `Contains(dt)`), which the lead applies when the rrulego version moves to v1.13.0.

## Definition of Done

- The differential prints `RESULT: PASS`; each mutant fails its own groups; M-u fails the policy
  group.
- Benchmark ratios meet NFR-001 and NFR-002, or the shortfall is reported to the lead.
- All gates pass; the brief and README carry the numbers; no private material.

## Risks

- Building the baseline driver against the candidate by mistake (check the module path the build
  resolves; the mutants must differ from the candidate, and the baseline must not have `AfterN`).
- Query times computed from the candidate rather than the baseline.
- A random case that does not finish on the baseline: keep COUNT or UNTIL on every random rule.

## Reviewer Guidance

The reviewer is Codex (gpt-6.1-sol, read-only). Check that each side is built against its own
tree; that every case and query is compared and none silently dropped; that the mutants are
meaningful per group; that the benchmark workloads are matched as stated; and that the recorded
numbers match the runs.
