---
work_package_id: WP03
title: Differential, fuzz and benchmark evidence
dependencies:
- WP02
requirement_refs:
- NFR-001
- NFR-002
- NFR-003
- SC-001
- SC-002
planning_base_branch: feat/between-near-window
merge_target_branch: feat/between-near-window
branch_strategy: Planning artifacts for this mission were generated on feat/between-near-window. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/between-near-window unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-between-near-window-01MA5EM3
base_commit: 36ef424406545a574fd25097abf7ed7fc51ed013
created_at: '2026-12-18T23:25:36.101963+00:00'
subtasks:
- T011
- T012
- T013
- T014
phase: Phase 3 - Evidence
history:
- at: '2026-12-18T23:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: near_diff_test.go
create_intent:
- near_diff_test.go
- near_fuzz_test.go
- near_bench_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- near_diff_test.go
- near_fuzz_test.go
- near_bench_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP03 – Differential, fuzz and benchmark evidence

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read this mission's `spec.md`, `plan.md` and `research.md`: the sections "Tests", "Mutations" and "Benchmarks", and R-5. Also read `quickstart.md`.

---

## Objective

Prove FR-003 broadly, and measure NFR-001 and NFR-002. This WP adds only test, fuzz and benchmark files. No library code changes.

## Branch Strategy

- **Planning branch:** `kitty/mission-between-near-window-01MA5EM3` → `feat/between-near-window`.
- **Command:** `spec-kitty agent action implement WP03 --agent claude --mission between-near-window-01MA5EM3`

## Subtasks

### T011 Differential test (`near_diff_test.go`)

`TestNearDifferential` runs with a fixed seed and a fixed case count, sequentially, so the corpus is reproducible: at least 10,000 queries under plain `go test`, and under about 20 s with `-race`. An environment variable (for example `RRULE_NEAR_DIFF_SECONDS`) switches it to a timed exploration run for T014.

**Generator** (research "Differential generator"):
- **Rules:** every FREQ; INTERVAL from 1 to large; every BY* part; WKST; UNTIL, COUNT or neither. COUNT rules are included to check that they fall back.
- **Zones:**
  - UTC;
  - fixed zones with offsets up to ±200 h, in one case in five;
  - New_York, Berlin, Lord_Howe, Santiago, Apia, Tehran and Kwajalein.
- **DTSTART years:** −4713, −400, −101, −4, −1, 0, 1, 1600, 1899, 1970, 1993, 1999, 2000, 2004, 2011, 2019 to 2030, 2096, 2100, 2104 and 9980. Leave out BYEASTER for years below 1 (#61).
- **Apia and Kwajalein spans:** spans around their skipped days.
- **Text:**
  - rules and sets parsed with `Parser{Lenient: true}`, including a DTSTART in a gap;
  - `RDATE;TZID=`, UTC RDATEs equal to occurrences, `RDATE;VALUE=DATE` and `RDATE;VALUE=PERIOD`;
  - `EXDATE;VALUE=DATE`, and EXDATE in UTC and in the TZID.
- **Code-built ties:** RDATEs equal to occurrences in other locations.
- **Query instants:** within 2 days of transitions and within 4 days of UNTIL, plus fractional-second ones.

**Comparison:** all eight public methods (`RRule` and `Set` × `Between`, `After`, `AfterN`, `Contains`), each against a reference built from `Iterator()`. Compare by instant, `Location()` pointer, and zone name and offset. Count the positioned and fallback queries per case class, and fail if any class has zero, so the coverage can't silently drop.

### T012 Fuzz target (`near_fuzz_test.go`, `//go:build go1.18`)

`FuzzNearQueries(f)` takes:
- FREQ, INTERVAL and BY bytes;
- an offset in seconds (clamped to ±200 h) or a tzdata zone index;
- a DTSTART year and civil fields;
- an x offset in seconds;
- `inc`.

It builds the rule, and a Set with one RDATE derived from x, then compares all eight methods with the reference. Seed it with the T001 and T007 regression cases.

### T013 Benchmarks (`near_bench_test.go`)

- **`BenchmarkNear`:** sub-benchmarks for DAILY, HOURLY and MINUTELY `Between`, Set `Between` (DAILY and HOURLY) and DAILY `After`, each in UTC and New York, at 1, 5 and 20 years, with a one-month window.
- **Fallback-cost benchmarks:**
  - **S1 fallback:** an otherwise eligible DAILY UTC rule, x 20 years out, with an RDATE at or after x in another location.
  - **Early exit:** a COUNT rule with RDATEs in another location.

### T014 Recorded evidence (WP review notes)

1. **10-minute exploration run:** report its counts in the research table's format. Zero mismatches are required.
2. **Mutation table:** apply each mutation to a scratch copy, not the repository, and confirm the differential test, the fuzz seeds or the regressions catch it:
   - research M1 to M8, plus M9 and M10 as stricter variants;
   - the zero end treated as unbounded;
   - S1 removed.

   Record each count.
3. **NFR-001:** `go test -run=^$ -bench=Near -count=6 -benchmem` on v1.13.0 and on the candidate (the benchmark file copied into a v1.13.0 tree), then benchstat. Every threshold must be met.
4. **NFR-002:** every existing benchmark with `-count=10` on the current stable toolchain, by `go version`, against v1.13.0 (R-5). No time/op above +10%, and no allocs/op increase. Both fallback benchmarks are within +10%. Record exact toolchains and paired runs. If Go 1.25 is available, record its numbers as the placement note.
5. **Fuzz:** `FuzzNearQueries` and `FuzzIterate`, 60 s each.
6. **Other platforms:** Go 1.16.15 build and vet, plus the test suite if the session permits it (record which), and `GOARCH=386 go test .`.

## Definition of Done

- T011 and T012 pass in `go test ./...`.
- Every T014 item is recorded, with NFR-001 and NFR-002 met.
- No `.go` file outside the three owned files changes.

## Reviewer guidance

- Confirm that the differential test can fail: the mutation table shows each weakening variant caught.
- Confirm that the per-class coverage counters are asserted.
- Check the benchstat tables against the NFR thresholds and R-5.
