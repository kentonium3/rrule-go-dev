# Post-merge review 1

- Diff: `main..fix/parser-conformance` after consolidation (`b2d7de8`).
- Reviewer: Codex (`gpt-6.1-sol`), read-only, different vendor from the implementer `claude-opus-5-5`, 2026-12-07.
- Final answer unedited; dispositions at the end.

---

VERDICT: REJECT

1. **major — `kitty-specs/parser-conformance-01M98RHP/status.events.jsonl:1`: personal email committed.** The `MissionCreated` payload exposes a personal actor email. Publishing this diff publishes that account metadata. Redact it through the authorized workflow/export process before publication.

2. **minor — `kitty-specs/parser-conformance-01M98RHP/data-model.md:29`: message catalogue differs from final code.** For `BYHOUR=+9`, the actual message additionally says “using one or two digits”. For `BYDAY=0MO`, it additionally includes `(0MO)` and the digit-width guidance. Update both quoted messages to match the implementation and exact-message tests.

3. **nit — archived evidence fails `git diff --check`.** Trailing whitespace occurs in `evidence/wp01-cycle2/bench-interleaved.txt:4` and subsequent CPU lines, `bench-simple-focused.txt:4` and subsequent CPU lines, and several `reviews/post-plan-review-{1,2,3}.md` lines. `evidence/wp02/selfcheck.txt:5` adds a blank line at EOF. Normalize these if a clean whole-diff check is required.

The known absolute `feedback_path` remains at `kitty-specs/parser-conformance-01M98RHP/status.events.jsonl:46`; its existing remediation is still needed.

Other email occurrences requested by the audit are public bot attribution, `noreply@anthropic.com`, at:

- `kitty-specs/parser-conformance-01M98RHP/tasks/WP01-conforming-parser-lenient-optout.md:131`
- `kitty-specs/parser-conformance-01M98RHP/tasks/WP02-verification-golden-fuzz-bench.md:106`
- `kitty-specs/parser-conformance-01M98RHP/tasks/WP03-docs-migration-changelog.md:92`

`CHANGELOG.md:85` contains the inherited public security address. No additional absolute paths, session/chat identifiers, or private repository/branch references were found.

Checks found clean:

- Source review found no new runtime correctness defect: numeric grammar, ranges, combinations and error ordering match the accepted [RFC §3.3.10 scope](https://www.rfc-editor.org/rfc/rfc5545#section-3.3.10). Lenient parsing preserves the legacy path; #25 wraps the actual cause.
- Consumer docs, BYSECOND distinctions, sentinel caveats and executable-example output match final code. Changelog links and migration anchors are consistent.
- Existing signatures remain unchanged; only the authorized top-level exports were added. No dependencies changed. Go 1.16 compatibility and fuzz constraints look correct by inspection.
- New validation work is linear in input size; no new panic path or shared mutable parser state found.
- Independently recomputed benchmark medians match the evidence: **−3.352%, +4.377%, +3.786%, +9.325%**.
- `gofmt -l .`, code/docs-only `git diff --check`, changed JSON/JSONL parsing and worktree status were clean.

No files changed. Builds, tests, race detection, fuzzing and the changelog executable were **not rerun**, because they create files.

---

## Dispositions (2026-12-07)

The reviewer found no runtime defect; the rejection rests on publication hygiene.

1. **Email in the `MissionCreated` actor**: not changed. spec-kitty writes the git email as the mission-creation actor (spec-kitty/spec-kitty#7907). The same address is already public on `main`, in the event logs of all six earlier missions and as the author email of every commit, so publishing it here exposes nothing new. The event log is workflow-owned and is not hand-edited for this.
2. **Data-model messages**: a dated correction in `data-model.md` quotes the implemented messages and names `forbiddenForms` as authoritative.
3. **Whitespace**: trailing spaces removed from the captured benchmark outputs and the extra blank line from `selfcheck.txt` (content unchanged, `git diff -w` empty for them). The trailing spaces in `post-plan-review-{1,2,3}.md` are Markdown line breaks in the reviewer's verbatim answers and are kept.

The absolute `feedback_path` at `status.events.jsonl` line 46 is held for the maintainer's decision before the branch is pushed.
