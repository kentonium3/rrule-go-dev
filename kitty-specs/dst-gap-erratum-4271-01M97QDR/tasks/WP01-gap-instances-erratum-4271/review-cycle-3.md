---
affected_files: []
cycle_number: 3
mission_slug: dst-gap-erratum-4271-01M97QDR
reproduction_command:
reviewed_at: '2026-12-07T15:38:09Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer
wp_id: WP01
---

# WP01 review cycle 3: Codex final answer

Reviewer: Codex CLI, model gpt-6.1-sol, read-only sandbox, 2026-12-07. Commit under review: bfa1d28.
Only the final answer is kept; the tool log includes contents of local, private configuration files.

VERDICT: REJECT

1. **Should-fix — `docs/repro/08-dst-gap/main.go:376`.** Reusing `-work` can silently reuse stale oracle verdicts. After a successful run, introduce a test compilation error and a wrong-minute gap result that the old heuristics accept. The driver still builds, but `go test` fails before rewriting `oracle-verdicts-N.json`. Its error is ignored; the previous verdicts have matching IDs/counts and can approve the incorrect row. Previous sensitivity verdicts can also make all ten checks appear detected. **Expected:** require successful oracle execution and fresh verdict output; subprocess failure must fail the comparison.

2. **Nit — `rrule_dst_oracle_test.go:484`.** Fixture semantics do not always match the driver. For `location-iana-until0-set`, the driver interprets floating DTSTART in New York, while `oracleFromString` parses it in UTC. Injecting an explicit DTSTART for bare fragments also changes their UNTIL validation and can differ from the driver’s programmatic gap-start normalization. Separately, line 453 defaults unqualified EXDATEs to UTC instead of the set’s effective location. **Expected:** preserve the driver’s defaults or explicitly reject unsupported combinations. These mismatches do not affect the 65 changed rows documented here.

3. **Nit — `docs/repro/08-dst-gap/main.go:578`.** The new EXDATE sensitivity fixture has `expect_change=false`. Dropping its last occurrence therefore fails the direct `expect_change` check even without the oracle fix. **Expected:** also demonstrate rejection with that guard disabled, or assert that the oracle itself rejects the doctored row. The underlying cycle-2 finding is resolved by exact expansion checking; this sensitivity check does not isolate that protection.

Checks performed and found clean:

- **Cycle-2 findings 1–4:** exact oracle comparison rejects the wrong-minute gap instance, inserted BYSETPOS value, both COUNT/suffix mutations, and the unjustified EXDATE loss. The first three findings’ sensitivity mutations exercise the relevant oracle protection.
- **Sampling:** `17+len(excluded)` is sufficient because exclusions are distinct instants applied after COUNT. Exhaustion matches the driver: exactly 16 returned values means `exhausted=false`, without probing a seventeenth.
- **Coverage:** every occurrence-changing row, including `corpus-forms`, enters oracle selection. Exhaustion-only changes fail the direct comparison. Unsupported rows retain a failure verdict. All 996 fixture IDs are unique; verdict-count checking covers ordinary missing/duplicate output, though not stale output.
- **Independence:** parsing, `civilFromTime`, and `parsedStart` are shared dependencies, so this is not an independent parser check. Candidate resolution, expansion, ordering and ranking are independent. That distinction does not undermine the four resolved counterexamples; handwritten expectations also anchor the relevant DST behavior.
- No new blocking library issue found in the full WP01 diff. `rrule.go` and `civil_time.go` are unchanged since `a45c01f`.
- No additional private material found beyond the disclosed feedback paths and previously reported historical paths.
- Formatting and non-mission whitespace checks passed; working tree remained clean at `bfa1d28`.

Review used source tracing and read-only inspection. Fresh Go tests and the golden driver were not run because they write files.
