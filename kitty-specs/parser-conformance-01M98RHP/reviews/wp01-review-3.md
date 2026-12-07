# WP01 review 3 (cycle 2 fix)

- Implementer: `claude-opus-5-5` (implementer-ivan), fix commit `d9deb2f`.
- Reviewer: Codex (`gpt-6.1-sol`), read-only, different vendor, 2026-12-07.
- Final answer unedited.

---

VERDICT: APPROVE

1. No actionable findings. Both review-2 findings are resolved by `d9deb2f`.

Checks found clean:

- **Range diagnostics:** BYSECOND failures report `bysecond must be between 0 and 59`; other range messages and validation order match `47f8876`. Options parsing still accepts `60`. Lenient options intentionally retain legacy acceptance of out-of-range values; RRule/set construction rejects them. Regression rows cover `-1`, `61`, and `60`.
- **Conformance behavior:** `partIndex` covers all 16 accepted names, including DTSTART, WKST and BYEASTER. Duplicate detection, R-6 order, message text, numeric grammar and BYSETPOS’s other-part mask are preserved.
- **Edge cases:** Empty and trailing-comma items retain split semantics and existing scan errors. More than 16 parts safely grow the slice. No aliasing issue found; lenient parsing collects no parts.
- **Performance evidence:** Independently recomputed raw interleaved medians: simple **+9.325%**, many-BY **+4.377%**, DTSTART **−3.352%**, set **+3.786%**. Focused simple run: **+7.805%**. Inputs match, arithmetic is correct, and allocations decrease by eight per parse. Recorded medians satisfy NFR-003; simple remains close to the limit, with noise transparently disclosed.
- **Recorded verification:** 1,159 comparator rows, zero failures, all seven doctorings detected; gates and fuzz runs report success.

Read-only review completed. No files changed; Go tests and benchmarks were not rerun.
