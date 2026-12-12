---
affected_files: []
cycle_number: 1
mission_slug: calendar-text-interop-01M9KNSV
reproduction_command:
reviewed_at: '2026-12-12T04:48:45Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP05
---

# WP05 review 1 (reject)

- Reviewer: codex:gpt-6.1-sol (Codex CLI, read-only sandbox), 2026-12-12
- Implementer: claude-opus-5-5
- Range: 841804dbcec1..705d0d6

VERDICT: REJECT

1. **Major — `docs/repro/12-calendar-text-interop/samples/main.go:169`: error classes can leak private sample text.**  
   For `DTSTART;TZID=PrivateProjectName:20260101T090000`, parsing returns `DTSTART: unknown time zone PrivateProjectName`. `class()` leaves the private TZID unchanged, and `report()` prints it. Unknown RRULE property errors can similarly retain unquoted names. Replace error-text sanitization with a fixed allowlist of class labels and a constant fallback; never print unmatched error text.

2. **Major — `str_roundtrip_test.go:36`: custom location fixtures silently use the wrong location.**  
   `LocationKind` lacks `json:"location_kind"`, so it remains empty. For existing row `location-fixed-until0-set` (`DTSTART:20260307T090000\nRRULE:FREQ=DAILY;COUNT=3`, fixed `America/New_York`, offset −18000), the test loads IANA New York instead. Its March 8 occurrence becomes 13:00Z instead of the fixture’s 14:00Z. Both parses use that substituted context, so the test passes without checking the required fixture. Add the JSON tag, fail on location-construction errors, and assert coverage of fixed and TZif contexts.

3. **Major — `docs/repro/12-calendar-text-interop/README.md:73`: the benchmark procedure omits existing lenient cases.**  
   Removing every `candidate-only` line also removes the lenient mode, although v1.11.1 supports `Parser{Lenient:true}`. Consequently, an existing case such as `BenchmarkParse/simple/lenient` with `FREQ=DAILY;COUNT=10` has no baseline measurement. The evidence explicitly labels these cases candidate-only, leaving NFR-002 unverified for four existing benchmarks. Retain lenient mode in both binaries, remove only newly introduced input cases from the baseline, and rerun the interleaved comparison.
## Added by the implementer (found while drafting WP06, same round)

4. Data-model E-2 was never implemented: a VALUE other than DATE or DATE-TIME keeps v1.11.1's texts (`DTSTART: DTSTART unsupported parameter: VALUE=PERIOD`, `strToDates failed: bad dates param: unsupported: VALUE=PERIOD`) instead of `<PROP>: unsupported VALUE=<value>`, and the WP05 corpus treated those rows as unchanged controls. Implement E-2 and list the rows as overrides.
5. The exported Parser doc cites an internal decision ID and says Lenient evaluates exactly as v1.10.0, which the three named exceptions make untrue; StrToDates' doc says DATE is unsupported.
