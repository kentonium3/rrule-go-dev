---
affected_files: []
cycle_number: 1
mission_slug: vtimezone-01MA87CM
reproduction_command: spec-kitty agent tasks move-task WP04 --to approved --mission vtimezone-01MA87CM --agent codex
reviewed_at: '2026-12-20T03:14:24Z'
reviewer_agent: codex
wp_id: WP04
---

Approved by codex: approval:WP04

WP04 review: APPROVE (2026-12-20).
Implementer: Claude Opus 5.5 (subagent, 8912ce4; lead follow-ups 1613be6 tests, 6632d3b contract clarification on the mission branch). Reviewer: Codex (OpenAI, codex exec read-only), 2026-12-20. Different vendor.

No blocker or major implementation findings in HEAD `8912ce4`.

1. **Minor — clarify the rule-path contract.** [contracts/parse-vtimezone.md:44](kitty-specs/vtimezone-01MA87CM/contracts/parse-vtimezone.md:44) broadly promises parsing from the candidate component, while [str.go:200](str.go:200) retains the one-or-two-property grammar. Consequently, adding `UID` or `SUMMARY` makes the rule path reject an otherwise supported wrapped event. I judge this consistent with R-4 and T020’s split-then-parse design, rather than an FR-001 defect. Document the restriction and assert the rejection explicitly; current compatibility tests skip these rule-path cases.

2. **Minor — resolver-order coverage cannot detect reordering.** [vtimezone_parse_test.go:335](vtimezone_parse_test.go:335) expects three identical resolver names. This verifies call count, but exchanging their order remains invisible. Use two distinct unloadable names and cover quoted and empty names with a zone table installed. Inspection of `loadTZID` found the existing undefined-name path preserved.

The remaining wiring looks correct: zones compile once before property parsing; defined names take precedence; the table is parse-local and is not retained in stored state. Location pointers are shared across references and preserved by Clone. Single-line rule parsing bypasses the component pass; delimiter-free multi-line parsing takes the unchanged-slice probe path.

Writer changes are confined to the intended fallbacks. The set’s name-writing fallback is `rruleset.go:108`, serving RDATE, EXDATE and PERIOD starts. PERIOD ends use local digits or UTC without independently writing a name. UTC conversion and second-fold paths remain unchanged.

The forward-reference, nested-property, and IANA-precedence tests appear capable of detecting their intended mutations. Actual mutation runs, test-first history, allocation measurements, comparator results, race checks and Go 1.16 execution were not independently verified.

`git diff --check` and formatting checks passed. `go test ./...` could not start because the read-only sandbox rejected `/tmp/go-build…` creation. No files were edited.

**APPROVE**

Minor 1: contract clarified (6632d3b) and TestVTimezoneParseRulePathOtherProperties asserts the rejection (1613be6). Minor 2: TestVTimezoneParseResolverOrder uses distinct and quoted names, with and without a zone table (1613be6).

Implementer evidence: red run on pre-WP04 code (17 new tests fail); gates pass (Go 1.27.3 and 1.25.14 test; race; vet; gofmt; Go 1.16.15 build, vet, test; GOARCH=386); fuzz FuzzIterate 60 s, FuzzParseConformance, FuzzParseContentLines, FuzzParsePeriod 30 s each; comparator 12 strict vs v1.14.0 (-expect none) PASS and established PASS. Mutations: fast path dropped, nested DTSTART read, compile-before-read skipped, LoadLocation preferred: each turns tests red. Set writer fallback that writes a name: rruleset.go:108 (RDATE, EXDATE, PERIOD start), now quoted; str.go timeToRFCDatetimeStr fallback quoted and UTC-name fix.
