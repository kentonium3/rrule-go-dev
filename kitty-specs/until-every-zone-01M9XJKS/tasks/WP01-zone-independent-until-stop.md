---
work_package_id: WP01
title: Zone-independent UNTIL stop, with its proof
dependencies: []
requirement_refs:
- FR-001
- FR-006
- NFR-001
- NFR-003
- C-001
- C-005
- SC-001
- SC-003
- FR-002
- FR-003
- FR-004
- FR-005
- NFR-002
- C-002
- C-003
- C-004
- SC-002
planning_base_branch: fix/until-every-zone
merge_target_branch: fix/until-every-zone
branch_strategy: Planning artifacts for this mission were generated on fix/until-every-zone. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/until-every-zone unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
- T008
phase: Phase 1 - Stop and proof
history:
- at: '2026-12-15T20:10:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: rrule.go
create_intent:
- rrule_until_zone_test.go
- docs/repro/15-until-every-zone/README.md
- docs/repro/15-until-every-zone/driver/main.go
- docs/repro/15-until-every-zone/main.go
- docs/repro/15-until-every-zone/tzscan/main.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- rrule.go
- rrule_until_zone_test.go
- docs/repro/15-until-every-zone/**
- CHANGELOG.md
- docs/issues/15-until-every-zone.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP01 – Zone-independent UNTIL stop, with its proof

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md`, `plan.md` (D-1, D-2, test plan, differential, benchmarks),
  `research.md` (R-1 to R-4), `data-model.md` and `quickstart.md`;
- `reviews/post-plan.md`, and the briefs `docs/issues/15-until-every-zone.md`,
  `docs/issues/03-until-scan.md` and `docs/issues/14-period-buffer.md`.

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

- **FR-001, FR-002, NFR-001:** for any DTSTART location, iteration of a rule with UNTIL ends once
  no period from the current one on can produce an instant at or before UNTIL. The #46 rule and
  the issue-03 rules in America/New_York, America/Sao_Paulo, Pacific/Apia and
  Australia/Lord_Howe finish in under 100 ms through `Iterator`, `All`, `Between`, `Before`,
  `After` and a `Set`.
- **FR-003, FR-004, C-002, SC-002:** occurrences and `String()` are byte-identical to v1.12.2. The
  differential shows it, and the mutant is caught in every group. The existing
  `rrule_until_test.go` goldens are unchanged.
- **FR-005:** a `Set` still returns RDATEs after its rule stopped.
- **FR-006:** every non-IANA location form is tested, or documented as outside the condition.
- **NFR-002, SC-003:** benchmarks show no regression beyond 5% against `main`.
- **NFR-003:** test, race, vet, gofmt, Go 1.16.15 and 60 s of each fuzzer pass.
- **C-001:** no exported change, no new dependency. **C-005:** changelog entry.

## Context & Constraints

- **Today:** `prepare()` (`rrule.go`) ends iteration when the period's civil midnight, read as UTC,
  is after `r.until`, but only if `r.dtstart.Location() == time.UTC`. `frontier()` computes, for
  the cursor period, its civil start (January 1 for YEARLY, day 1 for MONTHLY, the cursor's day
  otherwise, plus the truncated clock for HOURLY, MINUTELY and SECONDLY) minus the larger offset of
  that day's `newCivilDay` profile. `advance()` calls it to release pending gap instants.
- **The proof** is research R-1: every candidate of this or a later period is at or after T*,
  the earliest instant whose wall clock reaches the period start, and `frontier()` ≤ T* whenever
  the location's offsets stay within ±24 h and change at most once in 72 h (tzdata 2026f:
  −15:56:08..+15:13:42, changes at least 3.99 days apart; 6.96 before the 2026-12-15 review correction).
- **Go 1.16** stays the minimum: no generics, no `slices`, `maps`, `strings.Cut` or `atomic.Int64`.
- **RRULE-001:** smallest root-cause change. **AGENTS.md rule 2:** the repository is public, so
  no private material, bus traffic or absolute home paths in committed files.

## Branch Strategy

- **Branches.** Planning branch `kitty/mission-until-every-zone-01M9XJKS`; final merge target
  `fix/until-every-zone`.
- **Worktree.** Execution worktrees are allocated per computed lane from `lanes.json`. Implement with
  `spec-kitty agent action implement WP01 --agent claude --mission until-every-zone-01M9XJKS`.
- **Commits.** Conventional Commits ending with
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Scoped `git add`, no closing keywords.

## Subtasks & Detailed Guidance

### Subtask T001 – Red test: zoned scans finish

New file `rrule_until_zone_test.go` (package `rrule`). Follow `TestUntilScan` in
`rrule_until_test.go`: the expensive run happens in a child process (`os.Args[0]` with
`-test.run` and an environment variable naming the case), under a 3 s
`exec.CommandContext` watchdog, so a red run cannot leave a CPU-bound iterator behind.

Cases (`TestUntilZoneScan`):
- the #46 rule, `DTSTART;TZID=America/Sao_Paulo:20250209T004301` with
  `FREQ=MINUTELY;BYMONTH=10,5,11;BYHOUR=18,9;BYEASTER=2;UNTIL=20250210T035419Z`, parsed with
  `StrToRRule` and with `Parser{Lenient: true}.RRule`; expect 0 occurrences;
- the issue-03 rules with DTSTART 2026-01-05 10:00 local and UNTIL 2026-02-01T00:00Z, in each of
  the four zones: `FREQ=DAILY;BYHOUR=10;BYSETPOS=2` (default parsing accepts it because BYHOUR
  chooses) and `FREQ=DAILY;BYSETPOS=2,3,…,366` (Lenient, as `TestUntilScan` does); expect 0;
- a positive control in each zone, `BYSETPOS=1`, which must return its 27 occurrences (count
  them for the zone: DTSTART to UNTIL);
- operations: iterator drain (and a further `next()` must stay false), `All`, `Between(dtstart,
  until, true)`, `Before(until, true)`, `After(dtstart, true)`, and a `Set` holding the rule
  (`Set.All`).

Each child asserts the count and that the operation took under 100 ms, and logs the time.
**Red check:** run it on the unfixed tree first. The watchdog must kill the zoned children; record
the failure output in the WP history.

### Subtask T002 – Red test: where the iterator stops

`TestUntilZoneStopsAtBound`. Build an empty rule (one that never matches, such as
`FREQ=DAILY;BYMONTH=2;BYMONTHDAY=30`) per location form and drive `generate()` directly, as
`TestUntilEmptyStopsAtHorizon` does. After one `generate()`, assert `it.finished` and that the
cursor names the first period whose `frontier()` is after `r.until`. Compute the expected period
independently: step a copy of the cursor and evaluate the bound without `pastUntil`.

Location forms:
- named zones: the four above;
- `time.FixedZone("p14", 14*3600)`, `time.FixedZone("m12", -12*3600)`,
  `time.FixedZone("p0545", 5*3600+45*60)` and `time.FixedZone("UTC", 0)`;
- controls: `time.UTC` and `time.LoadLocation("UTC")` (which is `time.UTC`). These pass on the
  unfixed tree too, as intended;
- floating and DATE DTSTART parsed with Pacific/Apia as the default location
  (`StrToRRuleSetInLoc` or `Parser.RRuleSetFromLines` with the location), on 2011-12-29 and on the
  skipped 2011-12-30;
- floating and DATE UNTIL forms (`UNTIL=20260201T000000`, `UNTIL=20260201`) with a named-zone
  DTSTART;
- a named-zone rule **without UNTIL**: it must stop at the default horizon (`r.until`, DTSTART
  plus about 292 years) and not at MAXYEAR (Codex finding 9).

Red on the unfixed tree for every zoned and fixed-offset form; the iterator does not finish there
(it scans on). Bound each red run with a child process too, or drive only a bounded number of
`generate()` calls and assert `finished`.

### Subtask T003 – Regression tests: sets and boundaries

`TestUntilZoneSet` (FR-005): a `Set` with RRULE
`DTSTART;TZID=America/New_York:20260105T100000` / `FREQ=DAILY;BYHOUR=10;BYSETPOS=1;UNTIL=…`
(a few days), an RDATE three days after UNTIL, an EXDATE on one occurrence before UNTIL and an
EXDATE after UNTIL. Assert the hand-written list, including the RDATE at the end. Also a variant
whose rule never matches (BYMONTH outside the span): the set returns only its RDATE, promptly.

`TestUntilZoneBoundaries` (FR-003, FR-004): table-driven, for YEARLY, MONTHLY, WEEKLY (WKST=SU,
crossing 2026/2027), DAILY, HOURLY (with BYMINUTE=0,30), MINUTELY (with BYSECOND=0,30, and a
filtered `INTERVAL=7;BYHOUR=9` jump) and SECONDLY (BYHOUR and BYMINUTE filters). Zones: the four
plus Apia across 2011-12-29 to 2011-12-31 and Sao_Paulo's 2018-11-04 midnight gap. For each rule:
- compute the period's `frontier()` instant for the period after the last occurrence, using a
  test helper that steps a fresh iterator;
- set UNTIL to that instant, ±1 s, and to the last occurrence (inclusive equality);
- expected occurrences: hand-written for a few, otherwise `dstAgree`, which knows nothing of the
  stop, only where the rule is in the oracle's subset (no BYWEEKNO, BYYEARDAY, BYEASTER, no
  explicit later-fold DTSTART, zones within ±15 h).
Further rows: an explicit later-fold DTSTART (`time.Date` in New York 2026-11-01 01:30 at −05:00,
given as `ROption.Dtstart`) with hand-written expectations; gap instants pending across UNTIL (New
York 2026-03-08, MINUTELY through 02:00..03:00 with UNTIL between a nominal and a shifted instant);
year 0 (DTSTART 0000-01-01 in New York) and year 9999 (DTSTART 9999-12-30, DAILY, UNTIL
9999-12-31T12:00Z).

These guard against an off-by-one in T004. They pass on the unfixed tree, except where the
unfixed tree would scan for too long. Keep every case bounded, so it stays fast on both.

### Subtask T004 – Implement the stop

In `rrule.go`:

1. Extract the period start from `frontier()` into one helper both use, for example:

   ```go
   // periodStart is the cursor period's unfiltered civil start: its date and
   // clock (seconds). Every candidate of this or a later period is at or after it.
   func (iterator *rIterator) periodStart() (year int, month time.Month, day, clock int)
   ```

2. Cache the profile `frontier()` builds in a new private field (for example
   `bound civilDay`), keyed by year, month and day like `civilDay()`. Use a separate field from
   `iterator.profile`, so the expansion's cache is never evicted, and recompute on a miss.
   `newCivilDay` normalizes the date, so compare normalized fields (or the `midnight` value).

3. Add:

   ```go
   // untilMargin delays the exact UNTIL check until the period's civil start,
   // read as UTC, is within two days of UNTIL. Every tzdata offset is under 16
   // hours from UTC (modern offsets span 26 hours, −12:00 to +14:00), so the
   // exact check could not succeed earlier in any IANA zone. Skipping it only
   // delays the stop; it never changes an occurrence, for any location.
   const untilMargin = 2 * 86400

   // pastUntil reports that no candidate of this or a later period can be at or
   // before UNTIL: frontier() lower-bounds them all (research R-1 of mission
   // until-every-zone: offsets within ±24 h, at most one change in 72 h).
   func (iterator *rIterator) pastUntil() bool
   ```

   It computes the start's Unix seconds read as UTC
   (`time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() + int64(clock)`), returns false if that is
   `<= r.until.Unix() - untilMargin`, and otherwise returns `iterator.frontier().After(r.until)`.

4. In `prepare()`, replace the whole `if r.dtstart.Location() == time.UTC { … }` block with

   ```go
   if iterator.pastUntil() {
       iterator.exhaust()
       return true
   }
   ```

   Keep the comment there short and accurate (no location condition any more).

Check after the change: T001 and T002 green; `TestUntilEmptyStopsAtHorizon`, `TestUntilGolden`,
`TestUntilScan`, `TestDensePeriod*` and the DST suites unchanged and green.

### Subtask T005 – Benchmarks

`BenchmarkUntilZoned` in `rrule_until_zone_test.go`, with sub-benchmarks for DAILY, HOURLY,
MINUTELY, SECONDLY and MONTHLY rules in America/New_York, each iterating a fixed number of
occurrences:
- (a) `far`: UNTIL a year past the occurrences iterated, so iteration stays outside the margin;
- (b) `margin`: UNTIL within the last two days of the occurrences iterated, so every period runs
  the exact check;
- (c) `dst`: as (b), across 2026-03-08's gap.

The benchmark must compile against `main`'s code too: use only the public API (`NewRRule`,
`Iterator`). Run both trees (a temporary worktree of `main`, with the benchmark file copied in)
with `-run='^$' -bench=BenchmarkUntilZoned -count=10`, pinned with `taskset -c N`. Compare with
benchstat (`go run golang.org/x/perf/cmd/benchstat@latest` is fine for the measurement: a tool
run, not a dependency). Record the table in the brief. Any regression beyond 5% fails NFR-002;
investigate before accepting.

### Subtask T006 – Differential against v1.12.2

`docs/repro/15-until-every-zone/` (every Go file `//go:build ignore` plus `// +build ignore`):
- `driver/main.go`: reads a case list (generated in-process from a fixed seed, plus the
  deterministic fixtures), and for each case prints one line: case id, `String()`, every
  occurrence in RFC 3339 UTC, and `end` (exhausted). It applies a per-case timeout by iterating in
  a goroutine and printing `timeout after N` if it expires. It imports only
  `github.com/kentonium3/rrule-go` and the standard library.
- `main.go` (runner, run from the candidate tree's root): builds the driver twice in temporary
  modules, against the published `github.com/kentonium3/rrule-go v1.12.2` (module cache, as
  comparator 12's README does) and against the candidate (`replace` to the tree), runs both, and
  compares line by line. It also builds a **mutant**: a copy of the candidate tree whose
  `pastUntil` returns `iterator.frontier().Add(24 * time.Hour).After(r.until)`, applied by an
  exact string replacement that must match once. It requires a difference in **every group**:
  each frequency, each named zone, the fixed offsets, the parsed floating and DATE forms, and sets.
- Tiers (plan, Differential): mandatory deterministic fixtures, drained completely with zero
  exclusions and the last occurrence printed; seeded random rules compared where v1.12.2
  finishes. Each timed-out random case is checked against `dstOracle` when it is in the oracle's
  subset (export the case list as JSON, and have a test behind an environment variable, such as
  `RRULE_UNTIL_ORACLE_CASES=<file>`, run the oracle on it), and the rest are rerun on v1.12.2 with
  a timeout of minutes (`-long` flag, run in the background). The runner prints counts per
  tier: compared, oracle-checked, long-rerun compared, and checked by neither.
- `tzscan/main.go`: the tzdata scan behind research R-1 (offset extremes, largest step, closest
  offset changes; 1800 to 2100 at 15-minute steps), taking the zoneinfo directory as an argument.
- `README.md`: purpose, files, how to run, the latest results (counts, tzdata version), and
  what is excluded and why.

No absolute home paths in committed files: take directories as flags or temporary dirs.

### Subtask T007 – Gates

Run and record (WP history, and the brief's Verification section):
- `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty);
- Go 1.16.15: `go install golang.org/dl/go1.16.15@latest && go1.16.15 download`, then
  `go1.16.15 test ./...` (or the toolchain mise provides);
- `go test -run='^$' -fuzz='^FuzzIterate$' -fuzztime=60s .` and the same for `FuzzIterateZoned`;
- comparator 12 against v1.11.1 with its overrides (its README's commands): `RESULT: PASS`;
- the differential (T006): zero differences, the mutant caught in every group, tier counts.

### Subtask T008 – Changelog and brief

- `CHANGELOG.md`, under Unreleased, **Fixed**: one consumer-focused entry linking
  [#46](https://github.com/kentonium3/rrule-go/issues/46). A rule with UNTIL whose DTSTART is not
  in UTC now stops once no later occurrence can reach UNTIL, so rules that match rarely or never
  no longer scan to the year 9999. Occurrences are unchanged. Run `go run ./tools/changelog check`.
- `docs/issues/15-until-every-zone.md`: add a **Verification** section with the measured results
  (T001 red output summary, timings, benchmark table, differential counts, gates), and the
  implementer model and date. No bus IDs or private paths.

## Test Strategy

Red first: T001 and T002 must fail on the unfixed tree before T004. T003 guards behaviour on both
trees. T006 is the direct byte-identity proof against v1.12.2, with a positive control per group.

## Definition of Done

- T001 to T008 complete, each recorded with `spec-kitty agent tasks mark-status`.
- Every gate in T007 passes; the differential reports zero differences and the mutant is caught
  in every group; tier counts recorded.
- No exported identifier changed (`go doc` of the package, or `git diff` review, shows none).
- The brief's Verification section and the changelog entry are written.

## Risks

- **Dropped occurrence from an off-by-one** between `periodStart` and `frontier()`: T003's
  boundary rows and T006's fixtures and mutant target exactly this.
- **Profile cache aliasing**: the cache must be keyed by the normalized date, and must not
  replace `iterator.profile`.
- **Benchmark noise**: pin to one CPU, use `-count=10`, and compare medians with benchstat.
- **Baseline timeouts**: deterministic fixtures must keep matching after UNTIL so v1.12.2 ends.

## Reviewer Guidance

The reviewer is Codex (gpt-6.1-sol, read-only), a different vendor from the implementer, with the
review brief naming the property: **no occurrence may change for any rule or set**. Check:
1. `pastUntil` returns true only when `frontier()` is strictly after UNTIL, and the margin only
   delays it.
2. `periodStart` gives the same start `frontier()` used before (diff the old and new
   `frontier()`).
3. The cache cannot return a profile for the wrong date.
4. T001 and T002 were red on the unfixed tree, as recorded.
5. The differential's mutant is caught in every group, and no fixture is excluded.
