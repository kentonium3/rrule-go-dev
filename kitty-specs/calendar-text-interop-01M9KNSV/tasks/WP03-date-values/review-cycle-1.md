---
affected_files: []
cycle_number: 1
mission_slug: calendar-text-interop-01M9KNSV
reproduction_command:
reviewed_at: '2026-12-12T04:05:27Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP03
---

# WP03 review 1 — reviewer codex:gpt-6.1-sol (Codex CLI, read-only), 2026-12-12; implementer claude-opus-5-5

VERDICT: REJECT

1. **Major — rruleset.go:64–65: Resolver metadata converts UTC values into local times on output.**

   With the existing resolver mapping `Eastern Standard Time` to `America/New_York`, parse:

   ```text
   DTSTART:20260101T090000Z
   RDATE;TZID=Eastern Standard Time:20260102T090000Z
   ```

   The RDATE is stored as **09:00 UTC**, but `String()` emits:

   ```text
   RDATE;TZID=Eastern Standard Time:20260102T090000
   ```

   Reparse produces **14:00 UTC**. The same defect affects EXDATE and can restore an excluded occurrence after round trip. Both parser modes accept this input; its nonconforming TZID does not remove it from R-10a’s accepted-input promise.

   **Suggested fix:** Gate resolver-local output on the parsed form. UTC-form values must retain UTC output. Add RDATE and EXDATE round-trip regressions with resolver TZID plus a `Z` value.

2. **Major — rruleset.go:263–267: An excluded candidate suppresses a duplicate whose own civil date is allowed.**

   ```text
   DTSTART:20260102T010000Z
   RRULE:FREQ=DAILY;COUNT=1
   RDATE;TZID=America/New_York:20260101T200000
   EXDATE;VALUE=DATE:20260101
   ```

   The RDATE and RRULE produce the same instant. The RDATE enters `rlist` first, is excluded because its New York date is January 1, and sets `lastdt`. The RRULE’s January 2 UTC occurrence is then discarded as a duplicate without receiving its own civil-date check. Consequently, the set returns nothing instead of the allowed RRULE occurrence under D25(b).

   This makes exclusion depend on which location represents an equal instant first. Two equivalent RDATEs in opposite input orders can likewise change whether that instant survives. The RFC defines a recurrence set with duplicate instances ignored; input ordering should not determine membership. [RFC 5545 §3.8.5.1](https://www.rfc-editor.org/rfc/rfc5545.html#section-3.8.5.1)

   **Suggested fix:** Apply the civil-date predicate before recording a candidate as consumed for deduplication, preserving exact-instant exclusions. Add cross-location duplicate tests, including `Between`, `Before`, and `After`.

3. **Major — rruleset.go:68: Floating values inheriting a resolver zone can emit an unresolvable TZID.**

   Use a resolver accepting only `Custom:East` and returning `time.FixedZone("InternalEast", -5*3600)`:

   ```text
   DTSTART;TZID="Custom:East":20260101T090000
   RDATE:20260102T090000
   ```

   The floating RDATE inherits the resolved DTSTART location, but has no explicit resolver-name metadata. The fallback emits:

   ```text
   RDATE;TZID=InternalEast:20260102T090000
   ```

   Reparse with the same parser fails: neither Go nor this resolver recognizes `InternalEast`. An EXDATE without TZID has the same problem. This violates FR-011 within R-10a’s scope. Existing tests conceal it by returning Go-loadable locations.

   **Suggested fix:** Preserve the inherited resolver alias for output, or preserve floating spelling for these resolver-dependent values. Reconcile that exception with the output table’s legacy-floating row, and add a resolver regression whose returned location name differs from its accepted alias.