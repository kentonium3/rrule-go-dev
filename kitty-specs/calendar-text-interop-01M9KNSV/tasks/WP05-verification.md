---
work_package_id: WP05
title: Verification - golden, round trip, fuzz, benchmarks
dependencies:
- WP01
- WP02
- WP03
- WP04
requirement_refs:
- NFR-001
- NFR-002
- NFR-003
- SC-001
- SC-002
- SC-003
- SC-004
- C-005
- C-006
planning_base_branch: feat/calendar-text-interop
merge_target_branch: feat/calendar-text-interop
branch_strategy: Planning artifacts for this mission were generated on feat/calendar-text-interop. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/calendar-text-interop unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-calendar-text-interop-01M9KNSV
base_commit: 7a41492b3a1d6e26c0c0dd9a778d548929ae0954
created_at: '2026-12-12T04:12:36.952751+00:00'
subtasks:
- T025
- T026
- T027
- T028
- T029
- T030
- T031
phase: Phase 4 - Verification
history:
- at: '2026-12-12T02:28:57Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/repro/12-calendar-text-interop/
create_intent:
- docs/repro/12-calendar-text-interop/main.go
- docs/repro/12-calendar-text-interop/README.md
- docs/repro/12-calendar-text-interop/corpus-content-lines.json
- docs/repro/12-calendar-text-interop/overrides.json
- docs/repro/12-calendar-text-interop/samples/main.go
- str_roundtrip_test.go
- str_contentline_fuzz_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- docs/repro/12-calendar-text-interop/**
- str_roundtrip_test.go
- str_contentline_fuzz_test.go
- parse_bench_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP05 – Verification: golden, round trip, fuzz, benchmarks

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md` (NFR-001 to NFR-003, SC-001 to SC-004, C-005), `plan.md` (test plan,
  golden comparison), `research.md` (R-10, R-10a, R-11, R-12), `data-model.md` (error catalogue);
- `docs/repro/09-parser-conformance/README.md` and `docs/repro/10-crashes-and-races/README.md`
  (the driver and comparator this reuses);
- the merged code of WP01 to WP04.

---

## ⚠️ IMPORTANT: Review Feedback

- **Has review feedback?** Check the `review_ref` field in the event log
  (`spec-kitty agent tasks status`).
- **Address all feedback** before the work is complete; feedback items are the TODO list.
- **Report progress** with `spec-kitty agent tasks add-history WP05 --note "..."`.

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status
event log.]*

---

## Objectives & Success Criteria

- **NFR-001 / SC-004:** the comparator against the published v1.11.1 reports 0 unexplained
  differences in both modes over every earlier corpus plus the new one; every intended difference
  is listed with a reason and an exact expected result; every sensitivity case is detected.
- **SC-001:** every row of the brief's "What fails today" table that RFC 5545 allows is in the
  corpus, parses in both modes and gives the expected occurrences.
- **SC-003 / FR-011:** the round-trip property holds for every accepted row of every corpus within
  the R-10a scope.
- **NFR-003:** `FuzzParseContentLines` runs 60 s with no failure; the existing fuzz targets stay
  green; race, vet and gofmt are clean; the suite passes on Go 1.16.15.
- **NFR-002:** interleaved `BenchmarkParse` runs show at most 10% slower time per operation than
  v1.11.1 for every existing case.
- **SC-002 (private):** every Vikunja sample carrying recurrence lines parses with no cleaning by the
  caller; only counts and pass/fail are recorded.

## Context & Constraints

- **Reuse, don't fork:** the 09 driver (`docs/repro/09-parser-conformance/driver/`) and the 10
  comparator pattern. Do not modify the 09 driver; if a resolver hook is needed, add a build-tagged
  file **in the 12 directory** that the comparator copies beside the driver for candidate builds
  only (the baseline has no resolver and must fail on resolver rows).
- **Expected values are written by hand** from the RFC, the spec scenarios and the plan, never copied
  from candidate output.
- **C-005:** the Vikunja samples stay outside the repository. Two private directories exist:
  `$VIKUNJA_SAMPLES/2026-12-11/` (real Thunderbird and Fantastical captures; no task RRULE or fold)
  and `$VIKUNJA_SAMPLES/2026-12-12-synthetic/` (11 synthetic VTODO bodies the Vikunja lead wrote,
  labelled `synthetic: true`; they are **not** client output and must not be cited as such). Real
  captures with task RRULEs follow later. The check script takes the directory as an argument; the
  orchestrator supplies the path. No sample text, file name or hash goes into the repository or the
  public evidence.

## Branch Strategy

- **Branches.** Planning branch `kitty/mission-calendar-text-interop-01M9KNSV`; final merge target
  `feat/calendar-text-interop`.
- **Worktree.** Implement with
  `spec-kitty agent action implement WP05 --agent claude --mission calendar-text-interop-01M9KNSV`.
- **Commits.** Conventional Commits ending with
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Scoped `git add`, no closing keywords,
  no private material or absolute home paths.

## Subtasks & Detailed Guidance

### Subtask T025 – Comparator

`docs/repro/12-calendar-text-interop/main.go` (`//go:build ignore`), following the 10 comparator:
- Builds the 09 driver with `parse_default.go` and with `parse_lenient.go` against the v1.11.1
  module source (`-baseline-tree`) and the candidate tree.
- Corpora: every corpus the 10 comparator runs, the 10 corpus itself, and the new
  `corpus-content-lines.json`.
- **Resolver hook:** a build-tagged driver file in this directory that installs a fixed in-harness
  resolver (e.g. `Eastern Standard Time` → `America/New_York`, `Custom:East` → `Etc/GMT+5`) for
  candidate builds. Rows that need it are marked in the corpus; on the baseline they fail.
- **Pass rules** (as the 10 README): unlisted rows byte-identical (`String()`, error, occurrences,
  exhaustion); listed rows equal their override and differ from the baseline; every override used
  in both modes unless marked mode-specific.
- **Sensitivity:** doctored candidate outputs, each must be detected: an inherited row's occurrence,
  `String()` and error; an unlisted new row; a listed row's `String()` and occurrence; a resolver
  row's accept/reject flip.
- `README.md`: purpose, exact commands with no absolute paths (as the 10 README), the rules, and how
  to add a row.

### Subtask T026 – Corpus and overrides [P]

`corpus-content-lines.json`, rows in the 09 corpus format:
- the brief's "What fails today" rows, each written with LF, CRLF, bare CR, folded (CRLF and LF),
  lower case, with X- and unknown parameters, and with quoted values;
- resolver rows (DTSTART, RDATE, EXDATE; names with `;`, `:`, `,`);
- DATE RDATE and EXDATE, mixed lists, the Denver set, D25 (b) rows;
- DATE-start time parts for every frequency, inline / own line / shared;
- BYSECOND=60 for every frequency with COUNT, UNTIL and neither; `BYSECOND=0,60`; DATE start with
  `BYSECOND=60`;
- D24 rows: indented ignored lines;
- E-2 and E-6 rows;
- controls that must be byte-identical.

`overrides.json`: each intended difference, with the reason (FR or decision ID) and the exact
expected `String()`, error or occurrences. Rows newly accepted list their expected occurrences;
rows whose output changes list the new `String()`.

### Subtask T027 – Round-trip property [P]

`str_roundtrip_test.go`: for every row of every corpus file (read from `docs/repro/…` with relative
paths) that parses, has a DTSTART and prints non-empty text, in each mode, with the row's resolver
if it has one and the same default location: parse → `String()` → parse; the occurrences (first
200, bounded) and the second `String()` equal the first. Count the rows checked and assert a
minimum, so the test cannot pass vacuously. Rows without DTSTART compare `String()` only (R-10a).

### Subtask T028 – Fuzzing [P]

`str_contentline_fuzz_test.go`, `FuzzParseContentLines` (R-12): seeds from the corpus; mutations of
line endings, folds, case, parameters and quotes; both modes and every entry point. Assert:
- no panic or hang (bound iteration as the existing targets do);
- the CRLF form equals the LF form; a folded form equals the unfolded form;
- lower case equals upper case except in TZID values;
- for accepted input in the R-10a scope, the round trip.
Run for 60 s; save the output.

### Subtask T029 – Benchmarks [P]

- Add slow-path cases to `parse_bench_test.go` (CRLF set, folded set, lower-case rule, quoted TZID),
  marked candidate-only like the existing `Parser` lines.
- Run `BenchmarkParse` interleaved against a v1.11.1 tree (alternate runs, `-count=10`, same
  machine) and compare with `benchstat` if available, otherwise mean and spread by hand. Every
  existing case must be within 10%. Record the method and numbers.

### Subtask T030 – Private SC-002 check

`docs/repro/12-calendar-text-interop/samples/main.go` (`//go:build ignore`): given a directory of
Vikunja sample JSON files, extract each body's DTSTART, RRULE, RDATE and EXDATE content lines
**without any cleaning** (the parser does the unfolding: pass the whole body's recurrence lines as
the parser receives them), parse in both modes, and print only: total samples, samples with
recurrence lines, passed, failed, and for failures the error class (not the text). The orchestrator
runs it on both private directories and records the counts in the evidence, labelling the synthetic
directory as synthetic.

### Subtask T031 – Gates and evidence

`go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .`, a Go 1.16.15 run of the suite,
the comparator, the 60 s fuzz, and the benchmark comparison. Save all outputs for
`evidence/wp05/` with `<goroot>` and scratch paths replaced.

## Definition of Done

T025 to T031 complete; comparator `RESULT: PASS` with every sensitivity case detected; round trip
over every in-scope row; fuzz clean; benchmarks within 10%; SC-002 counts recorded privately.

## Risks & Mitigations

- **A vacuous comparison or round trip:** sensitivity checks; minimum row counts.
- **Sample leakage:** the script prints counts only; review checks the diff for sample text.

## Review Guidance

The reviewer checks:
- overrides have hand-written expectations with reasons, and no unlisted difference is tolerated;
- the resolver hook is candidate-only and the baseline fails on resolver rows;
- the round-trip scope matches R-10a and is not vacuous;
- the benchmark method is interleaved and within 10%;
- no sample content, private path or hash is committed.

## Progress & Status

`spec-kitty agent tasks mark-status T025 … --status done`; `spec-kitty agent tasks add-history WP05 --note "..."`.
