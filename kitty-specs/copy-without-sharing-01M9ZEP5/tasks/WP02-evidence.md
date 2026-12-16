---
work_package_id: WP02
title: 'Evidence: differential, mutants, benchmarks, gates and record'
dependencies:
- WP01
requirement_refs:
- NFR-001
- NFR-003
- C-006
- FR-006
planning_base_branch: feat/copy-without-sharing
merge_target_branch: feat/copy-without-sharing
branch_strategy: Planning artifacts for this mission were generated on feat/copy-without-sharing. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/copy-without-sharing unless the human explicitly redirects the landing branch.
subtasks:
- T008
- T009
- T010
- T011
- T012
phase: Phase 2 - Evidence
agent: claude
history:
- at: '2026-12-16T13:04:56Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/repro/18-copy/
create_intent:
- clone_diff_test.go
- clone_bench_test.go
- docs/repro/18-copy/main.go
- docs/repro/18-copy/README.md
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- clone_diff_test.go
- clone_bench_test.go
- docs/repro/18-copy/**
- docs/issues/18-copy.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP02 – Evidence: differential, mutants, benchmarks, gates and record

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order: `AGENTS.md`; this mission's `spec.md`, `plan.md` (test plan items 9 to 12
and the post-plan review dispositions 2, 3 and 7, which take precedence), `contracts/api.md`,
`reviews/post-plan.md`, `reviews/WP01.md`; the brief `docs/issues/18-copy.md`; WP01's
`clone.go` and `clone_test.go`. For style, `docs/repro/16-everyday-queries/` (M3's repro).

---

## Objective

Produce the evidence for SC-001 to SC-004, NFR-001 and NFR-003:
- a deterministic, bounded self-differential over random parsed rules and sets;
- a mutant runner showing every mutant is caught and naming which test caught it;
- benchmarks;
- the gates, comparator 12 and the mechanical diff check;
- the brief's verification record.

No library code changes in this WP. If a finding needs one, stop and report it for a WP01 fix.

## Context & Constraints

- Go 1.16; no dependencies.
- Bounds (disposition 2): a case that could run long is a generator bug, not a flake.
- The mutant runner works on a **copy** of the tree in a temp dir; it never edits the working tree.
- Public repo: no absolute home paths or private material in committed files or recorded output.

## Branch Strategy

- Planning/base branch: `feat/copy-without-sharing`; final merge target `feat/copy-without-sharing`.
- Lanes from `lanes.json`. Implement with
  `spec-kitty agent action implement WP02 --agent claude --mission copy-without-sharing-01M9ZEP5`.

## Subtasks & Detailed Guidance

### Subtask T008 – Self-differential `TestCloneDifferential` (`clone_diff_test.go`)

**Purpose**: SC-001 (clone equals original), SC-002 (independence after random changes).

**Steps**:
1. Flags: `-clonediff.seed` (default fixed, e.g. 20261216), `-clonediff.cases` (default sized for
   under 10 s; `testing.Short()` uses a quarter).
2. Generator (`math/rand.New(rand.NewSource(seed))`), producing **text** parsed with
   `StrToRRuleSet` / `StrToRRule` or `Parser{Resolver: r}` so parse forms are exercised:
   - DTSTART fixed in 2027 (vary day and time a little), form drawn from UTC, floating, DATE, TZID
     (`America/New_York`, `Europe/Berlin`), resolver TZID (`Custom/Zone` → `time.FixedZone`).
   - FREQ any; INTERVAL 1 to 3; COUNT 1 to 40 **or** UNTIL in the same form as DTSTART, at most 90
     days after DTSTART for HOURLY/MINUTELY/SECONDLY (and for those, COUNT only, ≤ 40, is
     preferred) and at most 3 years for the others. DATE DTSTART only with DAILY or coarser.
   - BY lists chosen so each rule matches at least once a year: draw from domains that always
     exist (BYMONTH any; BYMONTHDAY 1 to 28 or -1; BYDAY any weekday, ordinals only with MONTHLY/
     YEARLY and within ±4; BYHOUR/BYMINUTE/BYSECOND only for frequencies where they cannot starve;
     BYSETPOS ±1 with another BY list). Keep it simple; record skipped combinations in a comment.
   - Sets: 0 to 1 RRULE, 0 to 4 RDATEs and 0 to 3 EXDATEs, each value in a random form, some on
     rule occurrences so EXDATE removes them.
   - Skip (regenerate) text the parser rejects; count rejections and fail if over 20 % (generator
     drift).
3. Drain helper with bounds: take at most 500 values from `Iterator()` inside a goroutine with a
   2 s timeout; a timeout fails the case with its text and seed, never skips it.
4. Per case:
   - `c := x.Clone()`; `String()` equal and drained occurrences equal (SC-001).
   - Forward: snapshot `x` (public surface, as WP01's helpers; reuse them, they are in the same
     package); apply 1 to 5 random mutations to `c`, drawn deterministically from: each setter;
     write `OrigOptions`/`Options` slice element (random named slice that is non-empty) to another
     value from its domain; `RDate`/`ExDate` append; `GetRDate()[i] = ...`; `Set.RRule(c.rule
     clone revised)`; DTSTART moves at most 30 days, UNTIL stays in the window. After each, `x`
     equals its snapshot (SC-002).
   - Reverse: fresh `x` from the same text, `c := x.Clone()`, snapshot `c`, mutate `x`, check `c`.
5. Failure output: seed, case index, text, mutation list, first difference.
6. Print a summary with `t.Logf`: cases, sets, rules, mutations applied, per-form counts — so the
   record can quote coverage (each named slice mutated at least once; assert that in the test).

### Subtask T009 – Mutant runner `docs/repro/18-copy/main.go`

**Purpose**: SC-003; disposition 7.

**Steps**:
1. `//go:build ignore` (and `// +build ignore` for Go 1.16), package main. Flags: `-work` (scratch
   dir, required), `-timeout` per run (default 5 m).
2. Copy the module tree (Go files, `go.mod`, `go.sum` if present, `testdata/`) into
   `<work>/tree-<name>` per mutant; apply one textual edit to `clone.go`; fail with ERROR (not
   CAUGHT) if the edit's old text does not occur exactly once.
3. Mutants (names stable, listed in the README):
   - `opt-<Field>` ×10: delete the `cloneOptions` line copying that field (shared in both
     containers).
   - `orig-shallow`: `c.OrigOptions = r.OrigOptions`; `opts-shallow`: `c.Options = r.Options`.
   - `priv-<field>` ×13: delete that private-slice line.
   - `parse-dropped`: add `c.OrigOptions.parse = nil` after cloning (and `c.Options.parse = nil`).
   - `set-rule-shared`: `rrule: set.rrule`.
   - `set-rdate-shared`, `set-exdate-shared`, `set-rdateParsed-shared`, `set-exdateParsed-shared`.
   - `set-parsed-dropped`: both parsed lists `nil`.
   - `set-parsedStart-dropped`: `parsedStart: nil`.
   A mutant that does not compile is ERROR.
4. For each tree run `go test -count=1 -run 'Clone|NewRRuleShares' -json .` (Go 1.16 supports
   `-json`), parse failing test names. CAUGHT if any test fails; report which tests (top-level
   and subtest). Mark `guard-only` when the only failing test is `TestCloneStructuralGuard`.
5. The unmutated tree must PASS (positive control).
6. Output a table: mutant, verdict, catching tests. `RESULT: PASS` only if the control passes and
   every mutant is CAUGHT; exit non-zero otherwise.
7. `README.md`: purpose, how to run (`go run ./docs/repro/18-copy/main.go -work <dir>`), the mutant
   list, and how to read `guard-only`.

### Subtask T010 – Benchmarks (`clone_bench_test.go`) [P]

**Steps**:
1. `BenchmarkClone`: the T001-style rule with every BY list; `b.ReportAllocs()`.
2. `BenchmarkNewRRuleFromOptions`: `NewRRule(r.OrigOptions)` on the same rule.
3. `BenchmarkSetClone`: a parsed set with an RRULE and 20 RDATEs + 20 EXDATEs, and
   `BenchmarkSetCloneBaseline` = `NewRRule(rule.OrigOptions)` plus copying the four lists by hand.
4. Run `go test -run '^$' -bench 'Clone|NewRRuleFromOptions' -count=10 -benchmem` and compare
   with benchstat (as M3 did). NFR-001: Clone ≤ 1.2× NewRRule; SetClone ≤ 1.2× its baseline.
   Record the medians and ratios.

### Subtask T011 – Gates and mechanical diff check

**Steps**:
1. `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty).
2. Go 1.16.15: the suite as in earlier missions (the toolchain copy used for M2/M3).
3. `go test -run=^$ -fuzz=FuzzIterate -fuzztime=60s` and `FuzzIterateZoned` 60 s.
4. Comparator 12: `go run ./docs/repro/12-calendar-text-interop/main.go -baseline-tree <v1.11.1
   copy> -work <dir>`: `RESULT: PASS`.
5. Mechanical diff check (disposition 3, signed off): `git diff --stat <merge base of the mission
   branch with main>..HEAD -- '*.go'` lists only `clone.go`, `clone_test.go`, `clone_diff_test.go`,
   `clone_bench_test.go`, `doc.go` and `docs/repro/18-copy/main.go`; and the `doc.go` hunk contains
   only `//` lines (check with `git diff -U0 ... -- doc.go | grep '^[+-][^+-]' | grep -v '^[+-]//'`
   giving nothing). Record both outputs.
6. `go run ./tools/changelog check`.

### Subtask T012 – Brief record

**Steps**: in `docs/issues/18-copy.md`:
1. **Verification** section: date, commit, each gate's result, differential summary (seed, cases,
   per-form counts, every named slice mutated), mutant table summary (N caught, which guard-only),
   benchmark ratios, mechanical diff check output, comparator 12 result.
2. **Known limits**: the DATE-to-sub-daily revision boundary (T003 step 4); setters drop a written
   form even for an identical value (existing behaviour); a rule built without DTSTART needs
   `opt.Dtstart = r.GetDTStart()` for revision; Clone concurrent with a change to the original is
   a data race, like any read.
3. **Release step**: the `docs/features.json` "Copy a rule with changes" row changes from
   rrulego `no` / "Rebuild from options" to `yes` / "`Clone`, then `NewRRule` on edited options",
   and the generated `docs/features.md` is regenerated, at release (the lead does it).

## Test Strategy

The differential and the mutant runner are the tests; the benchmarks measure. Run the differential
also with `-race` and with `-short`.

## Definition of Done

- [ ] `TestCloneDifferential` passes, deterministic, under 10 s by default; every named slice mutated.
- [ ] Mutant runner: control PASS, every mutant CAUGHT, `RESULT: PASS`; table in the brief.
- [ ] NFR-001 ratios met and recorded.
- [ ] All gates pass; comparator 12 PASS; mechanical diff check clean; changelog check passes.
- [ ] Brief verification, known limits and release-step row recorded; no private material.

## Risks

- Generator producing slow rules: bounded by construction and the 2 s timeout.
- Mutant text matching zero or two places after WP01 edits: the runner reports ERROR; adjust the
  mutant text, not `clone.go`.
- Benchmarks noisy: 10 runs and benchstat; rerun on a quiet machine before concluding a miss.

## Reviewer Guidance

- Run the mutant runner yourself and compare with the recorded table.
- Check the generator's bounds and that a timeout fails rather than skips.
- Check the mechanical diff check output matches the rule the lead signed off.
