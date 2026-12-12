---
work_package_id: WP06
title: Changelog and documentation
dependencies:
- WP01
- WP02
- WP03
- WP04
- WP05
requirement_refs:
- FR-015
- C-003
- C-004
planning_base_branch: feat/calendar-text-interop
merge_target_branch: feat/calendar-text-interop
branch_strategy: Planning artifacts for this mission were generated on feat/calendar-text-interop. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/calendar-text-interop unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-calendar-text-interop-01M9KNSV
base_commit: f9f47aa4a5720c601ab238e3549c5bccfdab5f02
created_at: '2026-12-12T05:27:19.005534+00:00'
subtasks:
- T032
- T033
- T034
- T035
- T036
phase: Phase 5 - Documentation
history:
- at: '2026-12-12T02:28:57Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: CHANGELOG.md
create_intent: []
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- CHANGELOG.md
- docs/usage.md
- docs/limitations.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP06 – Changelog and documentation

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` (Working conventions: Changelog) and `docs/runbooks/changelog-flow.md`;
- this mission's `spec.md` (FR-015, C-002, C-004), `research.md` (R-13), `contracts/parser-api.md`,
  `quickstart.md`;
- WP05's `overrides.json`, which is the authoritative list of intended differences.

---

## ⚠️ IMPORTANT: Review Feedback

- **Has review feedback?** Check the `review_ref` field in the event log
  (`spec-kitty agent tasks status`).
- **Address all feedback** before the work is complete; feedback items are the TODO list.
- **Report progress** with `spec-kitty agent tasks add-history WP06 --note "..."`.

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status
event log.]*

---

## Objectives & Success Criteria

- **FR-015:** consumer-facing Unreleased entries in `CHANGELOG.md` listing every acceptance change,
  the resolver, the DATE output change, the two RFC rules, D24 and D25 with the Lenient exceptions
  named, and the D26 keyed-literal migration. `go run ./tools/changelog check` passes.
- **Docs:** `docs/usage.md` shows calendar text, the resolver and DATE values (from the quickstart,
  with verified output); `docs/limitations.md` drops limits this release removes and states the ones
  that remain (VTIMEZONE, PERIOD, several RRULEs, the R-10a round-trip scope).
- **C-004:** the exact acceptance and output change list for the Vikunja lead, saved for the
  orchestrator (not committed as a message; the orchestrator sends it).

## Context & Constraints

- Public repo: link public issues of `kentonium3/rrule-go` (milestone 1.12.0 issues listed in the
  brief); no mission IDs, decision IDs from the private decisions page, bus traffic, sample content
  or home paths. Decision letters such as "D24" are internal: describe the behaviour instead.
- `docs/features.json` is not changed here (its runbook: only at release).
- Match the existing changelog style and sections (Added, Changed, Fixed).

## Branch Strategy

- **Branches.** Planning branch `kitty/mission-calendar-text-interop-01M9KNSV`; final merge target
  `feat/calendar-text-interop`.
- **Worktree.** Implement with
  `spec-kitty agent action implement WP06 --agent claude --mission calendar-text-interop-01M9KNSV`.
- **Commits.** Conventional Commits ending with
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Scoped `git add`, no closing keywords.

## Subtasks & Detailed Guidance

### Subtask T032 – Changelog

Under Unreleased:
- **Added:** `Parser.Resolver`, `TZIDResolver`, `TZIDResolverFunc` (what they do; a loadable name is
  never passed to the resolver; the name is written back as read).
- **Changed / Fixed (acceptance widenings, both modes):** CRLF, LF and CR line endings; folded lines
  (any line break followed by one space or tab); case-insensitive names and enumerated values;
  unknown and X- parameters ignored; quoted parameter values; `BYSECOND=60` accepted and producing no
  occurrence.
- **Changed (output):** DATE RDATE and EXDATE values print as `VALUE=DATE` and read back.
- **Changed (evaluation; Lenient exceptions named):** with a DATE DTSTART, BYHOUR, BYMINUTE and
  BYSECOND have no effect (RFC 5545 §3.3.10), still written back by `String()`; a date-only EXDATE
  excludes every occurrence on that date when DTSTART has a time; an indented line after an ignored
  line is now joined to it as a fold.
- **Migration:** unkeyed `Parser{true}` literals no longer compile; write `Parser{Lenient: true}`.
- **New error texts** for input that was already rejected: an unsupported VALUE and an unterminated
  quote.

### Subtask T033 – Usage [P]

A "Calendar text" section in `docs/usage.md` with the quickstart's three examples, outputs verified
by running them (or by citing the `Example` test).

### Subtask T034 – Limitations [P]

Update `docs/limitations.md`: remove entries this release resolves (CRLF/folding, case, unknown
parameters, quoted TZID, Windows zone names, DATE round trip, leap second) if present; add the
round-trip scope (a set needs a DTSTART, prints non-empty text, and is reparsed with the same Parser
and default location) and the still-unsupported VALUE=PERIOD, VTIMEZONE and several RRULEs.

### Subtask T035 – C-004 list

Write the exact list of acceptance, evaluation and output changes, each with one example input and
its before/after result in both modes, to a file the orchestrator names (outside the repository).
Base it on `overrides.json` so it is complete.

### Subtask T036 – Checks

`go run ./tools/changelog check`, `go test ./...` (examples), `gofmt -l .`; save outputs for
`evidence/wp06/`.

## Definition of Done

T032 to T036 complete; changelog check passes; docs accurate against the code; the C-004 list
covers every override row class.

## Risks & Mitigations

- **Incomplete notice:** derive from `overrides.json`.
- **Private material:** review the diff for IDs and paths.

## Review Guidance

The reviewer checks completeness against `overrides.json`, accuracy against the code and tests,
the migration note, and the absence of private material.

## Progress & Status

`spec-kitty agent tasks mark-status T032 … --status done`; `spec-kitty agent tasks add-history WP06 --note "..."`.
