---
affected_files: []
cycle_number: 2
mission_slug: between-near-window-01MA5EM3
reproduction_command:
reviewed_at: '2026-12-18T23:24:50Z'
reviewer_agent: codex
wp_id: WP02
---

# WP02 review, round 2: REJECT (Codex, 2026-12-18)

1. P2: docs/limitations.md says the transition scan "is small next to generating the occurrences"; unsupported (a sparse rule can scan decades of transitions for few candidates). Remove the clause.
2. P3: docs/design.md lists "T is after year 9999" as a fallback; out of the supported 0-9999 scope. Remove it.

Round 1 points closed; the shared-Resolver test is sound. No code defect.
