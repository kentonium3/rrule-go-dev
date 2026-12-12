# Post-plan review 2

- **Date:** 2026-12-12
- **Reviewer:** Codex CLI, model `gpt-6.1-sol`, read-only, inspecting source only
- **Scope:** checking the review 1 dispositions (commit 20add6f), plus any new problems

## Findings and dispositions

| # | Severity | Finding | Disposition |
|---|---|---|---|
| 1 | High | The metadata couldn't tell a DATE with a loadable TZID from one without a TZID | Fixed: `hasTZID` added to the metadata, with a precise output table in data-model.md and a test holding both forms in one set |
| 2 | Medium | Resolver-backed DATE output, and D25's DATE classification, didn't round-trip | Fixed: resolver DATE values are written with the name as read, and D25 uses the same classification as output |
| 3 | Medium | Precedence between the leap-second rule and DATE-start ignoring was unspecified | Fixed: the DATE-start step runs first; tests cover the case in both modes |
| 4 | Medium | The data model still said TZID and VALUE appear at most once | Fixed: the invariant was replaced with today's handling |
| 5 | Medium | The round-trip scope needs Kent's confirmation, and spec story 3.3 still says "every accepted set" | R-10 now points to R-10a. The spec wording changes once Kent confirms (card R10a) |

The reviewer judged the move of DATE-start ignoring to evaluation sound against the source:
inline, separate and shared DTSTART all carry the metadata; option copies and UNTIL rebuilds keep
it; `Set.RRule` propagates it; and public `DTStart` deliberately clears it. Lifecycle tests are
added for these paths.

## Review 1 verdicts (reviewer)

Resolved: 3, 5, 6, 7, 8. Partial: 1, 2 and 4, now addressed by findings 1, 4 and 5 above.
Pending approval: 9 (D26).

## Reviewer output (verbatim)

1. **High — R-6 / data model: missing TZID-presence metadata.** R-6 now requires DATE output only when “read without a TZID,” but the [metadata design](/home/kgale/repos/rrule-go-dev/kitty-specs/calendar-text-interop-01M9KNSV/data-model.md:18) stores `tzid` only for resolver-supplied locations. It cannot distinguish DATE values with a loadable TZID from those using the same default location. Example: with Denver DTSTART, `RDATE:20180223` and `RDATE;VALUE=DATE;TZID=America/Denver:20180223` have identical proposed descriptors but require different output. **Fix:** retain an independent `hasTZID` flag; test both together.

2. **Medium — [R-6](/home/kgale/repos/rrule-go-dev/kitty-specs/calendar-text-interop-01M9KNSV/research.md:159): resolver-backed DATE fallback breaks round trips.** Resolver names are preserved only for DATE-TIME; DATE with TZID falls back to `Location().String()`. If `Custom` resolves to `time.FixedZone("Internal", 3600)`, `RDATE;VALUE=DATE;TZID=Custom:20260102` prints an unresolvable `TZID=Internal`. Under D25(b), converting DATE EXDATE to DATE-TIME also loses whole-date exclusion on reparse. **Fix:** specify resolver-backed DATE output explicitly, and align D25’s DATE classification with serialization.

3. **Medium — [R-8 versus R-9](/home/kgale/repos/rrule-go-dev/kitty-specs/calendar-text-interop-01M9KNSV/research.md:213): precedence is unspecified.** For DATE DTSTART plus `FREQ=DAILY;COUNT=2;BYSECOND=60`, R-8 requires ignoring BYSECOND and producing two dates; R-9’s unconditional “only 60” flag requires no occurrences. **Fix:** discard DATE-start time parts before leap-second filtering/empty detection. Add this cross-case in both modes, including rebuilds.

4. **Medium — [data-model invariant](/home/kgale/repos/rrule-go-dev/kitty-specs/calendar-text-interop-01M9KNSV/data-model.md:14): repeated parameters remain forbidden.** “TZID and VALUE each appear at most once” contradicts revised R-4 and the API contract. Implementing that invariant would still reject `TZID=UTC;TZID=UTC`. **Fix:** remove uniqueness; retain ordered legacy processing.

5. **Medium — [R-10a](/home/kgale/repos/rrule-go-dev/kitty-specs/calendar-text-interop-01M9KNSV/research.md:267): acceptance scope remains inconsistent.** R-10a narrows round trips, but spec story 3.3/FR-011 and R-10 still require every accepted set. `RRULE:FREQ=DAILY;COUNT=1` remains a counterexample. **Fix:** obtain the stated confirmation and update all acceptance/test wording. D24, D25 and D26 also remain open decisions affecting acceptance.

The DATE evaluation move otherwise fits the source: inline/separate/shared parsing carries metadata; option copies and `Until` rebuilds preserve it; `Set.RRule` propagates it; public `DTStart` deliberately clears it. Timesets, BYSETPOS, reachability guards and initial filters use internal fields, not `OrigOptions`. Add lifecycle regressions for these paths, especially restoring BYHOUR behavior after public `DTStart`.

| Review 1 # | Verdict | Revised text / remaining gap |
|---|---|---|
| 1 | Partial | R-6 says DATE only “without a TZID”; metadata cannot encode that distinction (finding 1). |
| 2 | Partial | R-4 preserves repeats; data-model uniqueness contradicts it (finding 4). |
| 3 | Resolved in design | R-8 keeps time parts in `ROption`/`String()`, preserving BYSETPOS’s companion. |
| 4 | Partial | R-10a supplies appropriate exclusions, but confirmation and acceptance alignment remain outstanding. |
| 5 | Resolved in design | [R-5](/home/kgale/repos/rrule-go-dev/kitty-specs/calendar-text-interop-01M9KNSV/research.md:128) explicitly quotes `;`, `:` and `,`. |
| 6 | Resolved in design | R-6 explicitly retains legacy UTC-TZID and floating output. |
| 7 | Resolved in design | R-8 preserves parsing and defers existing range rejection to `NewRRule`. |
| 8 | Resolved in design | R-8 explicitly specifies unrestricted sub-daily behavior after ignoring parts. |
| 9 | Pending approval | [R-5/D26](/home/kgale/repos/rrule-go-dev/kitty-specs/calendar-text-interop-01M9KNSV/research.md:132) identifies the break; raising a decision does not resolve it. |

Source inspection only; no Go commands run and no files changed.