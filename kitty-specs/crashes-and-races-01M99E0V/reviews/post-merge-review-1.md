# Post-merge review 1

- Scope: the complete consolidated diff `b8c1142..971f53c` on `fix/crashes-and-races`.
- Reviewer: Codex (`gpt-6.1-sol`), read-only, different vendor from implementer `claude-opus-5-5`, 2026-12-08.
- Final answer unedited; dispositions at the end.

---

VERDICT: REJECT

1. **Minor — `rruleset.go:174`, `spec.md:114`: an unlisted compatibility change extends beyond year-0 DTSTARTs.** A dates-only `Set` containing two `RDate(time.Time{})` entries returns two zero instants on v1.11.0 and one now. This follows directly from the changed deduplication predicate; no year-0 DTSTART is involved. The correction is sound, but the golden corpus and allowed exceptions omit it. **Fix:** add this regression and golden case, explicitly account for zero-instant deduplication independently of DTSTART, and qualify `CHANGELOG.md:19`’s unchanged-behavior claim. Real-world likelihood is very low.

2. **Minor — `spec.md:101`, `rrule_year0_test.go:268`: the reference guarantee still overlooks the absolute calendar horizon.** With YEARLY, INTERVAL=9000, COUNT=2 and explicit UNTIL in year 9999, a year-0 rule can return years 0 and 9000; its translated year-2000 reference stops before year 11000. Limiting comparison to 64 occurrences does not resolve this. `TestYear0Horizon` checks the default approximately 292-year horizon, rather than the separate year-9999 test promised by the plan. **Fix:** restrict the reference guarantee to the shared calendar range and add explicit year-9999 exhaustion tests. This requires unusually large intervals or distant matches.

3. **Minor — `docs/limitations.md:3`, `docs/usage.md:77`: release descriptions disagree.** Limitations describes v1.11.0 while newly claiming year-0 support; usage says “Since v1.11.1” while the changelog identifies these changes as Unreleased. **Fix:** describe the development implementation and mark the fixes as unreleased changes targeting v1.11.1.

4. **Minor, known authorized cleanup — mission `status.json:42,79` and `status.events.jsonl:20,31,42`.** These five `feedback_path` values retain absolute home-directory paths. **Fix:** apply the already-authorized repository-relative scrub before the PR. No additional prohibited paths, private material, session/chat identifiers, coordination traffic or closing keywords were found.

5. **Nit — `reviews/post-plan-review-1.md:10` and subsequent finding paragraphs.** The complete diff fails `git diff --check` on trailing whitespace in this historical review record. **Fix:** remove trailing whitespace if preserving the record permits formatting normalization.

Checks found clean:

- The combined `Set.Iterator` correctly sorts independent copies and maintains iterator-local deduplication state. Exclusions and inclusive/exclusive query boundaries remain sound.
- No remaining iteration-time write to shared `RRule` or `Set` state was found across `rrule.go`, `rruleset.go`, `str.go`, `util.go` and civil-time helpers. Mutable buffers and caches belong to individual iterators; shared timesets and calendar masks are read-only.
- FR-001–007 and SC-001–003 have implementation and supporting coverage. Year-table initialization, BYSETPOS, subsequent year rebuilds and zero-instant handling are sound. Zoned year-0 paths were inspected; the new reference tests cover UTC.
- Exported identifiers, fields and signatures remain compatible. No dependencies were added; Go 1.16 compatibility is preserved, with fuzz code correctly guarded.
- Recorded combined-tree evidence passes test, race, vet, minimum-Go and golden checks. NFR-001/SC-004 evidence passes its corpus, subject to finding 1.
- Independently recomputed benchmark medians satisfy NFR-002: Set +1.07%; worst RRule case +6.74%.
- Set serialization after iteration retains caller order as intended. README attribution, modified-copy notice and LICENSE remain intact.
- Independent model reviews and the retrospective are recorded.

Tests and golden execution were assessed from committed evidence, not rerun because they create files. Read-only formatting checks passed. No files were changed.
---

## Dispositions (2026-12-08)

All five findings were accepted and fixed on `fix/crashes-and-races`. No library code changed.

1. A dates-only set with two RDATEs at the zero instant is now tested (`TestZeroInstantOccurrence/set dates only`) and is a listed golden row (`zero-instant-rdate-twice`: v1.11.0 returned the instant twice). The changelog entry now covers any two sources, and a dated spec clarification records it as a third intended difference.
2. New `TestYear0CalendarHorizon` gives exact dates for year-0 rules that reach years their year-2000 reference cannot (YEARLY INTERVAL=9000, YEARLY INTERVAL=9999 to 9999-12-31, MONTHLY INTERVAL=119987). A dated spec clarification limits the reference comparison to the shared calendar range.
3. `docs/limitations.md` and `docs/usage.md` now describe the changes as Unreleased, planned for v1.11.1.
4. The absolute `feedback_path` values were rewritten to their repository-relative paths in a separate commit, as authorized by Kent's decision D7.
5. The trailing double spaces in `reviews/post-plan-review-1.md` (Markdown hard breaks in the verbatim review) are now backslash hard breaks, which render the same; this record was written without trailing spaces.

Gates rerun (`evidence/post-merge/gates.txt`, all exit 0) and the golden comparison (`evidence/post-merge/golden.txt`: 8 listed changes in corpus-year0, 0 failures, all doctorings detected). The fixes are tests, corpus rows and documentation only, so no second review was run.
