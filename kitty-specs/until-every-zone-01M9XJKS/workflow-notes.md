# Workflow notes

Unexpected spec-kitty behaviour seen during this mission, kept as evidence. The lead ruled
on 2026-12-15 that the exact command and its full output be kept here; the lead reports it to
Kent and handles the upstream side.

- **N1 (2026-12-15): pre-review regression gate saw no changed files.** Build
  `spec-kitty/spec-kitty@0f655dc`, `single_branch` topology, WP01 worked in the repository-root
  checkout on `kitty/mission-until-every-zone-01M9XJKS`. WP01's implementation commit `52e6974`
  changes `rrule.go`, `rrule_until_zone_test.go`, `CHANGELOG.md` and
  `docs/repro/15-until-every-zone/`, and `7e87217` updates the brief and the repro README.
  Moving WP01 to review:

  ```text
  $ SPEC_KITTY_NO_UPGRADE_CHECK=1 spec-kitty agent tasks move-task WP01 --to for_review \
      --mission until-every-zone-01M9XJKS --agent claude:claude-opus-5-5:implementer-ivan \
      --note "Implemented by Claude Opus 5.5 (claude-opus-5-5), 2026-12-15. Fix 52e6974, evidence 7e87217. All acceptance checks pass; see docs/issues/15-until-every-zone.md Verification."
  Branch: on 'kitty/mission-until-every-zone-01M9XJKS', mission targets
  'fix/until-every-zone'
  Pre-review regression gate: no_coverage — no changed files detected for this WP
  — skipping the gate cheaply
  Note: WP01 runs in the repository root checkout; commit your WP work yourself
  before moving to for_review (no auto-commit).
  ✓ Moved WP01 from in_progress to for_review
  ```

  Expected: the gate finds WP01's changed files and runs. The move succeeded and nothing was
  worked around. The gates the regression gate would cover (`go test ./...`, `-race`, `vet`,
  `gofmt`, Go 1.16.15, both fuzzers, the comparator and the differential) had already run by hand
  on `52e6974`; the brief's Verification section records the results.
