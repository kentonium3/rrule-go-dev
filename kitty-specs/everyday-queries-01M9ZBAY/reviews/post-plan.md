# Post-plan review: Next N, count and membership

**Date**: 2026-12-16. **Reviewer**: Codex CLI 0.171.0, model gpt-6.1-sol, read-only sandbox, run
through the personal Codex home. A different vendor from the implementer.
**Implementer**: Claude Opus 5.5 (claude-opus-5-5).
**Inputs**: AGENTS.md, brief 16, spec, plan, research, data model, contract, quickstart, and the
code in `util.go`, `rrule.go`, `rruleset.go`, `str.go` and `parser.go`.

Verdict as given: revise before tasks. All findings are folded into the planning artifacts.

| # | Severity | Finding | Disposition |
|---|----------|---------|-------------|
| 1 | major | The planned helper `contains(next, dt)` collides with the existing `contains([]int, int)` in `util.go`; Go has no overloading. | Renamed `isOccurrence`; the count helper is `countOccurrences`. |
| 2 | major | The n ≤ 0 guard sat inside `afterN`, after the wrapper had built the iterator; `Set.Iterator` pulls the rule's first occurrence while it is built, which can be a long scan. The same holds for `Count`'s refusal. | Both exported methods check before building an iterator (D-1, D-2, R-8); tests time the public calls on a set whose rule scans long for its first occurrence. |
| 3 | major | "A DATE EXDATE removes every occurrence on its date" overstates `Set.Iterator`, which matches each occurrence by its date in the location it is given in, so an equal instant written as an RDATE on another date survives. | Spec (US3 scenario 5, FR-005), plan D-3 and R-4 state the representation rule; the case is in the unit tests and the differential for all three methods. The iterator is unchanged. |
| 4 | major | Finiteness read the exported `OrigOptions`, which a caller can assign without rebuilding; `Count` could then walk an unbounded rule. | Decided from the iterator's own state: `r.count > 0 || r.until != r.dtstart.Add(1<<63-1)` (R-2; the default horizon carries a sub-second fraction an explicit UNTIL never has). No new field. |
| 5 | major | The count tests covered static cases only. | Construction paths and transitions added: `NewRRule` and parsed text, UTC/floating/DATE UNTIL, both COUNT+UNTIL orders, lenient COUNT 0 and negative, `Until` adding and removing a bound, `DTStart` after `Until`, direct `OrigOptions` assignment, the `empty` rule, a rule changed through a set's pointer. |
| 6 | minor | The positive control did not exercise `Count`'s comparison, and "every group" was undefined. | Groups are method × form plus zones; one mutant per method must fail its own groups, and a fourth must fail the refusal check. |
| 7 | minor | Benchmarks were not matched to the NFRs and did not measure NFR-002 against a drain. | Matched workloads defined (a hand loop appending to the same preallocation; a discarding drain at 100 and 10,000 occurrences), `-count=10` with benchstat; one walk is also shown by counting `Next` calls. |
| 8 | minor | The differential required unbounded compositions not to finish, which a sparse or `empty` rule violates. | The refusal is tested as an options policy, independent of runtime; one dense rule shows the avoided walk. |
