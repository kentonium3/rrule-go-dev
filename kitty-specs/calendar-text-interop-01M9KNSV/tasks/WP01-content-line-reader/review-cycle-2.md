---
affected_files: []
cycle_number: 2
mission_slug: calendar-text-interop-01M9KNSV
reproduction_command:
reviewed_at: '2026-12-12T03:47:28Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP01
---

# WP01 review 2 — reviewer codex:gpt-6.1-sol (Codex CLI, read-only), 2026-12-12; implementer claude-opus-5-5

VERDICT: REJECT

1. **Major — str.go:471 — Case normalization narrows acceptance of ignored EXRULEs.**  
   In both modes, v1.11.1 accepts:
   ```text
   DTSTART:20260101T090000Z
   RRULE:FREQ=DAILY;COUNT=2
   EXRULE:dtstart=20260102T090000Z
   ```
   Previously, the lowercase EXRULE part was ignored. Upper-casing its key now includes it in the consistency check, producing `EXRULE: DTSTART conflicts with shared DTSTART`. This violates the accepted-input compatibility requirement and is outside the named exceptions. Preserve the legacy EXRULE validation scope, or explicitly resolve and document this compatibility exception. Add regression tests through both set entry points and modes.

2. **Minor — str.go:1077 — Plain slice input always gains an allocation.**  
   `elementLines` allocates and copies a new slice even for ordinary input such as `[]string{"DTSTART:20260101T090000Z", "RRULE:FREQ=DAILY;COUNT=2"}`. Previously, that slice went directly to the parser. This misses T006/R-11’s allocation requirement. Return the original slice when normalization is unnecessary; allocate lazily when an element requires splitting, unfolding, or terminator removal.

Source inspection confirms all three round-one fixes. Tests and probes could not run: Go’s temporary-directory creation and `mktemp` both failed because `/tmp` is read-only.