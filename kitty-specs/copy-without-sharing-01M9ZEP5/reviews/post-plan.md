# Post-plan review: Copy or revise without sharing state

- **Reviewer**: Codex CLI 0.171.0, model gpt-6.1-sol, read-only sandbox (`codex exec -s read-only`),
  2026-12-16. Not the implementing model (Claude Opus 5.5).
- **Artifacts reviewed**: spec.md, plan.md, research.md, data-model.md, contracts/api.md, the brief,
  and the library source they describe.
- **Dispositions**: all nine findings accepted; see plan.md "Post-plan review dispositions". The
  lead signed off the revised API on 2026-12-16.

## Findings as reported

1. **Major — plan D-3 / API revision example: implicit DTSTART changes on rebuild.** When `OrigOptions.Dtstart` is zero, `Clone` preserves the effective start, but `NewRRule(clone.OrigOptions)` chooses a fresh `time.Now()`, moving occurrences and the default UNTIL horizon. This affects ordinary constructor-defaulted rules. Document the distinction and populate `opt.Dtstart = r.GetDTStart()` when zero in the revision recipe; test it.

2. **Major — plan tests 9 / differential bounds.** “COUNT or UNTIL so All is bounded” does not establish a practical work bound. A never-matching COUNT rule can scan the roughly 292-year default horizon; dense SECONDLY rules with distant UNTIL can produce enormous output. Mutations can introduce these cases too. Require explicit short horizons, bounded output, fixed starts, deterministic mutation ordering, and a timeout around potentially expensive drains. `Between` alone does not bound work inside `Next`.

3. **Major — plan test 12 / AGENTS.md hard rule 3: missing direct release comparison.** Comparator 12 compares against v1.11.1 with historical overrides; the self-differential compares a candidate with its own clone. Neither directly establishes byte identity with v1.12.2 as required. Retain comparator 12, but add a pinned v1.12.2 comparison, classifying concurrent missions’ approved differences separately.

4. **Minor — plan D-3, research R-3 / revision boundaries.** The statement that metadata preservation follows “the same rule the setters apply” is false: direct assignment of the same instant and location preserves metadata, whereas public setters explicitly clear it—even for the identical value. Replacing only DTSTART on a DATE/DATE rule can also leave DATE-TIME DTSTART with DATE UNTIL: `NewRRule` accepts it, but strict text reparsing rejects it. Document these existing boundaries and test changed values, changed location pointers, and DATE-to-subdaily revisions, where time BY lists remain ignored. An option editor is unnecessary unless automatic normalization becomes a requirement.

5. **Minor — plan tests 1, 2, 6 / missing decisive fixtures.** D-1 correctly rejects rebuilding, but the tests omit explicit cases with independently reassigned `OrigOptions`/`Options`, plus assertions on the effective default UNTIL. Also, `Set.RRule(clone)` exercises its rule-mutating branch only when the clone’s `OrigOptions.Dtstart` is zero and the destination set has DTSTART. Add fixtures that guarantee these conditions.

6. **Minor — plan tests 2, 8 / spare-capacity evidence.** Appending to a returned slice does not immediately change the other slice’s length, so an immediate public snapshot can miss shared storage. Use competing appends followed by observable read-back, and include empty non-nil slices with spare capacity. `reflect.Value.Pointer()` works on unexported slice fields in Go 1.16; pointer inequality is appropriate for populated slices, but zero-capacity empty slices need nil/length/capacity assertions instead.

7. **Minor — spec’s public-surface requirement / plan tests 8–10.** After M1 detaches private evaluation slices, some private-slice mutants cannot be exposed through public mutations. The plan acknowledges this, but that conflicts with the stated public-surface-only requirement. Explicitly approve the structural exception. Also define separately compiling mutants: deleting one line inside shared `cloneOptions` affects both option containers, rather than independently proving all 20 cases.

8. **Minor — plan test 5 / concurrency evidence.** Goroutines may finish before cloning and mutation occur, making the race test weak. Coordinate iterator startup and clone mutation with barriers; mutate exported slices before invoking setters that could detach them, then resume iteration and verify the recorded sequence. Cover both rules and sets.

9. **Minor — contracts/api.md, `Set.Clone` comment.** “Changing either never changes … the RRULE set holds” overpromises: changing the original set’s DTSTART still changes its original rule and other sets sharing that rule. Say that changing the **clone** leaves the original set and original rule unchanged, with reciprocal isolation for the clone’s rule. The concurrency wording should also exclude concurrent exported-slice writes, not merely setters.

**Verified in source:** metadata is immutable after publication; setters allocate replacement metadata containers. The proposed field inventory covers current mutable state, including Weekday slices, timeset and set metadata lists. Struct copying preserves divergent option/evaluation state, empty rules and default horizons. No inherent Go 1.16, dependency or API-compatibility conflict was found. M1’s iterator-local field/helper needs no copying; its deduplication does not invalidate D-4’s `OrigOptions` sharing test.

**Not verified:** implementation, executable mutant sensitivity, race coverage, timings or golden results—the proposed code/tests are not present. This was source inspection only; no files were changed.
