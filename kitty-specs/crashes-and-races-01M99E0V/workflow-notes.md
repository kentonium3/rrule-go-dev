# Workflow notes

Manual steps outside the spec-kitty commands, each decided by Kent Gale.

- **D7 (2026-12-08): absolute review-feedback paths.** Recording WP01's review-1 rejection made
  spec-kitty write `review_result.feedback_path` as an absolute local path into
  `status.events.jsonl` and `status.json` (spec-kitty/spec-kitty#7907). WP01 was approved on
  review 2, and a one-off rewrite to repository-relative paths was authorized. It was done after
  consolidation: three events changed, only in that field; `status materialize` regenerated
  `status.json`, then `status validate` passed and `status doctor` reported the mission healthy.
- **D8 (2026-12-08): consolidation refusal.** `spec-kitty consolidate` refused with
  `LANE_MOVED_AFTER_APPROVAL`: commit `3f03b34` (charter scope and the issue brief
  `docs/issues/10-crashes-and-races.md`) was made on the mission branch during planning, before
  any work package's review window. The guard works as designed (the brief is not mission
  bookkeeping), so nothing was filed upstream. The local target branch `fix/crashes-and-races` was
  fast-forwarded to `3f03b34`; no history was rewritten. A consolidate dry run in a throwaway clone
  refused without the fast-forward and passed with it. Lesson: in a `single_branch` mission, land
  files outside `kitty-specs/` (such as an issue brief) on the target before the work packages
  start.
