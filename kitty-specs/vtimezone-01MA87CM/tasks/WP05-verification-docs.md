---
work_package_id: WP05
title: Verification, evidence and documentation
dependencies:
- WP04
requirement_refs:
- FR-012
- NFR-001
- NFR-003
- NFR-004
- C-003
- C-005
- SC-001
- SC-004
- SC-002
- SC-003
planning_base_branch: feat/vtimezone
merge_target_branch: feat/vtimezone
branch_strategy: Planning artifacts for this mission were generated on feat/vtimezone. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/vtimezone unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-vtimezone-01MA87CM
base_commit: c884c2bad967008333857cfce80d167123eb70e6
created_at: '2026-12-20T03:14:30.847937+00:00'
subtasks:
- T024
- T025
- T026
- T027
- T028
- T029
- T030
phase: Phase 4 - Evidence
agent: claude
history:
- at: '2026-12-20T00:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/repro/25-vtimezone/
create_intent:
- vtimezone_oracle_test.go
- vtimezone_fuzz_test.go
- vtimezone_query_bench_test.go
- docs/repro/25-vtimezone/main.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- docs/repro/25-vtimezone/**
- vtimezone_oracle_test.go
- vtimezone_fuzz_test.go
- vtimezone_query_bench_test.go
- CHANGELOG.md
- docs/usage.md
- docs/limitations.md
- docs/features.json
- docs/features.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP05 – Verification, evidence and documentation

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read `AGENTS.md`, `docs/runbooks/changelog-flow.md`, and this mission's `spec.md` (FR-012, NFR-001, NFR-003, NFR-004, SC-001 to SC-004), `research.md` R-7 and R-8, and `quickstart.md`. Read the WP03 and WP04 review notes too: the R-3 values used, and the list of set writer fallback lines.

---

## Objective

Prove the feature and document it:
- IANA oracle, fuzzing, golden comparators, benchmarks and a dateutil differential;
- user docs, CHANGELOG and the feature comparison;
- one evidence record with every gate's result.

No library code changes here. If evidence proves a defect, fix it in the smallest way, record the reason, and tell the reviewer, because the fix touches another WP's files.

## Branch Strategy

- **Planning branch:** `kitty/mission-vtimezone-01MA87CM`, which targets `feat/vtimezone`. Merge target: `feat/vtimezone`.
- **Where you work:** the lane worktree from `lanes.json`.
- **Command:** `spec-kitty agent action implement WP05 --agent claude --mission vtimezone-01MA87CM`

## Ground rules

- **Public repo (AGENTS.md rule 2):**
  - no absolute home paths, scratchpad paths, session IDs or private references in any committed file;
  - no Python in the repo;
  - public copy (CHANGELOG, docs) names no downstream user or vendor (C-003). Microsoft Outlook, Google and Apple are named only as calendar *producers* whose formats are described, as the brief does.
- **Baseline:** v1.14.0 (C-005). Use a checkout of the public `v1.14.0` tag outside the repository as the baseline tree.
- **Test-first** applies to new tests. The oracle and fuzz targets must be shown able to fail: one deliberate mutation each, recorded.

## Subtasks

### T024 IANA oracle (`vtimezone_oracle_test.go`, `//go:build go1.19` plus `// +build go1.19`)

- **Zone list:** read the names from `$GOROOT/lib/time/zoneinfo.zip` with `archive/zip`. Skip with a message if the file is absent.
- **Building each VTIMEZONE:** for each zone, walk `ZoneBounds` from 1970-01-01 to 2038-01-01 and write a VTIMEZONE:
  - an initial onset at **1969-12-25 00:00 UTC** carrying the offset, DST flag and abbreviation in force then;
  - each later transition as an RDATE of a STANDARD or DAYLIGHT observance, grouped by (offset, DST, name);
  - TZOFFSETFROM set to the previous offset.
- **Comparison (NFR-004):** compile through `StrToRRuleSet`, with the VTIMEZONE plus a DTSTART naming it. Compare `Zone()` and `IsDST()` with `time.LoadLocation`:
  - at each transition and ±1 s;
  - at the midpoint between transitions;
  - before the first transition, after 1970.
- **Expected result:** 0 mismatches for every zone.
- **Profile breakers:** zones whose 1970–2037 history breaks the profile must be listed explicitly and asserted to be rejected. Research expects none.
- **Initial-onset zones:** `America/Hermosillo`, `America/Mazatlan`, `America/Bahia_Banderas` and `Mexico/BajaSur` must compile (post-plan review 3).
- **Proof it can fail:** convert with TZOFFSETTO in a local mutation, and record the mismatch count.
- **Time:** record the run time. If the run is slow, keep `-short` meaningful by sampling zones in short mode and running all of them otherwise.

### T025 Fuzz targets (`vtimezone_fuzz_test.go`, `//go:build go1.18` plus `// +build go1.18`)

- **`FuzzVTimezone`:**
  - **Seeds:** the WP03 test corpus.
  - **Assertions:** no panic. Compile time stays under NFR-002's bound, with a generous per-input timeout. A compiled location agrees with WP03's reference evaluator at sampled instants, around each onset and at the extremes.
- **`FuzzComponents`:**
  - **Input:** arbitrary BEGIN/END structure around a fixed set.
  - **Assertions:** no panic. Text with no delimiter parses exactly as through the unchanged path (compare with the result of parsing the delimiter-free lines alone).
- **Runs:** 60 s each, no failure (NFR-004).
- **Proof they can fail:** one mutation each, for example dropping the 24-hour check, or letting a nested DTSTART through. Record it.

### T026 Comparators (`docs/repro/25-vtimezone/main.go`, `//go:build ignore`)

- **Comparator 25:** follow the pattern and flags of `docs/repro/12-calendar-text-interop/main.go`: `-baseline-tree`, `-work`, build both sides and compare outputs. It holds:
  - **The compatibility rows** (brief §1): a VEVENT or VCALENDAR wrapper without a VTIMEZONE, a VALARM without recurrence lines, and deep zone-free nesting, in both modes. They must be byte-identical.
  - **The changed rows**, each with its exact expected new output:
    - the brief's misread example;
    - the Outlook event;
    - an unbalanced row;
    - a two-VEVENT row;
    - a duplicate-TZID row.
  - **R-7's writer rows,** using WP04's list of fallback lines: locations named with `;`, `:` or `,`, and a location named `UTC` with a non-zero offset, each used in code for DTSTART, RDATE, EXDATE and a PERIOD RDATE.
    - Each row is marked changed or unchanged and must show exactly its expected output.
    - Expect only the DTSTART rows, plus the set's quoted local-time fallback for a punctuated name, to change.
  - **The compiled-`UTC` limit row** (R-7): the documented difference, asserted.
  - **The round trips** (R-8): an unknown name restored through `Parser.Resolver`; a definition shadowing an IANA name, read back without the VTIMEZONE (IANA zone) and with it prepended (defined zone).
- **Saved output:** `out-v1.14.0.txt` beside it, as earlier comparators do.
- **Comparator 12:** run it against the v1.14.0 tree in strict and established modes, with 0 differences (NFR-001, SC-003). If strict mode needs a new `strict-expected.json` entry for v1.14.0, that is a finding: stop and report it. Don't add expected differences.

### T027 NFR-003 benchmarks (`vtimezone_query_bench_test.go`)

- **Parse:** run the existing parse benchmarks (`parse_bench_test.go`) 10 times on the v1.14.0 tree and on the candidate, then benchstat. The geomean slowdown must be ≤ 5% for zone-free text.
- **Queries:** a new benchmark of `Between`, `After` and `All` on a rule in a compiled Eastern zone (the Outlook shape) versus `America/New_York`, 10 runs, benchstat. At most 15% slower; research R-1 measured the compiled zone faster.
- **Record:** the numbers, the Go version and the machine go in the evidence record.

### T028 dateutil differential (evidence only)

- **Setup:** in a Python virtual environment outside the repository, with python-dateutil and run with `python -I`, read the WP03 fixtures and a sample of oracle-generated zones with `tzical`.
- **Comparison:** compare `utcoffset` with a Go dump of the compiled zone at the oracle's sample points.
- **Expected differences** (spec Assumptions): before the first onset, a UTC UNTIL, and `X-` properties. Any other difference is a finding: investigate it and report it.
- **Record:** the method and results go in the evidence record. The script stays outside the repo.

### T029 Docs, CHANGELOG and feature comparison (FR-012)

- **`docs/usage.md`:** a "Calendar text and VTIMEZONE" section:
  - components (which lines count);
  - the brief's example;
  - Outlook's Windows-named zones;
  - `ParseVTimezone` with `Parser.Resolver`;
  - write-back (keep the VTIMEZONE with the text; shadowed IANA names);
  - the error behaviour in both modes.
- **`docs/limitations.md`:**
  - components and structural errors;
  - the zone profile (offsets, 24-hour jumps, 72-hour spacing, yearly observance rules);
  - the limits table, from WP03's final values;
  - input size is the caller's to bound;
  - compiled zones end at 9999-12-31 00:00 UTC (C-004);
  - a compiled zone named `UTC` used in code (R-7);
  - no POSIX footer.
- **`CHANGELOG.md`, under Unreleased:**
  - **Added:** VTIMEZONE reading and `ParseVTimezone`.
  - **Changed:** text read by component.
  - **Migration:** structural errors are errors in Lenient mode too. Explain what stored text breaks, and how to fix it (remove the stray BEGIN/END, or split the components).
  - **Fixed:** writer quoting, and `Z` for a non-UTC location named `UTC`.
  - Link public issue kentonium3/rrule-go#64.
  - Run `go run ./tools/changelog check`.
- **`docs/features.json`:** mark VTIMEZONE support and component parsing per the comparison's schema, then regenerate `docs/features.md` with the repo's generator. Find it from `docs/features.md`'s header or the previous mission's evidence.

### T030 Evidence record and mutation table

- **Location:** the WP review notes, or an evidence file under `kitty-specs/vtimezone-01MA87CM/`. This WP is `code_change`, so put the evidence in the review notes.
- **Contents:**
  - every gate: `go test ./...`, `-race`, `vet`, `gofmt`, Go 1.16.15 build and vet (and tests if run), `GOARCH=386`;
  - the fuzz runs;
  - the oracle;
  - comparators 12 and 25;
  - benchstat;
  - dateutil;
  - the consolidated R-9 mutation table, merging WP01 to WP04's tables with this WP's oracle and fuzz mutations: each mutation, the test that turned red, and the WP.

## Definition of Done

- Only the owned files change, or any exception is recorded with its reason.
- The oracle has 0 mismatches, the fuzz targets run 60 s each clean, comparator 12 shows 0 differences, and comparator 25 shows only the expected rows.
- NFR-003 holds by benchstat, and dateutil differs only as expected.
- Docs and CHANGELOG are done, and the changelog check passes.

## Reviewer guidance

- Spot-check five oracle zones by hand, including one in the southern hemisphere and one with a half-hour offset.
- Check that comparator 25's expected rows match R-7 exactly, no more and no fewer.
- Read the CHANGELOG for public-copy hygiene: no downstream names, no private references, no mission IDs.
