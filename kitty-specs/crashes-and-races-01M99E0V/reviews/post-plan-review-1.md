# Post-plan review 1

- **Reviewer:** Codex `gpt-6.1-sol`, run read-only on 2026-12-07.
- **Implementer and planner:** `claude-opus-5-5`. The two are different vendors.
- **Artifacts reviewed:** spec, plan, research, data-model and quickstart, at commit `4bf2e04`.
- **Result:** 7 findings: 1 high, 5 medium, 1 low.

## Codex's findings (final answer, verbatim)

1. **High — The rebuild fix leaves an explicit UNTIL sentinel bug affecting year-0 rules.**  
   **Evidence:** `rrule.go:184–189` treats `Until.IsZero()` as absent; `str.go:146–147` also omits it from serialization. Go’s zero instant is **year 1**, not year 0. Thus `DTSTART:00001231T000000Z` with `FREQ=DAILY;UNTIL=00010101T000000Z` receives the default approximately 292-year horizon and continues beyond January 1. The proposed `built` flag cannot change this. This rare boundary case violates FR-002’s translated-reference guarantee.  
   **Change:** Add this regression and explicitly resolve its scope before implementation. Parsed UNTIL presence can be distinguished through existing parse metadata; preserve the documented meaning of a programmatic zero-valued option.

2. **Medium — Set deduplication fails when a year-0 series crosses the zero instant.**  
   **Evidence:** `rruleset.go:157,167` uses `lastdt.IsZero()` to mean “no previous occurrence.” With a DAILY rule starting `00001231T000000Z`, `COUNT=3`, and `RDATE:00010101T000000Z`, the RRULE and RDATE copies of January 1 both pass that condition. Copying the date slices does not fix this.  
   **Change:** Add a crossing-year regression and decide explicitly whether to include this correction. An iterator-local `haveLast` boolean removes the collision without changing the API.

3. **Medium — The reference property needs explicit limits and reconciliation with the spec.**  
   **Evidence:** `research.md:43–48` correctly excludes BYEASTER, but spec acceptance scenario 1.3 and FR-002 require the translated comparison for every accepted rule. `plan.md:98–100` also includes BYEASTER in its reference-comparison description. Separately, `rrule.go:752–760,866` enforces an absolute year-9999 horizon, which does not translate by 400 or 2000 years. Large intervals or distant matches can therefore exhaust the reference first.  
   **Change:** Define the oracle for UTC, non-BYEASTER cases within a common bounded evaluation window; translate explicit UNTIL values too. Use independent expected BYEASTER dates and separate horizon tests. Year 2000 is otherwise a valid reference: BYWEEKNO/WKST, BYYEARDAY, numbered BYDAY and BYSETPOS preserve the Gregorian repetition.

4. **Medium — The golden pass rule underspecifies permitted changes within overridden rows.**  
   **Evidence:** `plan.md:128–129` requires overridden year-0 rows only to match the R-2 reference, which defines occurrence comparison. The driver separately records `String`, `Error`, `Nonconforming` and `Exhausted` (`docs/repro/09-parser-conformance/driver/main.go:61–69`). A row-level exception must not accidentally exempt those fields.  
   **Change:** Specify field-level expectations: parsing still succeeds, serialization stays identical unless explicitly justified, errors disappear only where expected, and exhaustion matches the bounded oracle. Include doctored overridden rows in sensitivity checks. The two parser variants reference APIs present in the cached v1.11.0 source; execution verification was blocked by the read-only filesystem’s refusal to create Go’s temporary build directory.

5. **Medium — Computing expectations on the shared Set can hide its sorting race.**  
   **Evidence:** `plan.md:105–109` compares concurrent calls with a single-goroutine result without specifying fixture isolation. That preliminary call sorts the shared arrays (`rruleset.go:146,153`). Subsequent sorting of already sorted arrays need not perform swaps, so the concurrency test can expose only `RRule.len`, masking the Set defect.  
   **Change:** Compute expectations from a separately constructed fixture. Start workers together against fresh, unsorted shared dates, and isolate a Set-without-RRULE case. Explicitly include the spec’s shared-RRULE scenarios: direct iteration alongside Set iteration, and two Sets sharing one rule.

6. **Medium — The quickstart’s writer-only lock does not synchronize iteration.**  
   **Evidence:** `quickstart.md:6–7` starts unlocked readers, while lines 14–15 lock only `RDate`. Readers must acquire the same lock for that mutation to be synchronized. This is a readily copied unsafe example.  
   **Change:** Demonstrate an `RWMutex`, holding `RLock` throughout each query or iterator’s consumption and `Lock` around setters.

7. **Low — The quickstart’s order check passes even with the current bug.**  
   **Evidence:** `quickstart.md:10–12` saves `before := set.GetRDate()`, but `rruleset.go:97–98` returns the backing slice. Current iteration sorts both the saved view and the getter’s view, so `DeepEqual` remains true.  
   **Change:** Clone the slice before iteration, and require independent snapshots in the planned getter-order tests.

VERDICT: 7 findings (1 high, 5 medium, 1 low)
## Dispositions (claude-opus-5-5, 2026-12-07)

Findings 1 and 2 were reproduced on v1.11.0 before they were dispositioned:
- `DTSTART:00001231T000000Z` with `FREQ=DAILY;COUNT=3` and `RDATE:00010101T000000Z` gives 0001-01-01
  twice.
- `DTSTART:00001231T000000Z` with `FREQ=DAILY;UNTIL=00010101T000000Z` runs past its UNTIL.

1. **UNTIL at Go's zero instant: out of scope, documented as a known limit (research R-7).**
   - `Until.IsZero()` and `Dtstart.IsZero()` are the documented options-level meaning of "not set".
     They affect only the single instant 0001-01-01T00:00:00Z UTC, which is not a year-0 DTSTART,
     so it is not in #27's scope.
   - Fixing it would change what a zero option means, or carry presence through parse metadata.
     The design guardrails rule that out for so exotic a case.
   - The effect is a rule without that bound, not a panic or a hang: iteration stays lazy.
   - The limit goes into `docs/limitations.md`, and the year-0 reference comparison excludes UNTIL
     and DTSTART values at that instant.
2. **Set deduplication at the zero instant: in scope.**
   - It is wrong output for a year-0 series that crosses into year 1.
   - The fix is iterator-local state, with no change to the API or to option meaning.
   - The same `IsZero` sentinel guards `rIterator`'s order check (`iterator.last`). It is replaced
     the same way, with a `haveLast` flag local to each iterator (research R-8).
3. **Accepted.** The reference comparison is defined for UTC rules without BYEASTER, with explicit
   UNTIL values translated as well, and is compared over a common bounded window (the first 64
   occurrences, or exhaustion before then). BYEASTER rows get hand-computed dates, and the year-9999
   horizon gets separate tests. Spec scenario 1.3 and FR-002 receive a dated clarification. The plan
   text that listed BYEASTER under the reference comparison is corrected.
4. **Accepted.** The golden pass rule now sets field-level expectations for overridden year-0 rows:
   - parse success and `String()` are unchanged;
   - `Error` may disappear only for rows that panicked or failed on v1.11.0;
   - `Nonconforming` is unchanged;
   - the occurrences and `Exhausted` match the reference.
   Doctored overridden rows are added to the sensitivity checks.
5. **Accepted.**
   - Expected results come from a separately constructed fixture.
   - Workers start together, behind a barrier, against fresh unsorted dates.
   - The tests add a Set without an RRULE, direct iteration of a shared RRule alongside iteration of
     the Set, and two Sets sharing one RRule.
6. **Accepted.** The quickstart shows an `RWMutex`. Readers hold `RLock` for the whole query or
   iterator consumption, and setters take `Lock`.
7. **Accepted.** The quickstart and the set-order tests clone the slices before iteration.
