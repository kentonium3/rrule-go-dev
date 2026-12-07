# Post-plan review 4

- Reviewer: Codex (`gpt-6.1-sol`), read-only, 2026-12-07. Plan author: `claude-opus-5-5`.
- Reviewed commit: `f98825d`. Final answer unedited.

---

VERDICT: APPROVE

Reviewed `f98825dbb307ee0562fe78899627b3babb9e7878`. No findings requiring revision.

Checks found clean:

- **Round 3, finding 1:** R-3 explicitly disclaims lenient success at every API level; R-6 no longer makes the broader promise. The test plan includes `BYSECOND=60;COUNT=0` through options, RRule and set methods.
- **Round 3, finding 2:** The plan now requires independently pinned `expected_cause`, genuine no-DTSTART parsing, unanchored serialization capture and subsequent `Set.DTStart` anchoring.
- **Round 3, finding 3:** Golden rules separately require `errors.Is` and the expected diagnostic; sentinel text is no longer required.
- **Round 3, finding 4:** New driver fields use `omitempty`. The self-check compares original and extended drivers against the same v1.10.0 source. All 997 existing fixtures avoid the newly anchored no-DTSTART set path, supporting the stated schema and behavior compatibility.

**Round-1 resolutions remain intact:**

1. Raw-token grammar checks and leading-zero positive controls remain specified.
2. Options-returning APIs receive direct range tests, preserving RFC-permitted `BYSECOND=60`.
3. The #25 diagnostic exception applies in both modes, with independently pinned causes.
4. DTSTART-path coverage, deterministic evaluation, longer comparisons and sensitivity checks remain specified.
5. The cited private-register material remains removed; the retained decision reference is repository-local.
6. BYMONTHDAY guidance correctly excludes only WEEKLY.
7. Arbitrary FREQ ordering remains accepted and tested.
8. Sentinel scope and negative-INTERVAL precedence remain documented.

**Additional checks:**

- BYWEEKNO permits an optional sign and 1–2 digits; BYYEARDAY and BYSETPOS permit an optional sign and 1–3 digits. BYDAY allows unsigned or signed ordinals and leading zeros, excluding zero ordinals. These agree with the [RFC §3.3.10 productions](https://www.rfc-editor.org/rfc/rfc5545.html#section-3.3.10).
- An unchanged parser cannot satisfy `expect_reject`: each such row must succeed on the baseline and fail with the sentinel under the candidate default.
- Pinned causes and identical-corruption sensitivity avoid the previous circular oracle.
- Existing signatures, unchanged construction behavior, lenient EXRULE validation and BYEASTER compatibility remain preserved.

Static review only; no files changed and no builds or tests run. Approval covers the revised plan, not its future implementation.

---

Disposition: approved; no changes.
