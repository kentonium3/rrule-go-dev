# Post-plan review 2

- Reviewer: Codex (`gpt-6.1-sol`), read-only, 2026-12-07. Plan author: `claude-opus-5-5`.
- Reviewed commit: `d4d93d1`. Final answer unedited; dispositions at the end.

---

VERDICT: REVISE

Reviewed commit `d4d93d1`. Findings below are based on artifact and source inspection; no files changed and no builds or tests run.

1. **Major — `plan.md` D-1; `research.md` R-1/R-6: copying construction bounds introduces an RFC-valid rejection.**  
   `StrToROption("FREQ=MINUTELY;BYSECOND=60")` currently succeeds. The proposed unconditional `validateBounds` call rejects it because `rrule.go:296` limits seconds to 59, whereas the [RFC production permits 60](https://www.rfc-editor.org/rfc/rfc5545.html#section-3.3.10). This extends an existing construction limitation into the options parser and contradicts the compatibility promise.  
   **Recommendation:** distinguish RFC text validation from existing construction limits. Preserve the options parser’s acceptance of 60, document the existing construction limitation, and add direct options-parser positive controls for `BYSECOND=60`.

2. **Major — `contracts/parser-api.md:7–9`; `research.md` R-3/R-6: the sentinel does not guarantee lenient success for a complete set.**  
   Consider:
   ```text
   DTSTART:20270101T000000Z
   RRULE:FREQ=DAILY;COUNT=0
   RDATE:not-a-date
   ```
   Strict parsing returns the COUNT sentinel before reaching RDATE. Lenient parsing skips that check and subsequently rejects RDATE. A later invalid RRULE or EXRULE produces the same problem. Ordering checks within one RRULE cannot establish the promised whole-set guarantee.  
   **Recommendation:** narrow the documented guarantee to the skipped conformance check, explicitly requiring callers to handle lenient failure. Alternatively, specify whole-set legacy validation before returning the sentinel. Add mixed-fault set tests. Also remove R-3’s remaining “valid syntax” description, since signed COUNT and malformed lexical forms are now included.

3. **Major — `research.md` R-8; `plan.md` Golden comparison: the standalone-cause oracle loses necessary context.**  
   The existing `shared-overwritten-pos0` fixture fails because its first RRULE’s UTC UNTIL conflicts with the shared floating DTSTART. Parsing that RRULE alone succeeds: fragments intentionally lack DTSTART-dependent form validation. Thus the proposed standalone comparison cannot verify this existing rejection. Comparing two candidate-generated errors also lets a consistently wrong cause pass.  
   **Recommendation:** reproduce the effective shared DTSTART and evaluation location when obtaining the reference cause. Pin expected causes independently, including cases where historical set errors hid the cause. Add sensitivity checks that corrupt both candidate cause outputs identically.

4. **Major — `plan.md:106–112`: the extended-driver self-check targets the wrong baseline and its execution path is contradictory.**  
   The committed 05–07 baseline files describe `76c646d`, not v1.10.0; their README records intentional later differences. An extended driver built against v1.10.0 cannot reproduce those historical baselines byte for byte. Separately, the comparator paragraph says it builds the **existing** driver, which has neither the new occurrence limit nor the extended fixture handling.  
   **Recommendation:** compare original and extended drivers against the **same v1.10.0 source**, with legacy limits, requiring identical output. Then explicitly build the extended driver for all mission comparisons. Historical-baseline reproduction requires its matching historical source and driver imports.

5. **Major — `research.md` R-8; `plan.md:117–118`: appending DTSTART removes the no-DTSTART parsing coverage.**  
   A fixed DTSTART makes evaluation deterministic, but supplying it before parsing exercises shared-start semantics instead of the original fragment semantics. For example, adding a UTC start to an otherwise accepted set with floating UNTIL introduces a time-form rejection. Even choosing a compatible start leaves the no-start parser branch untested.  
   **Recommendation:** retain genuine no-DTSTART inputs, assert their parse results before applying any evaluation anchor, and anchor evaluation afterward through the existing API. Include floating, DATE and UTC UNTIL fragments.

6. **Minor — `research.md:190–191`; `plan.md:114–115`: golden rejection checks require text the error contract does not include.**  
   The comparator requires “the sentinel’s text,” but the specified custom error exposes the catalogue message and unwraps to the sentinel. Wrapping does not require the sentinel’s text to appear in `Error()`. Conversely, matching that text would not prove `errors.Is` works.  
   **Recommendation:** have the candidate driver record `errors.Is(err, ErrNonConformingRule)` explicitly. Check that field and the expected diagnostic separately. Require every `expect_reject` row to succeed on the baseline; with that prerequisite, an unchanged parser cannot pass.

7. **Minor — `data-model.md:21–22`: BYDAY’s sign is ambiguously mandatory.**  
   “Optional (sign and … number)” can mean the ordinal must carry a sign when present, falsely rejecting valid `1MO` and `01MO`. Research R-1 correctly makes the sign independently optional.  
   **Recommendation:** use the exact production `[[plus / minus] ordwk] weekday` consistently and add unsigned ordinal controls alongside `+01MO`.

Round-1 disposition verification:

| Finding | Result |
|---|---|
| 1 — Value grammar | Substantially addressed; BYDAY wording remains ambiguous (7). |
| 2 — Options bounds | Addressed structurally, but introduces a valid-input regression (1). |
| 3 — Golden/#25 conflict | Both-mode exception added; cause verification remains unsound (3, 6). |
| 4 — DTSTART/count coverage | Broader coverage and limits specified; no-start coverage and driver execution remain unresolved (4, 5). |
| 5 — Confidentiality | Cited private-register reference removed. Retained decision identifier resolves to this mission’s committed decision. |
| 6 — BYMONTHDAY guidance | Resolved across the requested artifacts. |
| 7 — FREQ ordering | Resolved, including the positive control. |
| 8 — Sentinel/order | Negative-INTERVAL precedence resolved; whole-set guarantee remains incorrect (2). |

Checks found clean:

- The specified BYWEEKNO width is 1–2 digits; BYYEARDAY and BYSETPOS allow 1–3. Their optional signs and leading zeros agree with the [RFC productions](https://www.rfc-editor.org/rfc/rfc5545.html#section-3.3.10).
- Zero BYDAY ordinals are rejected; signed leading-zero ordinals are expressly retained.
- BYYEARDAY remains allowed with subdaily frequencies.
- EXRULE’s synthetic validation remains lenient; BYEASTER remains an established extension.
- Existing exported signatures and `NewRRule` behavior remain unchanged by design.
- The #25 diagnostic exception now explicitly applies in both modes, and comparison sensitivity includes accepted forbidden rows, serialization and exhaustion changes.

---

## Dispositions (2026-12-07)

All seven findings accepted.

1. BYSECOND=60: the text parser uses RFC ranges (BYSECOND 0–60); `NewRRule`'s 59 limit is an existing, documented limitation; positive control added.
2. Sentinel guarantee narrowed to the first fault in R-3, the contract and the quickstart; mixed-fault set tests added.
3. Set-error causes are pinned by hand in the corpus (`expected_cause`) from the effective shared DTSTART; sensitivity corrupts both candidate outputs identically.
4. Self-check compares the original and extended drivers against the same v1.10.0 source; the extended driver is used for all comparisons.
5. No-DTSTART sets are parsed as written and anchored with `Set.DTStart` only after the parse result is recorded.
6. Drivers record `errors.Is` separately; every `expect_reject` row must be accepted by v1.10.0.
7. BYDAY grammar written as the RFC production; unsigned ordinal controls added.
