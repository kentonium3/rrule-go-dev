# Post-plan review: stop-evaluation-01M9ZB9X

- **Reviewer:** Codex CLI, model gpt-6.1-sol, read-only sandbox, 2026-12-16. The implementer and planner
  is Claude Opus 5.5 (the rrule-library lead), a different vendor.
- **Inputs:** the brief, spec, plan, research, data model, contract and quickstart, and `rrule.go`,
  `rruleset.go` and `util.go` at main 328f5b3.
- **Verdict:** revise before tasks. 10 major findings and 1 minor. All were folded in on 2026-12-16;
  the revised plan is a second-round input.

| # | Finding | Disposition |
| --- | --- | --- |
| 1 | Duplicate BY values (for example a million `BYYEARDAY=366`) make one period unbounded and unpolled | Fixed at the root: plan D-3 deduplicates the private evaluation lists in `buildRRule`, for every caller. New FR-009. Duplicate-heavy rules are in the poll tests and the differential. |
| 2 | 256 steps don't bound latency: timeset rebuilds (HOURLY with every minute and second) are heavy steps | Plan D-2 now uses weighted units, charging `len(timeset)`, `len(dayset)`, `yearlen`, ranking entries and pending emissions. R-3 calibrates `pollUnits` to under 1 ms of work. |
| 3 | Set construction (sorting, priming the rule's first occurrence) is outside the design | Plan D-4: a done check before setup, the latch created before priming and shared with the rule, a stop during priming propagated. Sorting caller lists is excluded from NFR-001 and documented (R-7). |
| 4 | Pending drains and ranking inner loops are unaccounted | `release` and `exhaust` charge per pending emission, and ranking charges segments and gap-window entries (D-2). The Apia pending drain is a poll-coverage test. |
| 5 | Growing `between`'s result slice can't be interrupted | Accepted as a documented exclusion from NFR-001 (R-7, contract) |
| 6 | The generator's `finished` flag and public exhaustion are conflated; COUNT=1 could report a stop after its last value | Plan D-1: a separate public state, and "known exhaustion wins" before any poll. Tests cover COUNT=1, a drain-then-cancel, and an empty rule. FR-003 is reworded. |
| 7 | Cancellation racing a `Next` is unspecified | Plan D-1 sets one linearization rule: a value is returned only if the last check found the context not done, including a delivery check. In the Set, a stopped child discards the saved candidate. Tested with the poll hook. |
| 8 | Five inline fields move `rIterator` from the 704-byte to the 768-byte allocation class | One `*cancelState` pointer (696 bytes). A size-class test and `-benchmem` gates are in place (R-6, D-6). |
| 9 | The differential exercises only `Background`'s nil `Done()` | Three contexts (Background, an uncancelled `WithCancel`, a future deadline), plus coverage counts and six targeted mutants (D-6) |
| 10 | The wall-clock latency test is vacuous or flaky | Deterministic poll-coverage tests through a test hook cancel at the k-th real poll and count units after it. The wall-clock measurement is opt-in and reported, not asserted in CI (D-6). |
| 11 | Nil context and `errFn` concurrency are undefined | The contract now covers these: nil panics; `Done() == nil` takes the no-signal path; `err` is read after `Next` returns false by the iterating goroutine. |

## Round 2 (Codex gpt-6.1-sol, read-only, 2026-12-16)

- **Verdict:** revise before tasks. 3 high findings and 5 medium.
- **Resolved from round 1:** #5, #8 (its allocation-class issue), #9 and #11. Codex checked every use
  site of the D-3 duplicate transformation and found it sound.
- **Round 2 findings:** all folded in on 2026-12-16. The lead proceeds to tasks without a third
  round, because each remaining point is either fixed in the plan or made a measured gate in WP01.
  The per-WP and post-merge Codex reviews re-check them.

| # | Finding | Disposition |
| --- | --- | --- |
| 1 | A shared terminal state lets a rule's natural end suppress a later Set RDATE | The shared `stopSignal` carries detection and the stopped outcome only; `ended` is local to each iterator. A COUNT=1-plus-RDATE test is added (D-1, D-6). |
| 2 | BYEASTER is unvalidated, so millions of distinct offsets are unbounded | Offsets outside −116 to 373 can never apply in any year; they are dropped privately, with an out-of-range sentinel kept if the list would become empty (D-3). |
| 3 | DATE EXDATE classification at Set construction is unpolled | Covered by the documented exclusion for construction-time preprocessing of caller lists (R-7), followed by a poll (D-4) |
| 4 | Cursor normalization for huge intervals is not charged | Bounded by the calendar horizon. Measured in WP01 against 1 ms, with a charge added if it exceeds that (D-2, R-8). |
| 5 | BYSETPOS selection work is not charged | Finite after dedupe (at most 732 positions). The worst aggregate is measured in WP01 against 1 ms, with a charge per position if it exceeds that (D-2, R-8). |
| 6 | Done-context precedence for empty schedules contradicts FR-006 | Construction-time precedence: a context already done gives its error. After construction, known exhaustion wins (D-1, D-6). |
| 7 | Poll-coverage tests can cancel at the entry or delivery check without reaching the named site | The hook reports the site and forced/budget kind. Tests cancel at the first budget poll from the named site and fail if it is never reached (D-6). |
| 8 | Per-occurrence forced polls threaten the 5% gate | The entry poll is removed. One delivery receive per value remains, and none for a rule nested in a Set. The NFR-003 benchmark runs first in WP01, with a lead decision point if it fails (D-1, D-6). |
