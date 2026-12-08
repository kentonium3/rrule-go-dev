# WP01 review 2 (re-review)

- Implementer: `claude-opus-5-5` (implementer-ivan), fix commit `d52d214`.
- Reviewer: Codex (`gpt-6.1-sol`), read-only, different vendor, 2026-12-07.
- Final answer unedited; dispositions at the end.

---

VERDICT: REJECT

1. **Minor — `kitty-specs/crashes-and-races-01M99E0V/status.json:39` and `status.events.jsonl:20`: new absolute home-directory path.** Commit `d52d214` adds a machine-specific `review_result.feedback_path` to both public workflow records, violating the repository’s explicit public-hygiene rule. **Fix:** use the supported workflow/export mechanism to emit a repository-relative path or portable reference; preserve authoritative workflow history.

Checks found clean:

- All five review-1 findings are correctly addressed.
- The changelog removes the general year-2000 equivalence promise.
- `ctl-y1-monthly` starts one second after Go’s zero instant, avoiding the 09 driver’s DTSTART substitution.
- The sensitivity mutation changes `y0-daily`’s second occurrence from January 2 to January 3. That row is unlisted and otherwise passes; README and regenerated output agree.
- `TestEmitZeroInstantOnce` uses fields and methods present in v1.11.0. HOURLY construction avoids the year-0 initialization panic; the old sentinel accepts both emissions, producing exactly the recorded `total=2`, `remaining=2`, `count=3`. The README now qualifies the public UTC claim.
- Ignored zero UNTIL correctly falls back to DTSTART plus the maximum duration.
- Gate and golden evidence are internally consistent; retained fuzz evidence is explicitly identified. No production code changed.
- `git diff --check` passes. No other private material was found in the fix diff.

Tests were not independently executed because this review prohibits filesystem writes. No files were changed.
---

## Dispositions (2026-12-08)

All five review-1 findings are confirmed fixed. No finding concerns WP01's code, tests, harness or documentation.

Finding 1 is real. It is spec-kitty workflow output from the review-1 rejection event (`8c1d42f`), not from `d52d214`. `move-task --to planned --review-feedback-file` wrote `review_result.feedback_path` as an absolute local path into `status.events.jsonl` and `status.json`; this is spec-kitty/spec-kitty#7907 (open, with a recurrence on this build already reported). Kent Gale decided on 2026-12-08 (decision D7, option a): WP01 is approved on this review, and a one-off scrub of the path to its repository-relative form is authorized for this mission. The scrub runs after the last status event and before the dev PR, as in the two earlier missions.
