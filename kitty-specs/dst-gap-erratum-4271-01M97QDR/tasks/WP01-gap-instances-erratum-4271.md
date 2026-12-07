---
work_package_id: WP01
title: Gap instances resolve, order and count per Erratum 4271
dependencies: []
requirement_refs:
- FR-001
- FR-008
- NFR-001
- NFR-003
- C-001
- C-006
- SC-001
- SC-004
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- NFR-002
- C-002
- C-003
- C-004
- C-005
- SC-002
- SC-003
planning_base_branch: fix/dst-gap-erratum-4271
merge_target_branch: fix/dst-gap-erratum-4271
branch_strategy: Planning artifacts for this mission were generated on fix/dst-gap-erratum-4271. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/dst-gap-erratum-4271 unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
- T008
- T009
- T010
phase: Phase 1 - Implementation
history:
- at: '2026-12-07T08:10:06Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: civil_time.go
create_intent:
- rrule_dst_oracle_test.go
- docs/repro/08-dst-gap/main.go
- docs/repro/08-dst-gap/corpus-gap.json
- docs/repro/08-dst-gap/README.md
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- civil_time.go
- rrule.go
- rrule_dst_test.go
- rrule_dst_oracle_test.go
- rrule_fuzz_test.go
- docs/repro/08-dst-gap/**
- CHANGELOG.md
- docs/timezones.md
- docs/design.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP01 – Gap instances resolve, order and count per Erratum 4271

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order: `AGENTS.md`, `.kittify/charter/charter.md`, this mission's `spec.md`,
`plan.md` (D-1 to D-5, Test plan, Existing-test expectation audit, Golden comparison),
`data-model.md`, `research.md`, `decisions/*.md` and `reviews/post-plan-review-{1,2,3}.md`. The
plan is authoritative; this prompt orders the work and points at the code.

---

## ⚠️ IMPORTANT: Review Feedback

- **Has review feedback?** Check the `review_ref` field in the event log
  (`spec-kitty agent tasks status`).
- **Address all feedback** before the work is complete; feedback items are the TODO list.
- **Report progress** with `spec-kitty agent tasks add-history WP01 --note "..."`.

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status
event log.]*

---

## Objectives & Success Criteria

- A recurrence instance whose local time falls in a spring-forward gap resolves to
  `midnight + clock − before` (the pre-gap offset, RFC 5545 §3.3.5, Erratum 4271). It counts
  toward COUNT for every frequency, YEARLY to SECONDLY (FR-001, FR-002).
- Output is strictly ascending, with no repeated instant (FR-003, SC-003). BYSETPOS ranks a
  period's distinct instants, with duplicates removed before ranking (FR-004; decision
  DM-01M97QFM33KZ2FC3GK7DQRRS7K).
- `UNTIL`, `Between`, `After`, `Before`, the iterator, `All` and `RRuleSet` agree (FR-005).
- Fall-back times, invalid dates, DTSTART interpretation, and floating and UTC rules are unchanged
  (FR-006 to FR-008).
- No exported identifier changes (C-001), Go 1.16 minimum, no new dependencies (C-002).
- The golden comparison against v1.9.0 has 0 unexplained differences (NFR-001, SC-002). Fuzzing
  and race detection are clean (NFR-002). Benchmarks are within 10% of v1.9.0 (NFR-003).
- `CHANGELOG.md` Unreleased declares the behaviour change, cites Erratum 4271 and targets v1.10.0
  (C-004, SC-004).

## Context & Constraints

- **Baseline**: `21cc96e` on `main`. Its library files are byte-identical to public `v1.9.0`.
  "Red on v1.9.0" means red against that tree.
- **Normative source**: RFC 5545 with verified errata (C-003). python-dateutil is a reference
  only: it does not deduplicate and can emit out of order (research R-4).
- **Test-first** (RRULE-002, C-005): write each test, run it on the unfixed code, save the
  failing output, then fix.
- **Model separation** (AGENTS.md rule 7): implementer `claude-opus-5-5`. The reviewer must be a
  different model (Codex `gpt-6.1-sol`, or a different-model Claude reviewer if Codex is
  rate-limited). Record both models and the date in the review record.
- **No public action** (C-006, AGENTS.md rule 1): no push or comment on `kentonium3/rrule-go`.
- **Private material** (AGENTS.md rule 2): no home-directory paths, session IDs or bus traffic
  in any committed file, evidence included.
- **Evidence** goes to `kitty-specs/dst-gap-erratum-4271-01M97QDR/evidence/` (plan IC-01). It is
  a mission record outside `owned_files` by design (code WPs may not own `kitty-specs/`).

## Branch Strategy

- **Strategy**: populated by `finalize-tasks`
- **Planning base branch**: `fix/dst-gap-erratum-4271`
- **Merge target branch**: `fix/dst-gap-erratum-4271`

> These fields are normalised by `spec-kitty agent mission finalize-tasks`. Execution worktrees
> are allocated per computed lane from `lanes.json`. Implement with
> `spec-kitty agent action implement WP01 --agent claude --mission dst-gap-erratum-4271-01M97QDR`.

## Subtasks & Detailed Guidance

### Subtask T001 – Red regression tests T-1 to T-5

- **Purpose**: Pin the #14 behaviour and its guards before any production change.
- **Steps**:
  1. In `rrule_dst_test.go`, add table tests for plan groups T-1 to T-5 using the existing
     helpers (`dstRule`, `dstCheck`, `dstUTC`, `dstLocation`). Drive only the public API.
  2. Use the expected values in spec User Stories 1–2 and research R-2. For example, NY
     `DAILY;COUNT=3` from `20270313T023000` gives `2027-03-13T07:30Z`, `2027-03-14T07:30Z`
     (03:30 EDT) and `2027-03-15T06:30Z`.
  3. T-4 covers UNTIL just before, at and after a shifted instant; `Between`, `After` and
     `Before` straddling it; iterator vs `All`; and an `RRuleSet` RDATE equal to the shifted
     instant (appears once) and an EXDATE equal to it (removed).
  4. Pair each T-5 control with a changing T-1/T-2 fixture, so the controls are not vacuous.
  5. Run `go test -run 'TestDSTGap(Erratum|...)' ./...` on the unfixed tree. Save the output to
     `evidence/red-T001.txt`. Controls that match v1.9.0 by design pass; say so in the file.
- **Files**: `rrule_dst_test.go`.
- **Notes**: Name new tests with a common prefix (for example `TestDSTErratum`) so the red/green
  runs can select them.

### Subtask T002 – Reference oracle and red tests T-6 to T-11

- **Purpose**: An independent check of exact sequences, plus the review-driven cases.
- **Steps**:
  1. Create `rrule_dst_oracle_test.go` (test-only, no build tag needed). Implement the four-step
     oracle in plan *Reference oracle*:
     1. per period, resolve every candidate by direct offset arithmetic (`time.Date` on the
        nominal fields, then the pre-gap offset for nonexistent clocks), sort, deduplicate,
        apply BYSETPOS;
     2. collect to a horizon at least 48 h of nominal time past the last instant needed;
     3. sort and deduplicate globally;
     4. apply DTSTART, UNTIL and COUNT.

     Keep it small. Support the option subset the tests and fuzz target use (FREQ, INTERVAL,
     COUNT, UNTIL, BYMONTH, BYMONTHDAY, BYDAY with ordinals, BYHOUR, BYMINUTE, BYSECOND,
     BYSETPOS, WKST) and fail loudly on anything else. It must not call `rIterator`, `civilDay`
     or `dayRanks`.
  2. Add T-6 to T-11 from the plan table. For example, T-11 Nuuk:
     `DTSTART;TZID=America/Nuuk:20240301T000000`,
     `MONTHLY;BYMONTHDAY=30,31;BYHOUR=0,23;BYMINUTE=30;BYSETPOS=3`; in March 2024 the third
     distinct instant is `2024-04-01T00:30Z`.
  3. Every test asserts hand-written exact sequences and lengths, and equality with the oracle.
  4. Add a test-only hook to observe the peak `pending` length (T-6, T-10). An unexported field on
     `rIterator` read by a `_test.go` file is enough; it must not change the exported API.
  5. Run on the unfixed tree and save the output to `evidence/red-T002.txt`.
- **Files**: `rrule_dst_oracle_test.go`, `rrule_dst_test.go`.
- **Notes**: Validate the oracle itself on rules v1.9.0 already gets right (UTC, non-gap zoned
  days) before trusting it on gap days.

### Subtask T003 – D-1 shifted resolution

- **Purpose**: Remove "gap ⇒ invalid" at its source.
- **Steps**:
  1. `civil_time.go:132` `civilDay.resolve(clock)`: for `clock ∈ [gapStart, gapEnd)`, return
     `midnight + clock − before` with `shifted = true`, instead of `ok = false`. Existing and
     repeated clocks are unchanged (first occurrence, `shifted = false`).
  2. Decide the signature in one place, for example `(t time.Time, shifted bool)`. Every
     calendar-valid date now resolves. Update the callers `civilCandidate` (`civil_time.go:210`)
     and `generate`.
  3. Make `civilFields.explicit` (`civil_time.go:149`) share the branch, so the DTSTART anchor and
     generated candidates use one formula.
  4. In `civilCandidate`, keep the anchor shortcut (`p.fields(clock) == r.anchor` → `r.dtstart`).
     Report `shifted = true` when the anchor's clock is inside the gap (plan D-4).
  5. Run T-1. Gap instances now appear, but before T004 the order can be wrong and `emit` drops
     out-of-order instants. That is expected: T-3 stays red until T004.
- **Files**: `civil_time.go`, `rrule.go` (callers).

### Subtask T004 – D-2 pending buffer, ordered release, termination contract

- **Purpose**: Keep output ascending without sorting everything (decision
  DM-01M97QWP32QK3GBFT2HNVMPYD4).
- **Steps**:
  1. Add `pending []time.Time` (sorted, unique) to `rIterator` (`rrule.go:~609`) and an
     `offer(t, shifted)` step in front of `emit` (`rrule.go:919`):
     - a shifted instant is inserted in order, unless already pending;
     - a nominal instant first releases, through `emit`, every pending instant `< t`, drops a
       pending instant `== t`, and then emits `t`.
  2. Route every place `generate` currently calls `emit` through `offer`, in both the
     BYSETPOS path and the plain path.
  3. Add one finish helper with a reason, and use it at **every** exit:
     - COUNT exhausted or UNTIL passed (inside `emit`): discard `pending`, then finish.
     - Generation exhausted: the UTC period-after-UNTIL check (`rrule.go:634`) and the
       MAXYEAR/interval-bound exits (`rrule.go:741–867`, eleven sites). Drain `pending` in order
       through `emit`, which may itself stop at COUNT or UNTIL, then finish.
     - In every case, set `r.len` after draining, and set `finished` exactly once.
  4. Finishing is irreversible: `generate`/`next` return nothing more. `emit` must never run
     after COUNT reaches 0, because `count == 0` reads as unbounded (Codex review 1, finding 4).
  5. Run T-3 and T-7. Lord Howe `MINUTELY;INTERVAL=20;COUNT=2` from 02:00 → 02:30, 02:40.
- **Files**: `rrule.go`.
- **Notes**: Grep for `iterator.finished = true` afterwards. The only remaining assignment is
  inside the helper.

### Subtask T005 – D-2 release frontier

- **Purpose**: Bound `pending` by one gap window, even for rules that only select gap times
  (review 1, finding 1).
- **Steps**:
  1. At the end of each period, after generation has advanced its cursor to the period it will
     actually produce next (INTERVAL, clock-filter jumps, date carry, year normalisation),
     compute that period's unfiltered start `S` exactly as plan D-2 lists per frequency. That is
     WKST-aligned for WEEKLY, and truncated to the hour, minute or second for sub-daily.
  2. `L = S (as UTC wall time) − max(before, after)` of `S`'s `civilDay` profile. Release every
     pending instant `< L` through `emit`.
  3. Only do this while `pending` is non-empty (one profile lookup per period).
  4. Run T-6 and T-10, asserting exact output and the peak `pending` bound. The sparse NY
     `YEARLY;BYMONTH=3;BYDAY=2SU;BYHOUR=2;BYMINUTE=30;COUNT=1` returns
     `2027-03-14T07:30Z` promptly.
- **Files**: `rrule.go`; `civil_time.go` only if a profile helper is needed.
- **Notes**: The proof is in plan D-2. If a test shows a later candidate earlier than `L`, stop.
  That is a plan defect: record it and do not loosen the bound silently.

### Subtask T006 – D-3 merged gap segments; D-4 removal

- **Purpose**: BYSETPOS positions count distinct instants only (decision
  DM-01M97QFM33KZ2FC3GK7DQRRS7K).
- **Steps**:
  1. Replace the hole logic in `dayRanks` (`civil_time.go:167`, `selectIndex` at 201). Regular
     days keep the arithmetic `len(timeset)` rank range. A gap day, and every selected same-period
     day whose resolved instant range overlaps its shifted range, merge into one explicit, sorted,
     deduplicated segment of resolved instants. Decide overlap from instant ranges, not from jump
     length. Filtered-out days and other periods are never added.
  2. Compute the period total after merging. Map positive and negative positions over the
     sequence of segments in instant order.
  3. Feed selected instants through `offer` with their shifted flag. Keep the `timeContains`
     guard on the selected set.
  4. Delete `anchorCollision` (`rrule.go:893`) and the anchor-retention parameter of `dayRanks`.
     Keep the `civilCandidate` shortcut.
  5. Run T-2, T-8 and T-11, plus `TestDSTAuthoritativeLaterFold` and
     `TestDSTGapAnchorCrossDayRanks` unchanged.
- **Files**: `civil_time.go`, `rrule.go`.
- **Notes**: The dense annual BYSETPOS benchmark is the performance guard (T008). Do not expand
  day × time on regular days.

### Subtask T007 – Existing-test expectation audit

- **Purpose**: Change only the tests that encoded the v1.9.0 skip, and prove each new value
  independently.
- **Steps**:
  1. Run the full suite. List every failing pre-existing test.
  2. For each listed test, derive the new expectation from the RFC rule and confirm it with the
     oracle, not from the new implementation's output. Use the plan's audit table as the starting
     list (`FilteredResolvedDayRetainsAnchor`, `TestDSTSydney/DailyGap`,
     `TestDSTAllFrequencies/*Gap`, `TestDSTPublicQueries`, `TestDSTEveryFrequencyEveryZone`).
  3. Record old value → new value → reason for each in `evidence/test-audit.md`.
  4. **Any failing test outside that list stops the work** until it is explained. Record the
     explanation; never update an expectation just to make it pass.
  5. Unchanged controls must pass unmodified: `TestDSTAuthoritativeLaterFold`,
     `TestDSTGapAnchorCrossDayRanks`, `LaterDailyPeriodKeepsNormalRanks`, the NY/Sydney sub-daily
     gap cases, and all fall-back, UTC and floating cases.
- **Files**: `rrule_dst_test.go` (and any other `_test.go` the audit identifies; record an
  out-of-map edit with a one-line rationale).

### Subtask T008 – Zoned fuzz, zoned benchmark, gates [P]

- **Purpose**: Exercise the new machinery under random input (review 1, finding 5) and run the
  full gate set (NFR-002, NFR-003, C-002).
- **Steps**:
  1. In `rrule_fuzz_test.go` (`go1.18` build tag), add `FuzzIterateZoned`. It picks a zone from
     New York, Sydney, Lord Howe, Santiago, Beirut, Apia and Nuuk, picks a DTSTART near a 2027
     transition (Apia: 2011), and builds a bounded rule.
  2. Assert: no panic; finishes within a time bound; strictly ascending and unique; equal to the
     oracle.
  3. In `rrule_dst_test.go`, add `BenchmarkDSTAnnualBysetposZoned` (New York, the dense annual
     BYSETPOS shape of the existing UTC benchmark).
  4. Gates, with output saved to `evidence/gates.txt`:
     - `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty);
     - `go test -run='^$' -fuzz='^FuzzIterate$' -fuzztime=60s` and the same for
       `FuzzIterateZoned`;
     - Go 1.16: `go test ./...` with a 1.16 toolchain, as the previous mission did;
     - `go run ./tools/changelog check` (after T010).
  5. Benchmarks: `-bench='BenchmarkIterator|BenchmarkDSTAnnualBysetpos' -count=10` on baseline
     and candidate; compare with `benchstat` if available, otherwise medians. Save to
     `evidence/bench.txt`. The limit is ≤10% regression. The zoned benchmark compares against the
     same benchmark on the baseline.
- **Files**: `rrule_fuzz_test.go`, `rrule_dst_test.go`.
- **Notes**: Any fuzz crasher in `testdata/fuzz/` is a finding: fix the cause, keep the corpus
  entry, and record it.

### Subtask T009 – Golden comparison against v1.9.0

- **Purpose**: Prove nothing outside gap instances changed (NFR-001, SC-002).
- **Steps**:
  1. Export the baseline:
     `git archive 21cc96e | tar -x -C <tmpdir>` (a scratch directory, never committed).
  2. Create `docs/repro/08-dst-gap/main.go` (`//go:build ignore`). It runs the existing
     `docs/repro/05-07-backlog/golden/main.go` driver in each tree (same module path) on
     `corpus-dst.json`, `corpus-forms.json` and the new `docs/repro/08-dst-gap/corpus-gap.json`
     (NY, Sydney, Lord Howe, Santiago, Beirut, Apia, Nuuk). Then it compares field by field. Do
     not reuse the inherited comparator's pinned historical hashes.
  3. Sampling: place fixtures so transitions and COUNT exhaustion fall inside the sample, or
     sample through exhaustion in both trees. The NY DAILY 02:30 example: 15 results vs 16.
  4. Acceptance per row:
     - `String()`, error status and exhaustion are byte-equal, with no exceptions;
     - each differing occurrence is explained individually as (a) a gap instance now included,
       (b) a COUNT/UNTIL/BYSETPOS consequence of (a) in the same row, or (c) an ordering repair;
     - rows with no gap day in their span are identical.
  5. Sensitivity checks: the comparator must **fail** on three doctored copies of the candidate
     output (a non-gap occurrence altered; a `String()` altered; a gap row reverted to the
     baseline value while marked as changing).
  6. Save the report (counts and every explained occurrence) to `evidence/golden.md`. Add
     `docs/repro/08-dst-gap/README.md` with the procedure.
- **Files**: `docs/repro/08-dst-gap/**`.

### Subtask T010 – Changelog and user docs [P]

- **Purpose**: Consumers learn about the behaviour change (C-004, SC-004), and the guides stop
  describing the v1.9.0 skip.
- **Steps**:
  1. `CHANGELOG.md` → `## [Unreleased]` → `### Changed` (create the heading if absent). State
     plainly: in zones with daylight saving, a recurrence whose local time falls in a
     spring-forward gap now produces an instance at the time given by the pre-gap UTC offset
     (for example 02:30 → 03:30 EDT), and that instance counts toward COUNT and BYSETPOS. v1.9.0
     skipped it.
     - Cite RFC 5545 Erratum 4271 and link public issue `kentonium3/rrule-go#14`.
     - Say what callers should check: stored COUNT-bounded series, and BYSETPOS rules on gap days.
     - Target v1.10.0.
     - Follow `docs/runbooks/changelog-flow.md`; no private mission IDs.
  2. `docs/timezones.md` "Generated gaps and folds" (lines 35–44): replace "skipped … does not
     consume COUNT" with the new rule. Cover duplicates appearing once and BYSETPOS ranking
     distinct instants. "An explicit parsed gap anchor is different" (lines 47–75): remove "Later
     generated gap candidates are still skipped". Check that the example output still holds; run
     it.
  3. `docs/design.md:15`: "gap filtering" → "gap resolution with the pre-gap offset".
  4. Run `go run ./tools/changelog check`.
- **Files**: `CHANGELOG.md`, `docs/timezones.md`, `docs/design.md`.

## Test Strategy

- Mandatory: T-1 to T-11 (plan), the audit (T007), `FuzzIterateZoned`, the golden comparison.
- Commands: see `quickstart.md`. Go has no separate typecheck: `go vet ./...` and a clean
  `go build ./...` with Go 1.16 are the compiler gates. A passing `go test` on the current
  toolchain does not replace the Go 1.16 run.
- Half-by-half proof: revert D-2 alone (keep D-1) → T-3 red; revert D-1 alone → T-1 red. Save
  both to `evidence/half-by-half.txt`, then restore.

## Risks & Mitigations

- **Missed exit path** leaves `pending` undrained or emits after COUNT: grep for
  `finished = true`, and T-7 covers every exit kind.
- **Frontier too loose** lets `pending` grow: the T-6 and T-10 peak assertions.
- **Segment merge misses an overlap**: the T-11 Nuuk and T-8 Apia cases, plus the oracle in
  fuzzing.
- **Performance**: the merge only touches gap days and their overlapping neighbour; regular
  days stay arithmetic.
- **Test drift**: T007 forbids updating any expectation the oracle has not confirmed.

## Review Guidance

- The reviewer is a different model from `claude-opus-5-5`: Codex `gpt-6.1-sol` by default. Record
  the models and date in `reviews/WP01-review.md`.
- Verify:
  - every red file shows failures on `21cc96e`;
  - every exit uses the finish helper;
  - `anchorCollision` is gone and the shortcut is kept;
  - the frontier `S` matches plan D-2 for every frequency;
  - the audit's new values are oracle-confirmed;
  - the golden sensitivity checks fail as required;
  - the gates file includes the Go 1.16 run and both 60-second fuzz runs;
  - the changelog wording is consumer-facing and plain.
- Reject on any unexplained golden difference, any exported-API change, or any committed private
  path.

## Progress & Status

Progress, history and status live in the status event log, never in this file.

- Progress note: `spec-kitty agent tasks add-history WP01 --note "<what you did>"`
- Subtask done: `spec-kitty agent tasks mark-status T001 --status done`
- Status: `spec-kitty agent tasks status`
