# WP01 review 1

- Implementer: `claude-opus-5-5` (implementer-ivan), commit `c971466`.
- Reviewer: Codex (`gpt-6.1-sol`), read-only, different vendor, 2026-12-07.
- Final answer unedited; dispositions at the end.

---

VERDICT: APPROVE

No blocker or major findings in `c971466`.

1. **Minor — str_conformance_test.go:83:** The duplicate-part table omits inline DTSTART, explicitly requested by T003. Add `FREQ=DAILY;DTSTART=20270101T000000Z;DTSTART=20270101T000000Z`, asserting strict duplicate rejection and preserved lenient results.

2. **Minor — parser_test.go:62,68,73:** Set equivalence checks compare errors and serialization but omit occurrences required by T002. A change to evaluation metadata could escape these assertions. Compare bounded occurrence sequences for successful parses, including the TZID fixture.

3. **Nit — str.go:357,372:** `StrToRRule` and `StrSliceToRRuleSet` lack T002’s requested documentation sentence describing default rejection and pointing to `Parser{Lenient: true}`. Add it consistently with the other four functions.

Checks found clean:

- Catalogue checks, numeric widths/signs, leading zeros, numbered BYDAY detection and BYEASTER’s BYSETPOS role agree with [RFC 5545 §3.3.10](https://www.rfc-editor.org/rfc/rfc5545.txt).
- Lenient mode skips the added validation; EXRULE always uses lenient parsing.
- Error precedence, negative INTERVAL text, sentinel scope, and BYSECOND’s parser/construction distinction match the design.
- Both RRULE failure paths preserve the original line and wrap the cause with `%w`.
- Exported additions, existing signatures, dependencies and Go 1.16 syntax match the contract.
- Existing iterator/oracle assertions remain intact; fixture adaptations address genuinely forbidden forms. The v1.10.0 table contains fixed reference values, with no candidate-derived oracle.
- Out-of-map edits remain within authorization; no private material or absolute paths found.
- `git diff --check` and `gofmt -l .` passed; working tree remained clean.

Inspected mission-branch evidence records successful red-first, half-revert, test, race, vet, Go 1.16 and fuzz runs. My own `go test`, race and vet attempts could not start because the sandbox rejected temporary build-directory creation. No files were changed.

---

## Dispositions (2026-12-07)

Approved. All three findings were fixed in `20e9567` (tests, vet, gofmt, race and Go 1.16.15 green):

1. Repeated inline `DTSTART=` added to the catalogue, with its v1.10.0 result recorded from the v1.10.0 module.
2. Set equivalence tests now compare the first 16 occurrences too.
3. `StrToRRule` and `StrSliceToRRuleSet` carry the default-rejection doc sentence; all six functions now do.

The fixes are the reviewer's own recommendations and add tests and comments only; they were not re-reviewed.

The reviewer's sandbox could not run `go test`; it relied on the committed evidence and static reading.
