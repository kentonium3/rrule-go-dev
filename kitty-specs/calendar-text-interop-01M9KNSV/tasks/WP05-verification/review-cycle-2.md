---
affected_files: []
cycle_number: 2
mission_slug: calendar-text-interop-01M9KNSV
reproduction_command:
reviewed_at: '2026-12-12T05:15:36Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP05
---

# WP05 review 2 (reject)

- Reviewer: codex:gpt-6.1-sol (Codex CLI, read-only sandbox), 2026-12-12
- Implementer: claude-opus-5-5
- Range: 841804dbcec1..d7a264e

VERDICT: REJECT

1. **Major — `parser.go:64`, `str.go:195`: text is unfolded twice, merging separate logical lines.**

   Concrete input:

   ```text
   DTSTART:20260101T090000Z
   RRULE:FREQ=DAILY;

     COUNT=2
   ```

   `unfold` removes the second line break and one leading space, leaving `RRULE:FREQ=DAILY;\n COUNT=2`. Then `logicalLines` unfolds that newly exposed continuation again. Both `RRuleSet` and `ROption` consequently accept a DAILY rule with COUNT=2.

   A single RFC unfolding preserves the separation and rejects this input. `RRuleSetFromLines(strings.Split(input, "\n"), time.UTC)` also rejects it, so entry points disagree.

   **Suggested fix:** unfold exactly once, then trim and split the already-unfolded text without further unfolding. Preserve CRLF, LF and bare-CR support, and add regressions for adjacent line breaks followed by multiple spaces.