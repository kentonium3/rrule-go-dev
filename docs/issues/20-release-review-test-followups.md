# 20: Stricter v1.13.0 tests, and the hand-built zone limit

**Status: merged publicly as kentonium3/rrule-go#55 on 2026-12-16 (no release needed: tests and docs only).**

Public issue: [kentonium3/rrule-go#54](https://github.com/kentonium3/rrule-go/issues/54). It
collects CodeRabbit's review of kentonium3/rrule-go#52 that wasn't fixed before v1.13.0.

**Vehicle:** kitty-light (Kent asked for it, 2026-12-16).
- The changes are test-only, plus one package-doc paragraph. The library code doesn't change.
- Each design is the one stated in its review thread.

**Deviation:** the post-plan review ran on this brief and the finished diff together, not before
the build. The test designs were fixed by the threads, so there was no separate plan to review
first. Pre-merge review runs as usual.

## Changes

1. **`drainBounded` reads a 501st value.**
   - It returns `errOverCap` instead of a truncated schedule.
   - The generator redraws a case with more than 500 values, for a rule and now also for a whole
     set.
   - Seed 20261216 redraws 4 of 2000 cases. Each of those was previously compared only up to its
     500th value.
2. **Field coverage is required only when a run has at least the `-short` size (500 cases).**
   Below that it is logged, so `-clonediff.cases=1` can pass.
3. **`TestContextStopLatency` counts a run as interrupted only if it reports `context.Canceled`.**
   - A nil error after the timer fired is a natural finish, measured from the start.
   - Any other error fails.
   - The workloads now return the query's error.
4. **`TestIteratorContextConcurrent`:** the cancelled workers must yield exactly the first 50
   values, nothing after the cancellation, and `context.Canceled`.
5. **`TestIteratorContextWorkBetweenPolls`:** the never-matching Feb 30 rule must reach a budget
   poll. Cancelling there must stop it with `context.Canceled`.
6. **Set "rule stopped mid-search":** after the rule stops, the set must not attempt a delivery.
7. **`TestBetweenContextPublicPrefix`:**
   - The RDATE now sits inside the window and before the stop.
   - Each public `BetweenContext` must return exactly the in-window values of the first 59
     offered, and `context.Canceled`.
8. **Known limit:** `doc.go` gains a Time zones section that states the condition on a
   location's offsets and what happens outside it. Brief 15 records the consequences, with
   examples.

**Changelog:** no entry. The tests aren't user-facing, and the doc paragraph describes how v1.13.0
already behaves.

## Red step: mutation checks

These tests already pass, so each is shown to catch a defect the old test missed. One deliberate
change to the library is applied to a copy of dev main (old tests) and to this branch (new tests):

| Mutation | Old test | New test |
| --- | --- | --- |
| `errValue` always returns nil (item 3, run with `RRULE_LATENCY=1`) | pass | FAIL |
| The delivery check ignores a stop (item 4) | pass | FAIL |
| A spent budget does not poll (item 5) | pass | FAIL |
| The merge treats a stopped rule as exhausted (item 6) | pass | FAIL |
| `Set.BetweenContext` drops its last value on a stop (item 7) | pass | FAIL |
| No mutation, `-clonediff.cases=1` (item 2) | FAIL | pass |

For item 1, the 4 redrawn cases are the evidence: each was a truncated comparison before.

With no mutation, the latency test passes:
- 13 workloads have 20 interrupted runs each, max 1.6 ms;
- `normalize` finishes on its own within 1.4 ms;
- 17 of the `set-exdate-2m` runs finished before their timer.

## Review (Codex, 2026-12-16; post-plan and pre-merge together)

**Round 1: REQUEST CHANGES.** Two findings, both about the `doc.go` paragraph, both accepted:

1. **The promise followed the loading API, not the data.** `time.LoadLocation` can load custom
   TZif data, through `ZONEINFO` or `Local`. The paragraph now names the condition, and says that
   IANA zones and `time.FixedZone` meet it.
2. **The consequence was understated.** Outside the bound, occurrences can get the wrong offset
   even without UNTIL. Reproduced with a TZif-built zone; see brief 15. The paragraph now says so.

The test changes had no findings.

**Round 2: REQUEST CHANGES.** One finding, accepted: `time.FixedZone` allows offsets beyond 24
hours, so it qualifies as a constant offset, not under the 24-hour bound. `doc.go` now states both
cases and names tzdata 2026f as the release checked. Brief 15 is corrected to match.
