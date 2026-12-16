# Post-merge review: UNTIL early stop in every time zone

**Date**: 2026-12-15. **Reviewer**: Codex CLI 0.171.0, model gpt-6.1-sol, read-only sandbox, run
through the personal Codex home. A different vendor from the implementer.
**Implementer**: Claude Opus 5.5 (claude-opus-5-5).
**Scope**: the complete consolidated diff on `fix/until-every-zone` from `e520abc` (the target
before the mission; its `rrule.go` equals v1.12.2), including the mission artifacts, for
integration, consistency, quality, Go 1.16 compatibility and public-repository hygiene.

Codex found **no occurrence-changing defect** by static inspection and did not rerun the tests.
Verdict: CHANGES REQUESTED. All four findings were fixed in a follow-up commit on
`fix/until-every-zone`.

| # | Severity | Finding | Disposition |
|---|----------|---------|-------------|
| 1 | important | The differential lacked the year-0/9999 and later-fold DTSTART fixtures the plan and the post-plan review promised (the driver could not express a later-fold instant), and the random tier never used COUNT although the plan said it did. Candidate-only edge tests do not prove v1.12.2 equivalence. | The driver gained an `Instant` case form (an RRULE fragment started at an exact instant in a named zone). New fixtures: a later-fold DTSTART in each named zone, for every frequency at period boundaries, and DTSTART in years 0 and 9999. A new tier of 300 random rules with COUNT and UNTIL, from its own seed, so the first 1,500 are unchanged. Rerun: 5,849 cases, 4,049 fixtures equal with none excluded, mutant caught in all 19 groups (fold 518, year-edge 240, random-count 43), `RESULT: PASS`. Two new cases neither method covers are listed and checked by hand in the brief. |
| 2 | minor | `TestUntilZoneScan` ran up to 84 child processes at once under a 3 s watchdog covering start-up; a loaded or `-race` CI run could kill a correct child. | At most one child per CPU, and a 10 s watchdog. The 100 ms limit is measured inside the child, unchanged. Still red on the unfixed tree (60 fail, 24 controls pass) and green on the fix; `go test -race ./...` passes. |
| 3 | minor | `data-model.md` described the planned cached day profile, not the built `RRule.untilKey`, `boundDay` and `boundAt`; `research.md` R-3 still claimed one `time.Date` per period. | Both updated to the built design, with dated notes. |
| 4 | minor | `plan.md`'s charter check carried coordination-channel content (a stale directive's baseline and how it was resolved). | Replaced by the rule it rests on: the baseline is v1.12.2 per AGENTS.md hard rule 3. |

The acceptance matrix keeps the evidence recorded at acceptance (the first differential run);
the brief's Verification section carries the rerun's numbers.
