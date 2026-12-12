# Post-plan review 1

- **Date:** 2026-12-12
- **Reviewer:** Codex CLI, model `gpt-6.1-sol` (different vendor from the planner, `claude-opus-5-5`), read-only sandbox
- **Artifacts:** spec.md, plan.md, research.md, data-model.md, contracts/parser-api.md, the brief, and the code
- **Limit:** the sandbox stopped Go builds, so the reviewer worked from source inspection and existing test assertions.

## Findings and dispositions

| # | Severity | Finding | Disposition |
|---|---|---|---|
| 1 | High | DATE output dropped the TZID of `RDATE;VALUE=DATE;TZID=America/Denver:20180223`, which is accepted today as midnight Denver | Fixed: DATE is written only when no TZID was read (R-6); a control test is added |
| 2 | High | Rejecting a repeated TZID or VALUE narrows Lenient | Fixed: today's handling is kept in both modes (R-4); E-5 is removed |
| 3 | Medium | Clearing time parts printed a lone BYSETPOS that the strict parser rejects | Fixed: ignoring moves to evaluation, and `String()` is unchanged (R-8) |
| 4 | Medium | The universal round-trip promise fails for sets without DTSTART, sets that print empty, and context-dependent text | Scoped in R-10a; Kent is asked to confirm |
| 5 | Medium | A resolved TZID containing `;`, `:` or `,` needs quoting on output | Fixed: such names are written quoted (R-5); tests are added |
| 6 | Medium | Metadata output changed today's bytes for `TZID=UTC` and floating values | Fixed: output changes only for TZID-less DATE values and resolver names (R-6); controls are added |
| 7 | Medium | Range-checking before clearing narrowed `Parser{Lenient: true}.ROption` | Fixed by the R-8 change: parsing is untouched |
| 8 | Medium | Sub-daily frequencies don't give midnight-only occurrences once the parts are ignored | Specified in R-8; tests are added |
| 9 | Medium | Adding a field to `Parser` breaks unkeyed literals | Raised as decision D26 (R-5) |

The reviewer judged these sound: the leap-second design (an evaluation copy without 60, plus an
empty-rule flag), immutable metadata with iterator-local copies for concurrency, the interleaved
benchmarks, and the golden sensitivity checks.

## Reviewer output (verbatim)

1. **High — research R-6; data-model “Print”; FR-011: DATE serialization loses an accepted evaluation zone.**  
   `RDATE;VALUE=DATE;TZID=America/Denver:20180223` is accepted today as midnight Denver, explicitly covered by `TestRDateValueDateStr/PreserveExplicitTimezone`. Planned output drops TZID and reparses as midnight UTC, changing the occurrence by seven hours. Low-frequency input, but silent data corruption. **Fix:** define a legacy serialization fallback or obtain an explicit compatibility exception; preserving DATE alone cannot satisfy all current promises.

2. **High — research R-4; C-002: rejecting repeated parameters breaks Lenient’s acceptance contract.**  
   Both current date parsers accept repeated known parameters, for example `RDATE;TZID=UTC;TZID=UTC:20260101T090000`. The proposed unconditional repeated-parameter error rejects it in Lenient too. This is outside the named exceptions. **Fix:** retain legacy parameter processing in Lenient, or explicitly authorize and document another exception. Add these previously accepted rows to the golden corpus.

3. **Medium — research R-8; plan D-4; FR-011: removing time parts can produce text the strict parser rejects.**  
   ```
   DTSTART;VALUE=DATE:20260101
   RRULE:FREQ=DAILY;COUNT=2;BYSETPOS=1;BYHOUR=9
   ```
   Conformance checking accepts BYHOUR as BYSETPOS’s companion; clearing it then prints BYSETPOS alone, which `checkConformance` rejects on reparse. Rare but deterministic. **Fix:** retain ignored parts for serialization, or define a semantics-preserving normalization of the dependent BYSETPOS. Test strict parse → print → strict parse.

4. **Medium — FR-011; research R-10: the universal round-trip promise conflicts with implicit DTSTART behavior.**  
   `RRULE:FREQ=DAILY;COUNT=1` is accepted. `buildRRule` supplies `time.Now()`, but `OrigOptions` and `Set.String()` omit that anchor. Reparse after the clock advances changes the occurrence. An immediate comparison can falsely pass within one second. Ignored-only sets also print empty text, which `RRuleSet` rejects. **Fix:** explicitly scope round trips by parser/context and implicit-anchor behavior, or authorize the necessary acceptance/output changes.

5. **Medium — data-model `parsedTime` output rule; FR-008: preserved TZIDs need output quoting.**  
   With a resolver, `DTSTART;TZID="Custom:East":20260101T090000` is accepted under the design. Concatenating `;TZID=` with the unquoted name prints an ambiguous content line; semicolons and commas cause similar problems. **Fix:** quote delimiter-containing TZID values when serializing, and test resolver round trips for all three delimiters. [RFC 5545 §3.1.1](https://www.rfc-editor.org/rfc/rfc5545#section-3.1.1)

6. **Medium — research R-6; data-model output rules; NFR-001: metadata serialization threatens existing DATE-TIME bytes.**  
   `RDATE;TZID=UTC:20260101T090000` currently prints `RDATE:20260101T090000Z`; the proposed TZID-form rule prints `;TZID=UTC`. Likewise, floating RDATEs currently print using their evaluation location, rather than retaining floating syntax. **Fix:** preserve existing DATE-TIME canonicalization explicitly; limit new spelling preservation to resolver names and approved DATE changes. Add UTC-TZID and floating controls.

7. **Medium — research R-8, “Range check in Lenient”: the justification overlooks `ROption`.**  
   `Parser{Lenient:true}.ROption` currently accepts a DATE-start rule with `BYHOUR=25`; rejection happens only if callers subsequently invoke `NewRRule`. Adding a range check before clearing therefore narrows acceptance at this exported entry point. **Fix:** distinguish option parsing from rule construction and preserve its legacy behavior, or name this additional exception.

8. **Medium — research R-8: clearing BY parts does not guarantee midnight-only occurrences.**  
   A DATE DTSTART with `FREQ=HOURLY;COUNT=2;BYHOUR=9` becomes an unrestricted hourly rule after clearing BYHOUR: occurrences are midnight and 01:00, contrary to R-8’s assertion that occurrences are dates at midnight. MINUTELY and SECONDLY have the same issue. **Fix:** specify these combinations explicitly and test them; avoid silently broadening D19 into another evaluation change.

9. **Medium — parser API contract; C-001; AGENTS.md hard rule 3: adding a Parser field breaks positional callers.**  
   Existing external `rrule.Parser{true}` literals stop compiling after `Resolver` is added. The documented ROption exception does not cover Parser, and comparability analysis does not address this break. **Fix:** obtain explicit approval for this source incompatibility and document keyed-literal migration, or revise the API shape.

Checked and sound: the leap-second evaluation copy plus an explicit empty-rule flag can avoid both Go’s second-60 normalization and the unreachable-set loop; immutable metadata and iterator-local copies can preserve concurrent iteration; the interleaved benchmark and golden sensitivity-check approaches are appropriate.

No files changed. Focused tests could not run because the sandbox denied creation of `/tmp/go-build…`; findings above are based on source inspection and existing test assertions.