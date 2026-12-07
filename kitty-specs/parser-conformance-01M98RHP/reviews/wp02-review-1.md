# WP02 review 1

- Implementer: `claude-opus-5-5` (implementer-ivan subagent; driver started by the orchestrator, same model), commit `a57637e`.
- Reviewer: Codex (`gpt-6.1-sol`), read-only, different vendor, 2026-12-07.
- Final answer unedited; dispositions at the end.

---

VERDICT: APPROVE

1. **minor — `docs/repro/09-parser-conformance/corpus-conformance.json:731`**: `options-bysecond-60` is described as a positive options-parser control, but the driver subsequently calls `NewRRule`, recording rejection in all three variants. An options-parser regression returning that same error would pass this row. Add an options-only action, or rename the row and correct the README’s coverage claim. Nonblocking: the fuzz seed and WP01 unit test explicitly verify options-only acceptance.

Checks found clean:

- Self-check builds both drivers against the same baseline source; saved outputs are byte-identical across all 997 inherited rows.
- Every R-8 comparison branch is enforced, including baseline acceptance of `expect_reject` rows, sentinel classification, exact wrapped causes, and lenient equality.
- All seven doctorings modify otherwise-passing rows and require detection at that row.
- Corpus covers checks 0–10 and the listed DTSTART paths. All 66 inherited rejection overrides match [RFC 5545 §3.3.10](https://www.rfc-editor.org/rfc/rfc5545#section-3.3.10); all 26 inherited cause expectations independently agree with their inputs.
- Fuzz predicate uses independent logic and tables; generation and iteration are bounded. Assertions and catalogue seeds are present.
- Benchmark inputs match across trees. Recomputed ten-run medians match the evidence: default deltas −3.4%, +4.4%, +3.8%, and +9.3%.
- Build constraints, non-fuzz Go 1.16 compatibility, and public hygiene are clean. Recorded test, race, vet, build, formatting, and compatibility gates pass.

Read-only review; no files changed. Gate results were inspected from evidence, not rerun.

---

## Dispositions (2026-12-07)

Approved. Finding 1 fixed in `4b40644`: a driver action `options-only` records the options parser's `RRuleString()` without `NewRRule`; `options-bysecond-60` uses it and is now accepted with identical output in all three variants. The comparator was rerun on the fixed lane: 1159 rows, 0 failures, 7 of 7 doctorings detected (`evidence/wp02/comparator-after-review.txt`). Not re-reviewed (the reviewer's own recommendation, test-harness only).
