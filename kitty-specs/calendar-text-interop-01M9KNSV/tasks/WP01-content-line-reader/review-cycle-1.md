---
affected_files: []
cycle_number: 1
mission_slug: calendar-text-interop-01M9KNSV
reproduction_command:
reviewed_at: '2026-12-12T03:36:40Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP01
---

# WP01 review 1 — reviewer codex:gpt-6.1-sol (Codex CLI, read-only), 2026-12-12; implementer claude-opus-5-5

VERDICT: REJECT

1. **Major — str.go:530, str.go:621 — Standalone date helpers never unfold input.**  
   `StrToDtStart("TZID=America/New_\r\n York:20260101T090000", time.UTC)` passes the embedded break and space to `time.LoadLocation` and fails. `StrToDates` and `StrToDatesInLoc` have the same defect. These inputs work through set parsing. R-1, D-1 and T001 explicitly require folding through these helpers. Apply the logical-line reader at their public boundaries, preserving exactly-one-character unfolding, and add direct-helper tests for CRLF, LF and CR folds.

2. **Minor — str.go:623, str.go:533 — Unterminated-quote errors do not implement E-6.**  
   For `DTSTART;TZID="UTC:20260101T090000`, set parsing returns `DTSTART: DTSTART unterminated quoted parameter value`, rather than `DTSTART: unterminated quoted parameter value`. RDATE/EXDATE errors similarly lose the required property-specific format. Normalize wrapping at the property boundary and assert exact E-6 text; the new tests currently check only that an error exists. Preserving unsupported-VALUE error text is a defensible compatibility deviation, but E-6 was not among the recorded deviations.

3. **Minor — str.go:1052 — Element normalization silently removes empty logical lines.**  
   `RRuleSetFromLines([]string{"RRULE:FREQ=DAILY;COUNT=1\n\n", "RDATE:20260105T090000Z"}, time.UTC)` succeeds because `TrimRight` removes both line endings, swallowing the blank line between properties. R-2/T002 require empty logical lines to remain errors. Remove only the permitted final terminator per element and preserve additional blank lines for validation.

The helper-based representation, selective upper-casing, and intentional `TestUnchangedPaths` update are sound deviations.

Findings were verified by source inspection. Test execution was blocked because the read-only sandbox prevents Go from creating its build directory.