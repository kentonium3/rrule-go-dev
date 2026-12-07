# WP03 review 1

- Implementer: `claude-opus-5-5` (implementer-ivan), commit `d1b594c`.
- Reviewer: Codex (`gpt-6.1-sol`), read-only, different vendor, 2026-12-07.
- Final answer unedited; dispositions at the end.

---

VERDICT: APPROVE

1. **minor — MIGRATION.md:1:** Replacing “Migrating to the new module path” removes the existing `#migrating-to-the-new-module-path` anchor. All previous section anchors remain intact. Preserve the former title anchor explicitly so existing bookmarks still work.

Checks found clean:

- T016–T019 coverage; rejected forms and quoted messages match the implementation.
- Sentinel scope, options-range exception, first-fault caveat, lenient fallback, BYSECOND limits, EXRULE and DATE-start behavior are documented correctly.
- Fallback snippets are valid by inspection; example output matches the recorded behavior.
- `Changed` adequately signposts the breaking default through explicit wording and migration guidance, consistent with T016.
- Public links and hygiene; no private identifiers or absolute paths in the reviewed additions.
- `git diff --check`, `gofmt -l example_parser_test.go`, and worktree status.

Execution limitation: the focused Go tests and `go run ./tools/changelog check` both failed before execution because `<tmp> is read-only. Their passing status remains unverified. No files were changed.

---

## Dispositions (2026-12-07)

Approved. Finding 1 fixed in `3e15376`: an explicit `migrating-to-the-new-module-path` anchor now precedes the v1.9.0 section. Not re-reviewed (one anchor line, the reviewer's own recommendation).

The reviewer's sandbox could not run Go; the implementer's run of `go test ./...` and `go run ./tools/changelog check` passed, and the changelog check was rerun after the fix (valid).
