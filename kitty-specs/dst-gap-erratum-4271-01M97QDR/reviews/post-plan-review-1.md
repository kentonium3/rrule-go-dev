# Post-plan review 1: Codex

- **Date**: 2026-12-07
- **Plan author**: Claude Opus 5.5 (`claude-opus-5-5`)
- **Reviewer**: Codex CLI 0.171.0, model `gpt-6.1-sol` (different vendor), `codex exec -s read-only`, prompt on stdin
- **Inputs**: spec.md, plan.md, research.md, data-model.md, quickstart.md, decisions/, brief 08, civil_time.go, rrule.go, rruleset.go, rrule_dst_test.go, AGENTS.md, charter.md, at commit `675c722`
- **Verdict**: do not approve as written (2 blockers, 4 majors)

## Dispositions

| # | Severity | Finding | Verified by plan author | Disposition |
|---|---|---|---|---|
| 1 | blocker | The pending buffer only releases on a nominal instance or termination. A gap-only selector (NY `YEARLY;BYMONTH=3;BYDAY=2SU;BYHOUR=2;BYMINUTE=30;COUNT=1`) never releases and accumulates to MAXYEAR, millions of entries with dense BYMINUTE/BYSECOND | Yes, by reading D-2 | Accepted: add a release frontier per period and tests T-6 (plan D-2) |
| 2 | blocker | The `civilCandidate` anchor shortcut also preserves an authoritative later-fold DTSTART (`TestDSTAuthoritativeLaterFold`); deleting it changes fall-back behaviour | Yes: `civil_time.go:210-214`, `rrule_dst_test.go:265-275` | Accepted: keep the shortcut and flag it as shifted when its clock is in a gap; delete only `anchorCollision` and the `dayRanks` anchor branch (plan D-4) |
| 3 | major | Cross-day collisions inside one BYSETPOS period (Apia 2011-12-30) must be removed before ranking; a `timeContains` check on the selected set comes too late | Yes: `rrule.go:685-712`, `TestDSTGapAnchorCrossDayRanks` | Accepted: merge overlapping day segments before computing ranks (plan D-3) |
| 4 | major | "Flush at finish" through `emit` after COUNT is exhausted emits extra results (`count` 0 means unbounded) | Yes: `rrule.go:919-939` | Accepted: a termination contract by reason (plan D-2) |
| 5 | major | FuzzIterate and BenchmarkDSTAnnualBysetpos are UTC-only and cannot exercise the new machinery | Yes: `rrule_fuzz_test.go`, `rrule_dst_test.go:336` | Accepted: a zoned fuzz target with a reference oracle, and a zoned benchmark (plan tests T-6 to T-9) |
| 6 | major | Golden rows mix String and occurrences; the inherited comparator pins historical hashes; first-16 sampling misses transitions | Yes: `docs/repro/05-07-backlog/golden/main.go:57-62,164-170,206-235` | Accepted: a field-specific comparator for this mission, with sensitivity checks (plan Golden) |

Codex ran no behavioural probes; the findings come from reading the source and were verified the same way.
