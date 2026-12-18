---
work_package_id: WP03
title: Evidence, comparator, docs and changelog
dependencies:
- WP01
- WP02
requirement_refs:
- FR-007
- NFR-001
- NFR-003
- C-004
- C-006
- SC-002
- SC-003
- SC-001
planning_base_branch: feat/rdate-period
merge_target_branch: feat/rdate-period
branch_strategy: Planning artifacts for this mission were generated on feat/rdate-period. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/rdate-period unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-rdate-period-01MA556B
base_commit: 1e08b36f9e12d9f417008c93322594659ef55bee
created_at: '2026-12-18T19:04:20.629084+00:00'
subtasks:
- T012
- T013
- T014
- T015
- T016
- T017
- T018
phase: Phase 3 - Evidence
history:
- at: '2026-12-18T20:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/repro/12-calendar-text-interop/
create_intent:
- period_fuzz_test.go
- dates_bench_test.go
- docs/repro/21-rdate-period/main.go
- docs/repro/21-rdate-period/out-v1.13.0.txt
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- docs/repro/12-calendar-text-interop/**
- docs/repro/21-rdate-period/**
- period_fuzz_test.go
- dates_bench_test.go
- str_contentline_test.go
- CHANGELOG.md
- doc.go
- docs/usage.md
- docs/limitations.md
- docs/features.json
- docs/features.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP03 – Evidence, comparator, docs and changelog

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read: `AGENTS.md`, `docs/runbooks/changelog-flow.md` (including the pre-tag document check), `docs/runbooks/features.md`, and this mission's `spec.md`, `plan.md` and `research.md` (R-8, R-8a, R-9). Also read `quickstart.md` (Verify) and the comparator README `docs/repro/12-calendar-text-interop/README.md`.

---

## Objective

Prove FR-007, NFR-001, NFR-003, SC-002 and SC-003 with the configured evidence, and document both changes for users.

## Branch Strategy

- **Planning branch:** `kitty/mission-rdate-period-01MA556B`, which targets `feat/rdate-period`. Merge target: `feat/rdate-period`.
- **Where you work:** the lane worktree from `lanes.json`.
- **Command:** `spec-kitty agent action implement WP03 --agent claude --mission rdate-period-01MA556B`

## Subtasks

### T012 `FuzzParsePeriod` and seeds

- **New file `period_fuzz_test.go`** with build tag `go1.18`, matching the existing fuzz files. `FuzzParsePeriod(f)` takes three string parts (start, end or duration, TZID choice index) and builds:

  ```
  DTSTART…
  RRULE:FREQ=DAILY;COUNT=3
  RDATE;[TZID=…;]VALUE=PERIOD:<start>/<end>
  ```

  It parses in both modes and asserts no panic. When parsing succeeds, it re-parses `String()` and asserts identical `All()`, start and end instants (WP02's test helper), and `String()`. Skip the instant assertion for fixed-zone defaults (R-5a).
- **Seeds:** every accepted and rejected row from WP02's tables.
- **`FuzzParseContentLines`** in `str_contentline_test.go`: add seeds of whole sets with a DTSTART and PERIOD RDATEs, so its round-trip assertion runs on them.

### T013 Comparator 12

Follow research R-8 and R-8a exactly.

1. **Corpus rows** in `corpus-content-lines.json`: New York gap, Berlin fold and Lord Howe fold, each as RDATE and as EXDATE (6 rows), using the fixtures from WP01's tests.
2. **Established mode:**
   - Update `cl-e2-rdate`'s override in `overrides.json` from `RDATE: unsupported VALUE=PERIOD` to the accepted result: the occurrences and the `Recurrence()` lines.
   - Add overrides for the 6 new rows with the corrected instants.
   - Run it against a v1.11.1 baseline tree. It must pass.
3. **Strict mode:** add `-strict` and `-baseline-version` flags to `main.go`.
   - It builds the baseline with the same adapters as the candidate: default, Lenient and resolver.
   - It applies no overrides.
   - It takes an explicit expected-difference list: `cl-e2-rdate` plus the 6 new rows. Every listed row must differ, and no other row may.
4. **Controls:**
   - Strict mode passes with the candidate set to unchanged v1.13.0 code and an empty expected list.
   - It fails when one occurrence or one `String()` line is doctored, for example by an env-guarded test hook in the comparator, or by editing a copy of the candidate output.
   - Record all three runs in the README.
5. Update the comparator README to document both modes.

### T014 Zoned-dates benchmark and benchstat

- **New file `dates_bench_test.go`:** `BenchmarkParseZonedDates` parses a set with zoned and floating RDATE and EXDATE values, both away from and inside transitions.
- **Run:**

  ```
  go test -run=^$ -bench='Parse|SetIterator|SetClone|ParseZonedDates' -benchmem -count=10
  ```

  Run it on v1.13.0 (a worktree at tag v1.13.0 in the public module copy, or the module download) and on the candidate, then compare with benchstat: `/home/kgale/.cache/go-build/fe/fef11f749504bfed488eca2ae52410bf1e5b73cf7365606378363a11e7c96bdc-d/benchstat`.
- **NFR-001:** allocs/op and B/op are identical for non-PERIOD benchmarks. Time is within ±10%, or the change is not significant.
- **Record** the table in the WP review notes.

### T015 Repro 21

Write `docs/repro/21-rdate-period/main.go` (`//go:build ignore`, like the other repros). It prints the spec's key cases: PERIOD acceptance and round trip, the #58 gap and fold instants, and one rejection. Capture its output on v1.13.0 into `out-v1.13.0.txt` by temporarily pointing a scratch copy at the v1.13.0 module. It must not change go.mod.

### T016 Docs

- **`docs/limitations.md`:**
  - Remove "`VALUE=PERIOD` RDATEs are rejected."
  - Say which RDATE values may be periods, and that only the start is an occurrence.
  - Extend the round-trip exception to a location whose written TZID doesn't load to the same rules, with the CET example.
- **`docs/usage.md`:** a short PERIOD example in the calendar-text section.
- **`doc.go`:** mention PERIOD support where RDATE forms are described, and the gap and fold rule for RDATE and EXDATE in the Time zones section.
- **`str.go`, the `StrToDates` comment:** say that PERIOD values are rejected because a period needs a set; use `Parser.RRuleSet`. This is a recorded out-of-map one-line comment edit.
- **`docs/features.json`:** the RDATE as PERIOD row becomes `yes` with the note "Since v1.14.0: the period's start is an occurrence", and `planned` is removed. Run `go run ./tools/features generate` and `check`. Leave `compared.rrulego` and `checked` alone until release (runbook).

### T017 CHANGELOG

Under Unreleased:

- **Added:** **RDATE values of type PERIOD** ([#56](https://github.com/kentonium3/rrule-go/issues/56)). Say what is accepted, that the start is the occurrence, how `String()` writes it, and that invalid periods are rejected in both modes.
- **Fixed:** **RDATE and EXDATE times in a daylight-saving gap or fold** ([#58](https://github.com/kentonium3/rrule-go/issues/58)). Give the before and after instants for one example. Say that it applies in both parsing modes, and that DATE values are unchanged.

Name no downstream vendor (C-006). Run `go run ./tools/changelog check`.

### T018 Final gates

Run every command in `quickstart.md` (Verify): tests, race, vet, gofmt, 60 s each of FuzzIterate (charter RRULE-002), FuzzParsePeriod and FuzzParseContentLines, repro 21, both comparator modes with controls, benchstat, Go 1.16.15, and GOARCH=386. Record the outputs in the WP review notes.

## Definition of Done

- All T018 gates pass, with their recorded output.
- `docs/features.md` is current, and the changelog check passes.
- No library behavior is changed in this WP. A diff of `*.go` outside the test, bench and fuzz files and the comparator shows only the `StrToDates` comment.

## Reviewer guidance

- Confirm that strict mode can fail: the doctored control must fail.
- Confirm that the expected-difference list is exactly 7 rows.
- Confirm that the benchstat numbers support NFR-001.
- Read the CHANGELOG and docs as a user would. Check that nothing claims more than the tests prove.
