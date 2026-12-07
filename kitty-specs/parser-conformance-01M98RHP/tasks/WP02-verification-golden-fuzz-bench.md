---
work_package_id: WP02
title: 'Verification: golden comparison, fuzzing, benchmarks'
dependencies: [WP01]
requirement_refs:
- NFR-001
- NFR-002
- NFR-003
- SC-003
planning_base_branch: fix/parser-conformance
merge_target_branch: fix/parser-conformance
branch_strategy: Planning artifacts for this mission were generated on fix/parser-conformance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/parser-conformance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-parser-conformance-01M98RHP
base_commit: 833fab6f868c138688450ab7e297824bd3473343
created_at: '2026-12-07T20:12:38.338214+00:00'
subtasks:
- T010
- T011
- T012
- T013
- T014
- T015
phase: Phase 2 - Verification and docs
history:
- at: '2026-12-07T18:10:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/repro/09-parser-conformance/
create_intent:
- docs/repro/09-parser-conformance/main.go
- docs/repro/09-parser-conformance/README.md
- docs/repro/09-parser-conformance/corpus-conformance.json
- docs/repro/09-parser-conformance/driver/main.go
- str_conformance_fuzz_test.go
- parse_bench_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- docs/repro/09-parser-conformance/**
- str_conformance_fuzz_test.go
- parse_bench_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP02 – Verification: golden comparison, fuzzing, benchmarks

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order: `AGENTS.md`, `.kittify/charter/charter.md`, this mission's `spec.md`,
`plan.md`, `research.md`, `data-model.md`, `contracts/parser-api.md`, `quickstart.md`,
`reviews/post-plan-review-{1,2,3,4}.md`, and WP01's prompt and merged code (this WP depends on it).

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

- NFR-001 / SC-003: the golden comparison against v1.10.0 passes under the rules of research R-8,
  over `corpus-dst`, `corpus-forms`, `corpus-gap` (997 rows) and a new `corpus-conformance`, and
  every doctored-output sensitivity check is detected.
- NFR-002: `FuzzParseConformance` runs 60 s with 0 failures, panics or hangs; race-clean.
- NFR-003: parse benchmarks within 10% of v1.10.0 (median of interleaved runs).

## Context & Constraints

- Existing harness: `docs/repro/05-07-backlog/golden/main.go` and its `README.md` (build commands,
  killable per-fixture subprocess, first-16 sampling, digest of canonical JSON rows). The 05-07
  committed baselines describe `76c646d`, not v1.10.0: do not compare against them.
- `docs/repro/*` programs are `//go:build ignore` (or live in their own `main` packages under
  `docs/repro/`) and import `github.com/kentonium3/rrule-go`. Building against v1.10.0 means a
  separate worktree or module copy at tag `v1.10.0` (the public tag exists in the upstream
  history fetched as `kentonium3/rrule-go`; in this repo use the commit the release came from, or
  a temporary module with a `replace` to a v1.10.0 checkout under the scratch area). Document the
  exact commands in the README; never commit absolute paths.

## Branch Strategy

- Planning branch: `fix/parser-conformance`; final merge target: `fix/parser-conformance`.
- Execution worktrees are allocated per computed lane from `lanes.json`; the claim waits until
  WP01 is approved. Implement with
  `spec-kitty agent action implement WP02 --agent claude --mission parser-conformance-01M98RHP`.
- Commits: Conventional Commits ending with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`;
  scoped `git add`; no closing keywords; no private material or absolute home paths (public repo).

## Subtasks & Detailed Guidance

### Subtask T010 – Extended driver and self-check

- Copy the 05-07 driver into `docs/repro/09-parser-conformance/driver/` and extend it:
  - per-row `limit` (default 16) for occurrences, and an `exhausted` flag as today;
  - parse calls and sentinel classification moved into one small file per build tag:
    `baseline` (v1.10.0 functions; `nonconforming` always false), `default` (`rrule.Parser{}`)
    and `lenient` (`rrule.Parser{Lenient: true}`);
  - sets without a DTSTART are parsed as written; record parse success and the unanchored
    `String()` first, then anchor evaluation with `Set.DTStart(<fixed time>)` (never `time.Now()`);
  - new fields (`nonconforming`, `unanchored_string`) tagged `omitempty`.
- Build constraints (analysis F8): every file in `driver/` carries a build constraint (tags
  `pcbaseline`, `pcdefault`, `pclenient`, e.g. `//go:build pcbaseline || pcdefault || pclenient`
  on the shared file), and `main.go` keeps `//go:build ignore`, so plain `go vet ./...`,
  `go build ./...` and `go test ./...` stay green. Run those three as part of this subtask.
  Build each variant by naming its files explicitly, which bypasses the constraints, e.g.
  `go build -o <out> ./docs/repro/09-parser-conformance/driver/main.go ./docs/repro/09-parser-conformance/driver/parse_default.go`
  (run from the tree being measured); the comparator, the self-check and the README use the same
  form.
- Self-check: build the original 05-07 driver and the extended `baseline` driver against the same
  v1.10.0 source and run both over the three existing corpora; outputs must be byte-identical.

### Subtask T011 – Conformance corpus

- `corpus-conformance.json`: every catalogue form (checks 0–10) marked `expect_reject` with
  `expected_part` (part=value as written); a permitted control for each; the positive grammar
  controls; sets containing forbidden and invalid lines; every DTSTART path in R-8 (shared DTSTART
  before/after RRULE; matching, conflicting and repeated inline DTSTART; bare and `VALUE=DATE`
  starts; fragments without DTSTART with floating, DATE and UTC UNTIL; overwritten RRULE lines;
  EXRULE time-part validation); `limit` up to 400 on accepted rows with COUNT.
- Every `expect_reject` row must be accepted by v1.10.0 (the comparator enforces it).
- Existing corpora are inherited and are never edited (`docs/repro/05-07-backlog/golden/` and
  `docs/repro/08-dst-gap/corpus-gap.json`). If an existing accepted row is a forbidden form, mark
  it in an overlay file `docs/repro/09-parser-conformance/overrides.json` (row id → `expect_reject`,
  `expected_part`, RFC citation); the comparator applies the overlay. An overlay row must be one
  the RFC forbids; otherwise the check is wrong, and that goes back to WP01.
- DATE-start time parts (BYHOUR with a `VALUE=DATE` DTSTART) are accepted rows, not
  `expect_reject` (check 11 withdrawn; research R-1 item 10).
- Rows rejected by v1.10.0 that are set RRULE-line failures carry `expected_cause`, written by hand
  from the effective shared DTSTART and location, never copied from candidate output. Include the
  05-07 fixture `shared-overwritten-pos0` pattern.

### Subtask T012 – Comparator and sensitivity checks

- `main.go` builds the driver as `baseline` against v1.10.0 and as `default` and `lenient` against
  the candidate, runs all four corpora, and applies R-8:
  - accepted, not `expect_reject`: identical in both modes (string, occurrences, exhaustion);
  - `expect_reject`: identical in lenient mode; under the default `nonconforming == true` and the
    message contains `expected_part`, checked separately;
  - rejected by v1.10.0: still rejected in both modes; identical text except set RRULE-line
    failures, which must equal `invalid RRULE line "<line>": ` + `expected_cause`;
  - anything else fails, with the row id and both values printed.
- Sensitivity: doctor outputs and require detection of: a lenient row changed; an `expect_reject`
  row accepted; an unexpected rejection; a `String()` change; a wrapped cause changed identically
  in both candidate outputs; a cleared `nonconforming` flag; a changed exhaustion flag. Exit
  non-zero if any doctoring goes undetected.
- `README.md`: purpose, exact build and run commands, the rules, and how to add a row.

### Subtask T013 – `FuzzParseConformance` [P]

- In `str_conformance_fuzz_test.go`: build rule text from fuzz bytes choosing FREQ, parts from all
  BY* domains (including signs, leading zeros, zero ordinals, repeats, COUNT/UNTIL, DATE vs
  DATE-TIME DTSTART), within a bounded size.
- An independent predicate written in the test (from the RFC productions and §3.3.10 rules, not by
  calling the library's checks) decides conformance. Assert: default success ⇒ predicate true;
  default error wrapping the sentinel ⇒ predicate false; lenient never returns the sentinel; when
  both modes parse, the rules are equal (`String()` and the first 16 occurrences); and when the
  default parses, `Parser{}.RRule(r.String())` parses to an equal rule (round trip). Bound
  iteration time; no panics.
- Seeds: one per catalogue check and one per positive control.

### Subtask T014 – `BenchmarkParse` [P]

- In `parse_bench_test.go`: sub-benchmarks for a simple rule, a rule with many BY parts, a
  DTSTART+RRULE pair, and a five-line set; default and lenient.
- Compare with v1.10.0 by running the same rule texts through the v1.10.0 functions in the
  baseline tree (the `Parser` sub-benchmarks are candidate-only): interleave, `-count=10`, report
  medians and the delta; ≤ 10% regression on the default path.

### Subtask T015 – Evidence

- Save the self-check, comparator, sensitivity, fuzz (60 s) and benchmark outputs for the
  orchestrator to place under the mission's `evidence/`. Run the full gate set (test, race, vet,
  gofmt, Go 1.16 run).

## Risks & Mitigations

- A comparator that passes a wrong change: each rule has a doctored-output check.
- A no-op candidate: `expect_reject` rows must be accepted by v1.10.0 and rejected by the default.
- Circular oracle: pinned `expected_cause`; independent fuzz predicate.

## Review Guidance

Reviewer checks: the self-check really compares the original and extended drivers on the same
v1.10.0 source; each R-8 rule implemented and each sensitivity case detected; corpus covers every
listed DTSTART path and every catalogue check; fuzz predicate independent of the implementation;
benchmark comparison honest (same inputs, interleaved); no absolute paths or private material.

## Progress & Status

`spec-kitty agent tasks mark-status T010 … --status done`; `spec-kitty agent tasks add-history WP02 --note "..."`.
