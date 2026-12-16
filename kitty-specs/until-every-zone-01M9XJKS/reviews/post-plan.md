# Post-plan review: UNTIL early stop in every time zone

**Date**: 2026-12-15. **Reviewer**: Codex CLI 0.171.0, model gpt-6.1-sol, read-only sandbox, run
through the personal Codex home. A different vendor from the implementer.
**Implementer**: Claude Opus 5.5 (claude-opus-5-5).
**Inputs**: AGENTS.md, briefs 03, 14 and 15, spec, plan, research, data model, and the code in
`rrule.go`, `civil_time.go` and `rruleset.go`.

The reviewer found **no IANA-zone counterexample to the bound**. It confirmed that the period's
civil start is a real lower bound on candidate civil times for every frequency (WEEKLY starts at
the cursor, YEARLY at January 1, sub-daily starts truncate the expanding clock parts), and that
`exhaust()` drains pending gap instants through `emit()` rather than discarding them.

| # | Severity | Finding | Disposition |
|---|----------|---------|-------------|
| 1 | major | R-1's "a later civil day is a day later" fails for sub-daily periods, and its −12:00..+14:00 offset range is false historically (−15:56:08, +15:13:42 in tzdata 2026f). | R-1 rewritten as a proof through T*, the earliest instant whose wall reaches the period start. It needs no civil distance, only offsets within ±24 h and at most one change in 72 h. Both conditions measured on tzdata 2026f by a local scan (offset changes at least 6.96 days apart) and stated as tzdata properties, not guarantees. |
| 2 | major | A capped differential, or one with COUNT, can pass without reaching the new stop. A global positive control does not show sensitivity per group, and a 1% exclusion allowance could hide a whole mandatory group. | Two tiers: deterministic fixtures drained completely, with last occurrence and termination printed and zero exclusions; random rules with every timeout checked by the oracle or a long background v1.12.2 rerun, with counts reported (also the lead's note). The positive control must show differences in every group. |
| 3 | major | No deterministic sub-daily boundaries, later-fold DTSTART, pending gap instants straddling UNTIL, or year-0/9999 cases. | Added to FR-003, test 4 and the differential fixtures, with UNTIL on the last occurrence for inclusive equality. |
| 4 | minor | The oracle picks the first fold instant for DTSTART, lacks BYWEEKNO/BYYEARDAY/BYEASTER, and its 15 h margin is too short for zones past ±15 h. | The oracle is used only within its subset. Other cases use hand-written instants and the direct v1.12.2 differential. |
| 5 | minor | "No cost before UNTIL" overstated: inside the margin, every sub-daily period would build a fresh profile. Benchmarks took only 100 occurrences far from UNTIL. | `frontier()` caches its last profile in a private field. Benchmarks cover iteration outside the margin, inside it, and across a DST transition inside it. |
| 6 | minor | `time.LoadLocation("UTC")` returns `time.UTC`, so it is not a distinct location. | Kept as a control; `time.FixedZone("UTC", 0)` is the distinct zero-offset location. Spec, plan and research corrected. |
| 7 | minor | C-002 claimed "any input" while the assumptions excluded caller-built locations. R-2 over-reduced DTSTART to "location plus instant". | C-002 now states the location condition. R-2 describes location, instant and nominal anchor, and covers the skipped-day DTSTART. Floating and DATE DTSTART are tested with Apia as the default location. |
| 8 | major | `spec.md` and `plan.md` carried coordination-bus message IDs, which AGENTS.md hard rule 2 forbids in this public repository. | Removed from the four unpushed mission commits by a tree filter before any push. Nothing was published. |
| 9 | minor | Spec and brief said rules without UNTIL still scan to year 9999; the plan correctly says they stop at the default UNTIL. | Spec and brief aligned; test 2 pins the stop at the default horizon in a named zone. |

*Correction, 2026-12-15 (WP01 review):* finding 1's "at least 6.96 days apart" is wrong; the
scan skipped changes before 1970. The closest pair is Africa/Freetown in 1939, 3.99 days apart,
still above 72 hours. See `reviews/WP01.md`.

Verdict: the design stands. All findings are folded into the planning artifacts before
`/spec-kitty.tasks`.
