---
affected_files: []
cycle_number: 2
mission_slug: parser-conformance-01M98RHP
reproduction_command:
reviewed_at: '2026-12-07T20:34:00Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer
wp_id: WP01
---

# WP01 review 2 (re-review after WP02 verification)

- Reviewer: Codex (`gpt-6.1-sol`), read-only, different vendor from implementer `claude-opus-5-5`, 2026-12-07.
- Prompted with WP02 comparator and benchmark output; final answer unedited.

---

VERDICT: REJECT

1. **[P2] Preserve existing BYSECOND error text — str.go:325, rrule.go:302.** Default parsing calls `validateRanges(result, 60)`, whose error formatter at `rrule.go:318` uses that upper bound. Consequently, both `-1` and `61` produce “between 0 and 60” before construction. Lenient RRule parsing skips this check and reaches `NewRRule` → `validateBounds` → `validateRanges(arg, 59)`. Set parsing wraps whichever cause it receives at `str.go:423` or `str.go:427`, explaining both comparator failures.

   This is a WP01 contract violation: parser-api.md requires the same range messages, R-6 preserves existing messages, and R-8 requires unchanged rejected-row errors except the specified set wrapper. The leap-second exception permits **accepting 60 in options parsing**; it does not authorize changing existing errors. **Required change:** separate the acceptance bound from the compatibility diagnostic, preserve “between 0 and 59” for these failures, and retain options acceptance of `60`. Add focused regression coverage.

2. **[P2] Reduce parsing overhead to satisfy NFR-003 — str.go:243, str.go:325, str.go:647, str.go:727.** Default RRule/set parsing validates ranges in `strToROption`, then repeats validation through `NewRRule` (`rrule.go:143,290`). The bounds table and nested slices at `rrule.go:296` are rebuilt for each call; that structure existed previously, but default parsing now invokes it twice. Additional costs include growing `parts` for every rule part (`str.go:253`), even in lenient mode; building the conformance map; and splitting BY lists again for grammar checks (`str.go:727,737`).

   These are WP01 implementation costs against an explicit performance requirement, rather than grounds to weaken the planning documents. **Required change:** reduce redundant validation and temporary allocations while preserving check order, diagnostics, leap-second handling and constructor validation; then demonstrate ≤10% regression with interleaved v1.10.0 benchmarks. The supplied excerpt contains candidate timings only, so it does not independently establish the exact baseline regression percentage.
