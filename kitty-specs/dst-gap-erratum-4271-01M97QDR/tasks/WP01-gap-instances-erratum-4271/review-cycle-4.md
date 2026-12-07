---
affected_files: []
cycle_number: 4
mission_slug: dst-gap-erratum-4271-01M97QDR
reproduction_command:
reviewed_at: '2026-12-07T15:41:53Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer
wp_id: WP01
---

# WP01 review cycle 4: Codex final answer

Reviewer: Codex CLI, model gpt-6.1-sol, read-only sandbox, 2026-12-07. Commit under review: d5b860f.
Only the final answer is kept; the tool log includes contents of local, private configuration files.

VERDICT: REJECT

1. **Should-fix — `rrule_dst_oracle_test.go:463–479`: unqualified EXDATE still uses the wrong default location.** Take `gap-set-ny-exdate-shifted` and replace its exclusion with `EXDATE:20270314T033000`, leaving `location` unset. The driver inherits New York from DTSTART (`str.go:389,427`), excluding `07:30Z`. The oracle defaults to UTC, excluding `03:30Z` instead. It expects eight occurrences instead of seven and can approve a doctored result retaining the excluded gap instant. **Expected:** derive the exclusion’s default location from the set’s parsed DTSTART, including when it overrides the fixture location, or explicitly reject this combination. Add an oracle-isolated sensitivity check. This leaves cycle-3 finding 2 partially unresolved; the existing 65 changed rows are unaffected.

Checks performed and found clean:

- Stale-verdict protection removes previous output, requires successful oracle execution, and requires fresh readable verdicts.
- Floating DTSTART parsing and fragment start handling now mirror the driver.
- All five oracle-protection sensitivity checks explicitly require rejection by the oracle itself.
- The extracted `oracleFromOption` construction body is unchanged; existing tests and `FuzzIterateZoned` retain their previous oracle behavior.
- Reviewed the full non-mission diff, termination paths, pending/frontier logic, BYSETPOS merging, test audit and recorded gate evidence. No additional library defect found. Library code is unchanged since `a45c01f`.
- All 996 fixture IDs are unique. Formatting and non-mission whitespace checks passed.
- No additional private material found beyond the disclosed feedback paths and previously reported historical paths. Their publication disposition remains outstanding.
- HEAD matches `d5b860f64cb9dddbbf2aa34b36d558f1dd8d0a6f`; working tree remains clean.

Review used source tracing and an in-memory timezone calculation. Fresh Go tests and the golden driver were not run because they create files.
