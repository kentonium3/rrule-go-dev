---
affected_files: []
cycle_number: 1
mission_slug: between-near-window-01MA5EM3
reproduction_command:
reviewed_at: '2026-12-18T23:05:52Z'
reviewer_agent: codex
wp_id: WP01
---

# WP01 review, round 1: REJECT (Codex, 2026-12-18; implementer Claude Opus 5.5)

1. Major: on GOARCH=386, positioning bypasses the full walk's early exhaustion. `daysRemaining()` converts the day count to MAXYEAR to a 32-bit int, which overflows for a DTSTART year before about -5,869,000, so the full walk stops after DTSTART. Positioning (int64) does not, so `Contains`/`After` gain occurrences. Example: DAILY from -6000000-01-01 UTC, UNTIL +9 days, x = +2 days: Contains true vs false. Fix: a fallback guard inside the full iterator's arithmetic limits, plus a 386 regression.

No other defect found in zone-window coverage, the zero-end rule, period alignment or carried state. Generation code unchanged, hooks inert, no exported identifier, build-tag split Go 1.16-compatible.
