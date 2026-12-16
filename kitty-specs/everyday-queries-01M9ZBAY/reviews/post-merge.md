# Post-merge review: everyday-queries

**Date**: 2026-12-16. **Reviewer**: Codex CLI 0.171.0, model gpt-6.1-sol, read-only sandbox, run
through the personal Codex home, without the review profile. A different vendor from the
implementer (Claude Opus 5.5, claude-opus-5-5).
**Scope**: the whole mission diff, `main..feat/everyday-queries` after consolidation
(`c667963`), covering code, tests, the differential, the CHANGELOG, the brief and the planning
artifacts.

Codex verified by source inspection:
- The library diff adds code only.
- `Set.Count` counts RDATEs beyond the rule's COUNT, and checks the RRULE attached at call time.
- The change adds no shared mutable state, so concurrent queries inherit the iterator's safety.
- `AfterN` with n ≤ 0 returns before building an iterator.
- `Contains` rejects sub-second times by exact equality, and is false for the zero time when
  the iterator is exhausted.
- The DATE EXDATE wording matches the iterator's representation rule.
- No private material appears in the added files, and `git diff --check` passes.

It found no defect in the code. Planned `IteratorContext` (M1) should coexist with these
wrappers; `Count`'s doc can name it once both are merged.

| # | Severity | Finding | Disposition |
|---|----------|---------|-------------|
| 1 | minor | The CHANGELOG said any schedule without COUNT or UNTIL returns `ErrUnbounded`. A set without an RRULE is counted. | Fixed: the entry names a rule, or a set's RRULE, with neither, and says a set without an RRULE is always counted. |
| 2 | minor | spec.md (Edge Cases) and the WP01 prompt still promised membership at both instants of a DST fold. | Dated corrections added: a repeated wall time occurs once, at its earlier instant (RFC 5545 section 3.3.5). The test queries both instants and matches `All()`. |
| 3 | minor | spec.md still said a BYSECOND=60-only rule counts 0 unconditionally (analysis finding I1). | Dated correction added: 0 with COUNT or UNTIL, `ErrUnbounded` without, as plan D-2 and the signed-off API say. |
| 4 | nit | plan.md kept the 50 ms limit, the old helper names and the benchmark location; the WP02 prompt kept the two driver directories. | Dated "superseded" notes added beside each. |

Verdict: **APPROVE**, with the fixes above.

Gates rerun on `feat/everyday-queries` after the fixes are recorded in the brief's Verification
section and the pull request.
