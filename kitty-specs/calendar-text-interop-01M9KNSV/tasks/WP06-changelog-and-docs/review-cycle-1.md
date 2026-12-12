---
affected_files: []
cycle_number: 1
mission_slug: calendar-text-interop-01M9KNSV
reproduction_command:
reviewed_at: '2026-12-12T05:30:21Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP06
---

# WP06 review 1 (reject)

- Reviewer: codex:gpt-6.1-sol (Codex CLI, read-only sandbox), 2026-12-12
- Implementer: claude-opus-5-5
- Range: 689ea854de13..354b2d9

VERDICT: REJECT

1. **Major — MIGRATION.md:24:** The advice “To keep the old results … remove the time parts” changes results. Previously, DATE DTSTART plus `FREQ=DAILY;BYHOUR=9` produced 09:00; removing BYHOUR produces midnight. Moving selectors into DTSTART also loses multiple selected times. **Fix:** recommend converting DTSTART to DATE-TIME while retaining the BY* selectors, and converting DATE UNTIL where necessary. Include a concrete preserving example.

2. **Minor — MIGRATION.md:18:** Ignoring BYHOUR/BYMINUTE/BYSECOND does not imply every occurrence falls at midnight. `TestRFCDateStartIgnoresTimeParts` explicitly expects HOURLY, MINUTELY and SECONDLY occurrences after midnight. **Fix:** say the rule evaluates as if those selectors were absent; restrict the midnight statement to the DAILY example.

3. **Minor — CHANGELOG.md:40; docs/limitations.md:12:** “A rule whose BYSECOND list is only 60 has no occurrences” omits the DATE-DTSTART exception. Construction discards DATE-start time selectors before handling leap seconds; the regression test verifies that DATE DTSTART plus `FREQ=DAILY;COUNT=2;BYSECOND=60` produces two occurrences. **Fix:** qualify both claims: with DATE DTSTART, BYSECOND is ignored entirely.

4. **Minor — docs/limitations.md:71:** The round-trip guarantee includes programmatically constructed sets, exceeding the verified scope. A programmatic WEEKLY rule with BYMONTHDAY can have DTSTART and nonempty output yet fail strict reparsing, as the preceding limitations acknowledge. **Fix:** begin “For a set successfully read by a Parser…” and retain the remaining conditions.