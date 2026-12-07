# WP01 review record

Implementer: Claude Opus 5.5 (`claude-opus-5-5`). Reviewer: Codex CLI, model `gpt-6.1-sol`, read-only
sandbox. These are different models from different vendors (AGENTS.md rule 7).

## Cycle 1: REJECT (2026-12-07, commit `8c3d762`)

Final answer: [WP01-review-1-codex-output.txt](WP01-review-1-codex-output.txt). It found nothing to fix in
D-1 to D-4, the pending buffer and frontier, BYSETPOS merging and buffer ownership, the T007 values,
API preservation, Go 1.16 compatibility, dependencies or the changelog.

| # | Severity | Finding | Disposition (commit `5872776`) |
|---|---|---|---|
| 1 | Blocking | Absolute home paths in `reviews/post-plan-review-3-codex-output.txt` | Fixed: repository-relative links. The paths remain in earlier commits on the unpushed mission branch; see "Publication note" below |
| 2 | Should-fix | Comparator COUNT exception excused arbitrary trailing loss | Fixed: each lost trailing occurrence needs an added gap instance or a gap instant removed by EXDATE. New sensitivity check: COUNT row truncated to its first occurrence, detected |
| 3 | Should-fix | Comparator BYSETPOS exception excused any change in a gap period | Fixed: the change must share its FREQ period with a gap instance of the same row, keyed by the instance's pre-gap wall time. New sensitivity check: ordinary BYSETPOS occurrence moved a minute, detected |
| 4 | Nit | Oracle truncated pre-1970 sub-daily periods | Fixed: floor the remainder. Self-check case red on the previous commit, green after |
| 5 | Nit | Timezones guide said all releases before v1.10.0 skipped gap times | Fixed: "v1.9.0 skipped" |

After the fixes the golden comparison is unchanged in substance (995 rows, 65 changed and explained,
0 failed), and all five sensitivity checks are detected. `go test ./...`, `go vet`, `gofmt` and the
Go 1.16.15 run pass. The library code is unchanged since `a45c01f`, so the race, fuzz and benchmark
evidence still applies.

Only the reviewer's final answer is committed. Its tool log included contents of local, private
configuration files.

## Cycle 2: REJECT (2026-12-07, commit `ea409fe`)

Final answer: [WP01-review-2-codex-output.txt](WP01-review-2-codex-output.txt). It confirmed all five
cycle-1 fixes and found no library problem. Its four should-fix findings showed the golden
comparator's (b) heuristics could still excuse doctored rows (a wrong-minute gap instance, an
inserted value in a BYSETPOS gap year, double-counted trailing loss, and EXDATE credit for a time the
rule never generates).

Disposition (one change answers all four): a changed row is now accepted only if it is exactly the
independent reference oracle's expansion of the fixture (`TestGoldenChangedRowsMatchOracle`,
driven by the comparator). The heuristics stay only as explanatory labels. Each counterexample is
a sensitivity check (finding 4 through a new control fixture, `gap-ny-exdate-not-generated`),
and all ten checks are detected. All 65 changed rows match the oracle, and the 931 other rows are
byte-equal to v1.9.0. The library code is unchanged since `a45c01f`.

The machine lost power during this rework. The raw cycle-2 log was lost with the scratch directory;
the committed final answer is the reviewer's text as delivered.

## Cycle 3: REJECT (2026-12-07, commit `bfa1d28`)

Final answer: [WP01-review-3-codex-output.txt](WP01-review-3-codex-output.txt). It confirmed all four
cycle-2 findings resolved by exact oracle comparison, the 17+exclusions sample cap, exhaustion
semantics and full coverage of changed rows, and found no library problem.

| # | Severity | Finding | Disposition |
|---|---|---|---|
| 1 | Should-fix | A failed oracle run could leave stale verdicts that were then trusted | Fixed: the verdict file is deleted before each run, and a failing oracle test fails the comparison. Proven on a scratch copy: with 11 old verdict files present and the oracle test broken on purpose, the comparator exits 1 |
| 2 | Nit | Oracle fixture semantics differed from the driver (floating DTSTART in a location, fragment starts, unqualified EXDATE) | Fixed: the oracle rule is built from the options the driver builds (`StrToROptionInLocation`, start as `time.Time`), and an unqualified EXDATE uses the row's location. All 65 changed rows still match |
| 3 | Nit | The EXDATE sensitivity check did not isolate the oracle | Fixed: the five oracle-protection checks also require the oracle's own verdict on the doctored row to be a rejection; all five do |

The reviewer notes that parsing (`StrToROption*`, `civilFromTime`, `parsedStart`) is shared with the library. The
oracle is independent in resolution, expansion, ordering and ranking. The hand-written expectations in
`rrule_dst_test.go` anchor the DST behaviour separately.

## Cycle 4: REJECT (2026-12-07, commit `d5b860f`)

Final answer: [WP01-review-4-codex-output.txt](WP01-review-4-codex-output.txt). It confirmed the cycle-3
fixes (fresh verdicts, driver-mirrored parsing, oracle-isolated checks), confirmed the
`oracleFromOption` refactor leaves the oracle unchanged, and found no library defect.

| # | Severity | Finding | Disposition |
|---|---|---|---|
| 1 | Should-fix | An EXDATE without a zone defaulted to UTC (or the fixture location) instead of the set's shared DTSTART location, as `str.go` does | Fixed in the oracle and in the report labels: a value without a zone uses the shared DTSTART's location, else the row's. New fixture `gap-set-ny-exdate-unqualified` (the review's scenario) changes as expected. New oracle-isolated sensitivity check (the doctored row keeps the excluded gap instant) is rejected by the oracle itself |

Golden result after the fix: 997 rows, 931 identical, 66 changed and each exactly the oracle's expansion, 0 failed;
all eleven sensitivity checks detected.

Provenance note: `goldenExpected` also prefixes a bare rule line with `RRULE:` (as the driver accepts bare
fragments). That line reached the cycle-2 commit `85743de` although the implementer does not recall writing it,
possibly in a turn lost to the power outage. It is behaviour-preserving and was reviewed in cycles 3 and 4.

## Cycle 5: APPROVE (2026-12-07)

Final answer: [WP01-review-5-codex-output.txt](WP01-review-5-codex-output.txt). No blocking or should-fix
findings. The reviewer traced the cycle-4 fix against `str.go`, recomputed the new fixture independently,
re-reviewed the full non-mission diff, iterator ordering and termination, BYSETPOS deduplication, oracle
construction, tests and evidence, and confirmed the library code is unchanged since `a45c01f`.

Summary: five cycles, all by Codex `gpt-6.1-sol` against implementer `claude-opus-5-5`. Every rejection after
cycle 1 concerned the golden-comparison tooling, not the library. Cycle 1 also found the committed private paths.

**Publication note.** Recording this rejection made spec-kitty write an absolute `feedback_path` into
`status.events.jsonl` and `status.json` (known upstream issue spec-kitty/spec-kitty#7907; recurrence
reported). The event log is owned by the workflow and is not hand-edited. Recording cycles 2 to 4 wrote further
such values. Before the branch is published, the maintainer decides how these occurrences are handled.
