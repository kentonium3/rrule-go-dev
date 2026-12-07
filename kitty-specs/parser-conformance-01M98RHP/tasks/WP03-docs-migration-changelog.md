---
work_package_id: WP03
title: Consumer docs, migration guide and changelog
dependencies: [WP01]
requirement_refs:
- C-006
planning_base_branch: fix/parser-conformance
merge_target_branch: fix/parser-conformance
branch_strategy: Planning artifacts for this mission were generated on fix/parser-conformance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/parser-conformance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-parser-conformance-01M98RHP
base_commit: 1c721b5f830cc0c41fec9ac7aff4391b6bef314f
created_at: '2026-12-07T20:12:45.289679+00:00'
subtasks:
- T016
- T017
- T018
- T019
phase: Phase 2 - Verification and docs
history:
- at: '2026-12-07T18:10:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: CHANGELOG.md
create_intent:
- example_parser_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- CHANGELOG.md
- MIGRATION.md
- docs/usage.md
- docs/limitations.md
- example_parser_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP03 – Consumer docs, migration guide and changelog

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order: `AGENTS.md`, `.kittify/charter/charter.md`, this mission's `spec.md`,
`plan.md`, `research.md`, `data-model.md`, `contracts/parser-api.md`, `quickstart.md`,
`reviews/post-plan-review-{1,2,3,4}.md`, and WP01's prompt and merged code (this WP depends on it).

---

## ⚠️ IMPORTANT: Review Feedback

- **Has review feedback?** Check the `review_ref` field in the event log
  (`spec-kitty agent tasks status`).
- **Address all feedback** before the work is complete; feedback items are the TODO list.
- **Report progress** with `spec-kitty agent tasks add-history WP03 --note "..."`.

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status
event log.]*

---

## Objectives & Success Criteria

- C-006: `CHANGELOG.md` (Unreleased, for v1.11.0) lists every newly rejected form and names
  `Parser{Lenient: true}` as the migration path; `go run ./tools/changelog check` passes.
- Consumers can migrate stored rules from the docs alone: the fallback pattern compiles and runs as
  an example test.
- Known limits stated: code-built options are not validated; `NewRRule` rejects `BYSECOND=60`.

## Context & Constraints

- Follow `docs/runbooks/changelog-flow.md`: consumer-focused entries, public issue links
  (`kentonium3/rrule-go#15`, `#25` written as full links), no private mission IDs or evidence.
- Messages and forms come from `data-model.md`; do not paraphrase the rules differently.

## Branch Strategy

- Planning branch: `fix/parser-conformance`; final merge target: `fix/parser-conformance`.
- Execution worktrees are allocated per computed lane from `lanes.json`; the claim waits until
  WP01 is approved. Implement with
  `spec-kitty agent action implement WP03 --agent claude --mission parser-conformance-01M98RHP`.
- Commits: Conventional Commits ending with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`;
  scoped `git add`; no closing keywords; no private material or absolute home paths (public repo).

## Subtasks & Detailed Guidance

### Subtask T016 – Changelog [P]

- Under Unreleased: **Changed (breaking for non-conforming input)**: default parsing rejects rule
  text RFC 5545 §3.3.10 forbids; list each form (checks 0–10) with a short example; errors wrap
  `ErrNonConformingRule`. **Added**: `Parser`, `Parser{Lenient: true}`, `ErrNonConformingRule`.
  **Fixed**: rule-set parsing reports the failing RRULE line and its cause (#25) instead of
  `NewRRule failed: <nil>`; the options-returning functions now apply value ranges (BYMONTH=13 is
  rejected at parse time). Note that error text for RRULE lines in sets changed.
- Run `go run ./tools/changelog check`.

### Subtask T017 – `MIGRATION.md` [P]

- A v1.11.0 section: who is affected (applications storing rule text), the fallback pattern from
  `quickstart.md`, how to find stored rules that need migration (`errors.Is`), that lenient parsing
  can still fail for other faults, and that callers of the options-returning functions should fall
  back on any error (range errors there do not wrap the sentinel; see `quickstart.md`). Claim a
  `String()` round trip only for rules that default parsing accepted (WP02's fuzz checks that).

### Subtask T018 – Usage and limitations [P]

- `docs/usage.md`: a parsing section showing default and lenient parsing and the error form.
- `docs/limitations.md`: code-built `ROption` values are not checked for §3.3.10 combinations
  (zero means unset); `NewRRule` limits BYSECOND to 59 although the RFC allows 60; EXRULE is parsed
  leniently; lowercase part names are rejected, unchanged; BYHOUR/BYMINUTE/BYSECOND with a DATE
  DTSTART are honoured as in v1.10.0, although RFC 5545 says to ignore them.

### Subtask T019 – Example test [P]

- `example_parser_test.go`: `ExampleParser` showing a forbidden rule rejected with the message,
  `errors.Is` true, and the lenient fallback succeeding, with `// Output:` lines so `go test`
  verifies them.

## Risks & Mitigations

- Docs drifting from behaviour: the example test runs in CI; the reviewer checks each listed form
  against the catalogue and the code.

## Review Guidance

Reviewer checks: every catalogue check listed in the changelog; links public; no private material;
migration guidance correct about the narrowed sentinel promise; example output matches the code.

## Progress & Status

`spec-kitty agent tasks mark-status T016 … --status done`; `spec-kitty agent tasks add-history WP03 --note "..."`.
