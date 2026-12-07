---
affected_files: []
cycle_number: 1
mission_slug: dst-gap-erratum-4271-01M97QDR
reproduction_command:
reviewed_at: '2026-12-07T09:27:57Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer
wp_id: WP01
---

# WP01 review cycle 1: Codex final answer

Reviewer: Codex CLI, model gpt-6.1-sol, read-only sandbox, 2026-12-07. Commit under review: 8c3d7626f4112b930d11009d766e644b6670dfef.
Only the final answer is kept. The tool log is omitted because it includes the contents of local, private
configuration files that the reviewer read at startup; it holds no review reasoning that the final answer lacks.

VERDICT: REJECT

1. **Blocking — `kitty-specs/dst-gap-erratum-4271-01M97QDR/reviews/post-plan-review-3-codex-output.txt:3`.** This committed file contains absolute home-directory paths in seven Markdown links. That violates the public-repository rule and WP01’s explicit rejection criterion. Replace them with repository-relative links.

2. **Should-fix — `docs/repro/08-dst-gap/main.go:264`.** The COUNT exception accepts arbitrary trailing data loss whenever the baseline span contains a gap. For existing fixture `gap-ny-daily-0230-count`, retain only the first occurrence while preserving String/Error/Exhausted: all nine missing baseline occurrences are accepted despite **zero added gap instances**. Expected: ten occurrences, including March 14’s shifted instance. Validate the actual causal relationship and add this sensitivity mutation.

3. **Should-fix — `docs/repro/08-dst-gap/main.go:239`.** BYSETPOS exceptions accept unrelated changes merely because the calendar period contains a gap. In existing fixture `gap-ny-yearly-bysetpos`, change the final `2029-03-14T06:30:00Z` to `06:31:00Z`. Both addition and removal are excused by the YEARLY-period checks, although March 14 is ordinary and the rule specifies `BYMINUTE=30`. Expected: reject that mutation. Existing sensitivity checks do not exercise these permissive branches. Findings 2–3 undermine golden acceptance evidence; they do not demonstrate a library regression.

4. **Nit — `rrule_dst_oracle_test.go:206`.** Negative Unix remainders truncate pre-1970 subdaily periods forward. UTC DTSTART `19600101T013000` with `FREQ=HOURLY;BYMINUTE=45;COUNT=2` makes the oracle begin at 02:45 instead of the expected 01:45, 02:45. Floor correctly or explicitly reject unsupported dates. Current fixtures use later dates, so this does not invalidate their comparisons.

5. **Nit — `docs/timezones.md:46`.** “Releases before v1.10.0 skipped generated gap times” incorrectly includes v1.8.3, whose normalization behavior the mission brief documents. Say “v1.9.0 skipped generated gap times.”

Checks performed and found clean by source inspection: D-1–D-4 resolution, pending-buffer exits and frontier construction, BYSETPOS merging/deduplication and buffer ownership, covered oracle expansion and 15-hour stopping margin, T007 expectations, exported API preservation, Go 1.16 compatibility of non-ignored files, unchanged dependencies, and consumer-facing CHANGELOG wording linking public issue #14. `gofmt -l .` produced no output.

I reviewed the recorded red/green, fuzz, race, compatibility and benchmark evidence. Fresh Go tests, vet and changelog validation could not execute because the sandbox forbids creating `/tmp/go-build…`. No files were changed.
