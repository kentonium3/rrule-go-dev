# Post-merge review 1

- Scope: the complete consolidated diff `main...feat/calendar-text-interop` (library, tests, docs, repro; planning files excluded), consolidation commit 5bfb4f0.
- Reviewer: Codex (`gpt-6.1-sol`), read-only, different vendor from implementer `claude-opus-5-5`, 2026-12-12.
- Fixes reviewed in five further rounds by the same reviewer; each round's answer is below, unedited apart from local links, replaced by their repository-relative paths.

---

## Round 1: full diff

1. **Major — `rruleset.go:70`: DATE serialization changes occurrences after an inline DTSTART round trip.**

   Parse these lines through `Parser.RRuleSetFromLines`, with `America/New_York` as the default location, in either mode:

   ```text
   RRULE:FREQ=DAILY;COUNT=1;DTSTART=20260101T090000Z
   RDATE;VALUE=DATE:20260102
   ```

   The RDATE initially means midnight New York (`05:00Z`). The inline DTSTART sets the Set’s anchor to UTC without changing the date parser’s default location. `String()` then emits a separate UTC DTSTART property and the bare DATE RDATE. Reparsing with the same parser and default location reads that RDATE at `00:00Z`, violating FR-011. Changing a parsed Set’s DTSTART zone through `DTStart` exposes the same serialization assumption.

   **Suggested fix:** preserve the DATE value’s parsing context when emitting the anchor and dates—for example, retain the inline anchor representation where promoting it changes date interpretation. Add regression coverage without silently changing legacy occurrences.

2. **Major — `str.go:1170`: Slice-based unfolding performs quadratic allocation on accepted input.**

   Pass `RRuleSetFromLines` a slice beginning with `"X-IGNORED:"`, followed by 100,000 elements containing `" "` plus 74 ASCII characters. Every continuation executes `+=` against the entire accumulated logical line. Approximately 7.5 MB of input therefore causes roughly 370 GB of cumulative string copying before the ignored property produces an empty Set. This creates a CPU and allocation denial-of-service path when callers split untrusted calendar text into physical lines. Both modes and the `StrSliceToRRuleSet*` wrappers are affected; string-based unfolding uses amortized buffer growth.

   **Suggested fix:** accumulate continuation fragments in a reusable byte buffer or `strings.Builder`, materializing each logical line once. Cover the continuation branches at both lines 1170 and 1178.

SUMMARY: 0 blocker, 2 major, 0 minor, 0 nit
## Fix review round 1

VERDICT: REJECT

1. **Major — `rruleset.go:82`: the date-time fallback can produce text that cannot reparse.**

   Parse with `defaultLoc = time.FixedZone("InternalEast", -5*3600)`:

   ```text
   RRULE:FREQ=DAILY;COUNT=1;DTSTART=20260101T090000Z
   RDATE;VALUE=DATE:20260110
   ```

   `String()` now emits `RDATE;TZID=InternalEast:20260110T000000`. Reparsing with the same parser and default location fails because `InternalEast` cannot be loaded. Likewise, a resolver-backed DATE RDATE loses its inherited resolver alias when `DTStart` or `RRule` replaces the anchor.

   **Suggested fix:** preserve the date’s parsing context or resolver identity when selecting the fallback. Do not assume `Location.String()` is resolvable. Add fixed-zone and resolver-backed anchor-replacement regressions.

2. **Minor — `rruleset.go:76`: pointer identity unnecessarily discards DATE form for equivalent locations.**

   Parse the same input using `time.LoadLocation("Etc/UTC")` as `defaultLoc`. The RDATE location differs by pointer from the inline DTSTART’s `time.UTC`, so output becomes:

   ```text
   RDATE;TZID=Etc/UTC:20260110T000000
   ```

   Keeping `RDATE;VALUE=DATE:20260110` would preserve the instant and text on reparse. This unnecessarily violates FR-009; the new test covers shared pointers but misses equivalent locations.

   **Suggested fix:** allow DATE when interpreting its nominal date under the written anchor preserves its instant and relevant civil-date semantics, rather than requiring pointer equality.

Inspection only; Go was not run. No additional findings in the unfolding change or the DATE EXDATE branch itself.
## Fix review round 2

VERDICT: REJECT

1. **Major — `rruleset.go:81`: UTC fallback changes DATE EXDATE matching.**

   Parse with `Asia/Tokyo` as `defaultLoc`, in either mode:

   ```text
   RRULE:FREQ=DAILY;COUNT=1;DTSTART=20260101T090000Z
   RDATE;VALUE=DATE:20260110
   EXDATE;VALUE=DATE:20260110
   ```

   Initially, the RDATE is January 10 midnight Tokyo and is excluded. Serialization writes `RDATE:20260109T150000Z`, while keeping `EXDATE;VALUE=DATE:20260110`. After reparsing, the RDATE’s civil date is January 9, so the iterator admits the previously excluded occurrence. Preserving the instant alone is insufficient because exclusions inspect each occurrence’s civil date.

   **Suggested fix:** preserve both the RDATE’s instant and its civil-date exclusion behavior when selecting its serialized representation. Retain a resolvable original zone or use a set-level serialization strategy that preserves the parsing context. Add positive-offset regressions with DATE EXDATEs on both the original and UTC dates, including anchor replacement through `DTStart` and `RRule`.

2. **Major — `rruleset.go:81`: UTC fallback can emit an unparseable negative year.**

   Parse with `defaultLoc = time.FixedZone("East", 3600)`:

   ```text
   RRULE:FREQ=DAILY;COUNT=1;DTSTART=20260101T090000Z
   RDATE;VALUE=DATE:00000101
   ```

   The accepted RDATE represents year 0, January 1 midnight at UTC+1. Its UTC representation is year −1, December 31 at 23:00. HEAD emits:

   ```text
   RDATE:-00011231T230000Z
   ```

   `strToTimeInLoc` cannot parse that signed year, violating the round-trip requirement. The new tests cover modern dates only, so they miss this boundary; the comment promising that the fallback always reads back is also inaccurate.

   **Suggested fix:** handle UTC conversions outside the parser’s four-digit year range using a representation that retains the original date and zone context. Add a year-0 positive-offset regression.

Inspection only; Go was not run. No additional findings in `elementLines`, its allocation test, or the unfolded EXRULE/TZID fuzz exemption.
## Fix review round 3

VERDICT: REJECT

1. **Major — `rruleset.go:94`: equivalent instants can still change DATE EXDATE matching.**

   Concrete input and setter sequence:

   ```go
   k, _ := time.LoadLocation("Pacific/Kiritimati")
   a, _ := time.LoadLocation("Pacific/Apia")
   p := Parser{}
   s, _ := p.RRuleSetFromLines([]string{
       "RDATE;VALUE=DATE:20111230",
       "EXDATE;VALUE=DATE:20111230",
   }, k)
   s.DTStart(time.Date(2026, 1, 1, 9, 0, 0, 0, a))
   ```

   Initially, the RDATE is December 30 midnight in Kiritimati and is excluded. Apia skipped December 30, 2011. Go normalizes midnight on that date in Apia to **December 29 midnight**, which represents the same instant as the Kiritimati value.

   Consequently, `readsBackAsDate` returns true and serialization keeps both values as DATE. Reparsing with the same parser and default location uses the emitted Apia DTSTART’s zone. The RDATE now has civil date December 29, while the EXDATE still excludes nominal December 30. An empty occurrence set gains an occurrence.

   This requires an anchor-zone replacement involving a skipped date, so likelihood is low, but it changes occurrences using loadable zones; the accepted fixed-zone limitation does not apply.

   **Suggested fix:** when comparing different locations, require the reconstructed value to preserve both the instant **and `t.Date()`**. Otherwise use the existing zone-preserving fallback. Add this regression for both `DTStart` and `RRule` anchor replacement.

Both quoted round-2 examples are fixed. Inspection found no additional issues in continuation unfolding, its allocation test, or the fuzz exemption. Go was not run; no files were edited.
## Fix review round 4

VERDICT: REJECT

1. **Major — `rruleset.go:100`: the date-survival check misses normalization in the original zone.**

   Reverse the zones in the new regression:

   ```go
   a, _ := time.LoadLocation("Pacific/Apia")
   k, _ := time.LoadLocation("Pacific/Kiritimati")
   p := Parser{}
   s, _ := p.RRuleSetFromLines([]string{
       "RDATE;VALUE=DATE:20111230",
       "EXDATE;VALUE=DATE:20111230",
   }, a)
   s.DTStart(time.Date(2026, 1, 1, 9, 0, 0, 0, k))
   again, _ := p.RRuleSetFromLines(strings.Split(s.String(), "\n"), a)
   ```

   The original RDATE normalizes to **December 29 midnight in Apia**, so the nominal December 30 EXDATE does not exclude it. Kiritimati’s December 30 midnight represents that same instant. Both checks at line 100 therefore pass, and serialization retains DATE.

   Reparsing makes the RDATE’s civil date December 30, so the EXDATE now removes it: one occurrence becomes none. Replacing the anchor through `RRule` has the same problem. This requires a skipped original date and anchor-zone replacement; likelihood is low, but both zones are loadable.

   **Suggested fix:** compare the reconstructed `m.Date()` with the stored **`t.Date()`**, rather than `p.nominal`, while retaining `m.Equal(t)`. Add the reversed-zone regression for both setters.

Inspection only; Go was not run and no files were edited.
## Fix review round 5

VERDICT: APPROVE

No blocker or major findings in `git diff HEAD~5 HEAD`. The fixes, regression tests, and documentation are consistent with the requested behavior.

Inspection only; Go was not run and no files were edited.
## Dispositions

| Round | Finding | Disposition |
|---|---|---|
| 1 | DATE RDATE moved on reparse when the written DTSTART zone differs | Fixed in 4168ef2, refined in f766437, be0e2c2, ff48db6, ce1672a |
| 1 | Quadratic joining of continuation elements | Fixed in 4168ef2 (TestElementLinesContinuationsLinear) |
| fix 1 | Fallback named an unloadable zone; pointer check too strict | f766437 (equivalent-instant check kept; UTC fallback later withdrawn) |
| fix 2 | UTC fallback changed civil date for DATE EXDATE; negative year | be0e2c2: fallback is the v1.11.1 zone-preserving form. Remaining limit: a zone with no loadable name does not read back from that form, as in v1.11.1 (docs/limitations.md) |
| fix 3 | Skipped date in the DTSTART zone | ff48db6 |
| fix 4 | Skipped date in the reading zone | ce1672a |
| fix 5 | APPROVE | — |

The content-line fuzz test also found, during the fix work, that its EXRULE exemption was checked before unfolding; fixed in f766437 with the input kept as a seed.
