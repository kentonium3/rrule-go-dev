# Post-plan review 3

- Reviewer: Codex (`gpt-6.1-sol`), read-only, 2026-12-07. Plan author: `claude-opus-5-5`.
- Reviewed commit: `458c1e0`. Final answer unedited; dispositions at the end.

---

VERDICT: REVISE

Reviewed commit `458c1e0c7209c184e8f02ec036392e0cc07ee907`. Static, read-only review; no files changed and no builds or tests run.

1. **Major — `research.md` R-3/R-6: the remaining single-rule sentinel guarantee is false.**  
   R-3 lines 103–104 still promise that a sentinel means every legacy check on that rule passed. Consider `FREQ=MINUTELY;BYSECOND=60;COUNT=0`: the planned text-range check accepts 60, then COUNT produces the sentinel. Lenient `RRule` parsing subsequently fails in unchanged `NewRRule`, which limits seconds to 59. This applies inside sets too, without any later faulty line. R-6 lines 161–163 also retain the broader claim that lenient-rejected text never produces the sentinel.  
   **Recommendation:** define the sentinel solely as identifying a skipped conformance check, without promising lenient success at any API level. Add this mixed-fault example for `ROption`, `RRule` and set methods. Round-2 finding 2 is only partially resolved.

2. **Major — `plan.md` Golden comparison, lines 123–125: two rejected instructions remain operative.**  
   The plan still requires the “standalone cause” and says no-start sets receive “a fixed DTSTART line.” These contradict revised research R-8’s independently pinned `expected_cause` and post-parse `Set.DTStart` strategy. Following the plan would recreate both demonstrated defects: loss of shared-start error context and loss of genuine fragment parsing coverage.  
   **Recommendation:** replace these instructions with the revised strategies, explicitly recording parse success and unanchored serialization before anchoring evaluation. Round-2 findings 3 and 5 remain unresolved across the artifacts.

3. **Minor — `research.md` R-8, lines 194–203: sentinel-text requirement remains.**  
   An `expect_reject` row must still fail with “the sentinel’s text,” although the custom error contract exposes its catalogue message and unwraps to the sentinel. Adding a separate `errors.Is` field does not remove this contradictory requirement. A correct implementation can therefore fail the prescribed comparator.  
   **Recommendation:** require `errors.Is == true` and the expected diagnostic separately; remove the sentinel-text requirement. Round-2 finding 6 is partially resolved.

4. **Minor — `plan.md` extended-driver self-check, lines 110–117: output-schema compatibility is unspecified.**  
   Comparing original and extended drivers against the same v1.10.0 source fixes the historical-baseline problem. However, the extended baseline driver adds a sentinel field, while the original row schema has none. Serializing that field as `false` prevents the required identical output even when behavior matches.  
   **Recommendation:** specify omission of false sentinel fields, or an explicit projection onto the original row schema for this self-check. Keep behavioral fields compared exactly. Round-2 finding 4 is substantially resolved, with this remaining execution detail.

Checks found clean:

- **Value grammar:** BYWEEKNO allows an optional sign and 1–2 digits; BYYEARDAY and BYSETPOS allow an optional sign and 1–3 digits. BYDAY permits independently optional signs, unsigned ordinals and leading zeros, while excluding zero ordinals. These match the [RFC §3.3.10 productions](https://www.rfc-editor.org/rfc/rfc5545.html#section-3.3.10). Round-2 finding 7 is resolved.
- **Leap seconds:** D-1, R-1 and the API contract preserve direct options-parser acceptance of `BYSECOND=60` and retain the existing construction limitation. Round-2 finding 1 is resolved.
- **Golden comparison:** requiring every `expect_reject` row to succeed on v1.10.0 prevents an unchanged parser from passing those rows. Independently pinned causes and identical-corruption sensitivity address the prior circular oracle, once the contradictory plan wording is removed.
- **Driver baseline:** the self-check now targets the same v1.10.0 source, and the extended driver is explicitly selected for all mission comparisons.
- **Round-1 resolutions retained:** direct options-parser range tests, both-mode #25 diagnostic classification, broader DTSTART coverage, comparisons beyond 16 occurrences, corrected BYMONTHDAY guidance, arbitrary FREQ ordering and negative-INTERVAL precedence remain specified.
- **Confidentiality:** the cited private-register reference remains removed; the retained decision identifier refers to this mission’s repository artifact.
- Existing signatures, unchanged `NewRRule`, lenient EXRULE validation and the BYEASTER extension remain preserved by design.

---

## Dispositions (2026-12-07)

All four findings accepted; each was wording left behind by earlier revisions.

1. R-3 and R-6 now define the sentinel only as the kind of the first fault, with no lenient-success promise; the `BYSECOND=60;COUNT=0` example is in R-3 and the test plan.
2. The plan's golden paragraph now uses the pinned `expected_cause` and post-parse anchoring, recording parse success and the unanchored string first.
3. R-8 checks `errors.Is` and the message separately; the sentinel-text requirement is removed.
4. New driver fields are `omitempty`, so the self-check compares the original schema byte for byte.
