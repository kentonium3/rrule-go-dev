# 19: Findings from the v1.13.0 release review

**Status: merged (rrule-go-dev#33) and released in v1.13.0 on 2026-12-16.**

Kitty-light patch to dev main before v1.13.0 is ported (Kent, 2026-12-16, decision D44: hold
kentonium3/rrule-go#52 and fix items 1 to 3). Source: CodeRabbit's review of #52.

## 1. Deduplicated BY lists stop following the caller's slices (regression)

**Chain:** a BY list with a repeated value, and a rule whose option slices the caller still holds
(`NewRRule(r.OrigOptions)`, or the slice the caller passed), and a write into that slice after
`NewRRule`.

**v1.12.2:** BYSETPOS, BYMONTH, BYYEARDAY, BYEASTER and BYWEEKNO alias the option slices. A write
changes both `String()` and the occurrences. The other evaluation lists (BYMONTHDAY, its negative
values, plain and numbered BYDAY) were already private copies.

**v1.13.0 candidate:** `buildRRule` deduplicates those five into new slices when a value repeats, so
`String()` follows the write but evaluation doesn't.
- Reproduced: `MONTHLY;COUNT=2;BYMONTH=1,1` from 2027-01-01, copy built with
  `NewRRule(r.OrigOptions)`, element 0 set to 2. v1.12.2 gives Jan and Feb 2027; the candidate gives
  Jan 2027 and Jan 2028.
- **Likelihood:** low. It needs a repeated value and a write after construction. But the 1.13.0
  changelog promises this sharing "as before".

**Fix:**
- **`buildRRule`:** the five lists alias the option slices again, exactly as in v1.12.2.
- **`initIterator`:** `evaluationRule` reduces the five lists with `evaluationList` before the first
  rebuild. When nothing is removed, the iterator evaluates `r` itself and allocates nothing.
- **When something is removed:** the iterator points `ii.rrule` at a private copy of the `RRule`
  struct. The reduced lists are new slices, bounded by the range of valid values. This applies only
  to rules with a repeated value or a BYEASTER offset that can never apply.
- **Effect:** evaluation sees the slices as they are when the iterator is built, which is what
  v1.12.2 did for any write made before iteration. Writing during iteration was never safe and
  stays unsupported.
- **The other lists:** BYMONTHDAY and BYDAY keep their construction-time dedupe, because they were
  never shared.

**Cost:**
- **Each iterator:** one scan over each non-empty list of these five (a single value outside BYEASTER
  is skipped), charged every 1024 values. A list that needs no reduction allocates nothing.
- **The `rIterator` size class:** unchanged. No field is added; the copy hangs off `ii.rrule`.
- **Measured:** `BenchmarkCancellation`, `BenchmarkIterator`, `BenchmarkSetIterator` and
  `BenchmarkDSTAnnualBysetpos` against dev main, 6 runs each: B/op and allocs are identical on every
  case, and the time geomean is -0.5%. The single-case swings, from -12% to +20%, go both ways on
  rules this change doesn't touch: the binary-layout effect recorded in kentonium3/rrule-go#50.

**Test (red on the candidate, green on the fix):** the reproduction above, for each of the five
lists, with `String()` and `All()` matching a rule built fresh from the written values. Plus:
duplicates still cost what one value costs (the existing `TestDistinctInts…` and FR-009 tests).

## 2. `Count` wraps on 32-bit platforms

`countOccurrences` adds to an `int`. On a 32-bit platform, a schedule with more than 2^31-1
occurrences (a SECONDLY rule with UNTIL about 68 years out) wraps to a negative count with a nil
error.

**Fix:** stop at `maxInt` and return a new unexported error, "occurrence count overflows int",
through both `Count` methods. The exported API is unchanged.

**Test:** an internal test drives `countOccurrences` with a stub `Next` and a lowered limit, so it
runs fast on 64-bit too.

## 3. `AfterN` doc

The doc says "Times are compared at second precision, as After does". `After` doesn't truncate
`dt`: occurrences are whole seconds, but `dt` is compared as given, so `AfterN(09:00:00.5, 1, true)`
skips an occurrence at 09:00:00.

**Fix:** say that, on `RRule.AfterN` and `Set.AfterN`.

## Gates

- test, race, vet, gofmt, Go 1.16.15;
- FuzzIterate and FuzzIterateZoned for 60 s each;
- comparator 12;
- the standalone BYSETPOS release benchmark;
- `BenchmarkCancellation` short cases: B/op and allocs equal to dev main.

Pre-merge review by Codex on the diff.

## Post-plan review (Codex, 2026-12-16; implementer Claude Opus 5.5)

Codex returned NO-GO with two findings. Both are fixed in the implementation.

1. **High: setup scan can't be cancelled.** Moving the reduction into iterator setup adds work that
   is proportional to the list and that a cancellation can't interrupt.
   - **Fix:** `evaluationList` charges the stop signal every 1024 values at site `dedupe`. A stop
     there halts the iterator before the first rebuild. `TestRepeatedListSetupIsCharged` cancels at
     the second poll and expects no value and `context.Canceled`.
   - **Storage:** bounded by the range of valid values (at most 749 ints), not by the length of the
     list. It uses a fixed `seen` array, not a map.
   - **Exception:** a value no parser or `NewRRule` accepts can only come from a later write. Such a
     list falls back to `uniqueInts`, so the value is kept as a filter that never matches.
2. **Low: two FR-009 tests inspected the rule's lists.** `TestDuplicateByValuesCostOneValue` and
   `TestByeasterOutOfReach` now check the iterator's reduced lists, and check that the rule's own
   lists are still as given.

**Count:** follows the boundary Codex asked for. Exactly the limit is a count; one more is
`errCountOverflow`. Both `Count` methods return the helper's result directly. The test runs on
amd64 and, for this subset, with `GOARCH=386`.

## Pre-merge review (Codex, 2026-12-16)

APPROVE. One low finding: the Cost section still described the plan rather than the
implementation. It is corrected above.
