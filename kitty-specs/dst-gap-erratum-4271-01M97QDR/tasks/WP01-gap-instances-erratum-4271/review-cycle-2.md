---
affected_files: []
cycle_number: 2
mission_slug: dst-gap-erratum-4271-01M97QDR
reproduction_command:
reviewed_at: '2026-12-07T15:33:04Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer
wp_id: WP01
---

# WP01 review cycle 2: Codex final answer

Reviewer: Codex CLI, model gpt-6.1-sol, read-only sandbox, 2026-12-07. Commit under review: ea409fe.
Only the final answer is kept (the raw log was lost when the machine lost power; this text is the
reviewer's final answer as delivered).

VERDICT: REJECT

1. **Should-fix — `docs/repro/08-dst-gap/main.go:271`.** A timestamp inside the gap-resolution window is accepted without checking whether the rule generates it. In `gap-ny-daily-0230-count`, change only `2027-03-14T07:30:00Z` to `07:31:00Z`, preserving all other fields. The comparator accepts it, despite DTSTART fixing the minute at 30. This row has no BYSETPOS. Expected: reject the wrong-minute result.

2. **Should-fix — `docs/repro/08-dst-gap/main.go:281`.** Sharing a gap instance’s period still does not establish a BYSETPOS consequence. In `gap-ny-yearly-bysetpos`, insert `2027-03-13T07:31:00Z` into the correct current row, keeping it sorted and preserving String/Error/Exhausted. It is accepted because 2027 contains an added gap instance. Expected: reject this timestamp, which violates `BYMINUTE=30` and the selection rank.

3. **Should-fix — `docs/repro/08-dst-gap/main.go:311`.** Suffix accounting reuses gap additions already responsible for BYSETPOS replacements. In `gap-ny-yearly-bysetpos`, delete the final `2029-03-14T06:30:00Z` from the correct current row. The comparator accepts three results for COUNT=4: the added 2027 gap instance excuses both the legitimate 2027 replacement and this unrelated trailing loss. Conversely, restoring the baseline’s final occurrence in `gap-ny-daily-0230-count` accepts eleven results for COUNT=10. Expected: enforce the actual balance of replacements, additions and trailing losses.

4. **Should-fix — `docs/repro/08-dst-gap/main.go:169`.** `gapExdates` credits exclusions without proving they removed generated instances. Concrete synthetic fixture: New York DTSTART `20270310T090000`, `FREQ=DAILY;COUNT=8`, and `EXDATE;TZID=America/New_York:20270314T033000`. Neither implementation generates that excluded time, yet dropping the final March 17 occurrence is accepted because the EXDATE supplies one suffix credit. Expected: grant credit only for an applicable, uniquely counted gap instance.

Checks performed and found clean:

- All five **original counterexamples** are addressed: paths removed from the reviewed file; original truncation and 2029-minute mutations rejected; pre-1970 flooring corrected with a regression case; release wording corrected. Findings 1–4 above concern remaining comparator gaps.
- Inspected WEEKLY/WKST and sub-daily key construction, gap-length calculation, pre-gap offset keying, and parsing of the actual EXDATE fixture.
- Reviewed `5872776`; confirmed `rrule.go` and `civil_time.go` remain unchanged since `a45c01f`. No additional library blocker identified.
- No additional private material found in the mission scan.
- `gofmt -l .` and whitespace checking of `5872776` passed; working tree remained clean at the requested commit.

Counterexamples were checked by source tracing and an in-memory Python reproduction of the relevant branches. Fresh Go tests and the golden driver were not run because they require filesystem writes. No files were changed.
