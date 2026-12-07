# Post-plan review 1

- Reviewer: Codex (`gpt-6.1-sol`), read-only, 2026-12-07. Implementer of the plan: `claude-opus-5-5`.
- Reviewed commit: `aee49ad`. The reviewer's final answer follows unedited; dispositions are at the end.

---

VERDICT: REVISE

Reviewed commit `aee49adce6aa527e0d8591f32bf6c7abecb6e67f`.

1. **Major — `research.md` R-1; `data-model.md` check catalogue: the prohibition list misses accepted invalid syntax.**  
   Existing parsing uses `strconv.Atoi` and shares `strToWeekday` between BYDAY and WKST. Consequently, examples such as these survive the proposed checks:

   - `FREQ=MONTHLY;BYDAY=0MO` — explicit zero ordinal becomes an unnumbered weekday.
   - `FREQ=WEEKLY;WKST=1MO` — WKST accepts an ordinal.
   - `FREQ=DAILY;BYHOUR=+9` or `BYHOUR=009`.
   - `FREQ=YEARLY;BYMONTH=+1`.

   These violate the corresponding productions in [§3.3.10](https://www.rfc-editor.org/rfc/rfc5545.html#section-3.3.10). This is realistic malformed stored or generated input. **Recommended:** specify strict lexical checks against raw tokens, including permitted signs, digit widths and zero ordinals; bypass them in lenient mode. Add positive controls for `COUNT=01`, `INTERVAL=01`, `BYMONTH=01` and `BYDAY=+01MO` so lexical tightening does not reject permitted forms.

2. **Major — `plan.md` D-1; `research.md` R-1/R-6: bounds validation is absent from the options parser.**  
   The statement that checks already performed by `NewRRule` need no duplication overlooks `StrToROption` and `StrToROptionInLocation`: neither calls `NewRRule`. `StrToROption("FREQ=YEARLY;BYMONTH=13")` therefore still succeeds under the proposed design, contradicting the promise that every successful default text parse conforms. **Recommended:** invoke shared bounds validation from strict options parsing without changing `NewRRule` or lenient options parsing. Test options-returning APIs directly; constructing an RRule afterward can mask this gap.

3. **Major — `plan.md` Golden comparison; `research.md` R-7/R-8: the comparator’s acceptance rules contradict #25.**  
   Every lenient row must supposedly remain byte-identical, including its error text, while R-7 deliberately changes RRULE error text in both modes. Existing `corpus-forms.json` rows such as `shared-overwritten-pos0` already fail in RRULE parsing and will acquire the new prefix. Default comparison also forbids these changes because they are existing rejections, not newly rejected forms. **Recommended:** preserve exact equality for accepted inputs, explicitly classify the authorized #25 diagnostic changes in both modes, and independently verify their wrapped causes. Do not broadly ignore error differences.

4. **Major — `plan.md` Test plan/Golden comparison; golden driver `evaluate`: compatibility coverage needs explicit DTSTART-path controls.**  
   The planned lenient-driver approach is sound, but rerouting calls alone does not establish the promised coverage. The driver supplies deterministic DTSTART for standalone fragments; its set branch does not. New sets without DTSTART can therefore depend on `time.Now()` and yield unstable comparisons. The first-16 sampling also cannot detect a COUNT regression occurring later.

   **Recommended:** explicitly cover shared DTSTART before/after RRULE, matching/conflicting inline DTSTART, repeated inline DTSTART, bare and parameterized DATE starts, fragments without DTSTART, overwritten RRULEs and EXRULE time-part validation. Give no-start sets a deterministic evaluation strategy that preserves their original parse semantics. Include complete bounded comparisons beyond 16 occurrences and sensitivity checks for changed error wrapping and exhausted status.

5. **Major — `plan.md` Charter Check; `research.md` R-9: public-workspace confidentiality check is not satisfied.**  
   The artifacts include a decision-system identifier and references to another project’s private issue register and operational history. These conflict with AGENTS.md hard rule 2 and RRULE-003; their presence is already visible in the reviewed commit. **Recommended:** remove private identifiers and cross-project operational details from the deliverable artifacts before publication. Retain only repository-relevant, public-safe rationale.

6. **Minor — `data-model.md` check 7; `research.md` R-3; `quickstart.md`: BYMONTHDAY guidance is unnecessarily restrictive.**  
   The proposed message recommends MONTHLY or YEARLY but omits permitted DAILY and subdaily frequencies. A developer correcting a weekly rule could infer those are prohibited too. **Recommended:** say “BYMONTHDAY cannot be used with FREQ=WEEKLY; choose another frequency, or use BYDAY for weekdays.” [RFC frequency table](https://www.rfc-editor.org/rfc/rfc5545.html#section-3.3.10).

7. **Minor — `research.md` R-1: the FREQ-order explanation misquotes the RFC.**  
   The text calls FREQ-first a SHOULD; the published prose says MUST while also requiring consumers to accept arbitrary ordering. The planned acceptance behavior is correct. **Recommended:** explain the producer/consumer distinction and add a positive `COUNT=2;FREQ=DAILY` control. [RFC ordering text](https://www.rfc-editor.org/rfc/rfc5545.html#section-3.3.10).

8. **Minor — `research.md` R-4/R-6; `contracts/parser-api.md`: error precedence and sentinel scope conflict.**  
   R-4 promises the existing `INTERVAL=-1` error, but R-6 places the new digits-only check before `NewRRule`, changing that error. The sentinel contract also says *every* RFC rejection wraps it, although existing bounds and time-pair errors remain unwrapped; R-3 describes “valid syntax,” although new signed-COUNT rejections are syntax violations. **Recommended:** define the sentinel as identifying the newly introduced strict checks, document the precise negative-INTERVAL exception, and test ordering with empty values, malformed numbers, duplicate parts and existing range errors.

Checks performed and found clean:

- Read all requested artifacts, charter directives, affected parser/construction code and golden driver; HEAD matches the supplied commit and the working tree is clean.
- BYYEARDAY correctly remains allowed with YEARLY, HOURLY, MINUTELY and SECONDLY.
- Numbered BYDAY frequency restrictions agree with the [verified errata](https://www.rfc-editor.org/errata/rfc5545).
- Counting BYEASTER as another BY selector avoids introducing a rejection of the established extension.
- Existing function signatures remain intact; the proposed value-receiver Parser and `%w` wrapping are compatible with Go 1.16. Concurrent parsing is safe provided callers do not concurrently mutate configuration.
- Keeping EXRULE’s synthetic validation lenient and leaving `NewRRule` behavior unchanged are appropriate compatibility controls.
- Building a separate candidate-only lenient driver avoids requiring `Parser` in the baseline tree.

Static review only; no files changed and no builds or tests run.

---

## Dispositions (2026-12-07)

All eight findings accepted.

1. Value grammar: added as research R-1 item 13 and data-model check 0, with positive controls for leading zeros.
2. Options parser bounds: the default text parser now calls `validateBounds` (plan D-1; contract); options functions tested directly.
3. Golden rules vs #25: R-7 applies #25 in both modes; R-8 and the plan classify RRULE-line set errors and verify the wrapped cause against the standalone parse.
4. DTSTART-path coverage: conformance corpus covers every listed path, gives no-start sets a fixed DTSTART, records up to 400 occurrences; extended driver with a per-row limit; added sensitivity checks.
5. Private references: the private register reference and process wording removed from research.md (R-9 rewritten with public issue links only). The decision identifier refers to `decisions/` committed in this mission and is kept.
6. BYMONTHDAY message: reworded in data-model, research and quickstart.
7. FREQ position: R-1 now explains the producer/consumer distinction; `COUNT=2;FREQ=DAILY` control added.
8. Sentinel scope and ordering: R-3 and the contract define the sentinel as marking only the new checks; R-6 runs existing and range checks first so `INTERVAL=-1` keeps its message; ordering tests added.
