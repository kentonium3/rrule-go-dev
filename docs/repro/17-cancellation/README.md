# Cancellation: differential against v1.12.2

Mission stop-evaluation adds `IteratorContext` and `BetweenContext` to `RRule` and `Set`
([#38](https://github.com/kentonium3/rrule-go/issues/38)), and dedupes the BY lists the iterator
evaluates. This program checks three things. Existing behaviour is unchanged from the published v1.12.2.
The new methods give exactly what the existing ones give when the context is never cancelled. And the
checks would notice the six faults the plan names.

## What it does

1. **Cases.** The program's own 24 fixtures, the fixture lists of repros 15 and 16, and 1,200 random
   cases (seed 17).
   - **Own fixtures:** the benchmark and brief rules, duplicate BY values, BYEASTER in and out of
     reach, DST gaps and folds, and sets.
   - **Imported fixtures:** the runner compiles a copy of each program with its `main` renamed and
     prints its `fixtures()`.
   - **Random rules:** every frequency in UTC, America/New_York, Europe/London, Pacific/Apia,
     Australia/Lord_Howe and America/Sao_Paulo, starting just before an offset change. They take
     small BY lists, a third of them with repeated values, and may add INTERVAL, BYEASTER, ordinal
     BYDAY or BYSETPOS. Each ends with COUNT, with UNTIL, or with neither (then drained to 2,000
     values). Half are sets with RDATEs, EXDATEs and DATE EXDATEs.
2. **Baseline.** `driver/common.go` with `driver/baseline.go`, built against the v1.12.2 module. For
   each case it prints `String()`, the first 2,000 values of `Iterator`, and `Between` over three
   windows from DTSTART (−5 to +2 days, +1 to +30 days, +100 to +400 days), with `inc` both ways.
   Lists compare by SHA-256 of each time and its location.
3. **Candidate.** The same driver with `driver/candidate.go`, built against this tree, prints the
   same lists. It also checks, under `context.Background()`, an uncancelled `WithCancel` and a
   `WithDeadline` an hour away, that:
   - `IteratorContext` gives what `Iterator` gives, and ends where it ends;
   - `BetweenContext` gives what `Between` gives;
   - every error is nil.
4. **Comparison.** For every kept case, `String()`, the parse error, `Iterator` and every `Between`
   must equal v1.12.2's, and the candidate's own context checks must report nothing. At least 90% of
   kept cases must be accepted and non-empty.
5. **Exclusions.** A random case that v1.12.2 cannot finish in 20 s is left out and named. These are
   rules that never or rarely match and scan a sub-daily frequency to the default horizon. The list
   depends a little on machine load. A fixture that times out fails the run. The candidate's limit is
   eight times longer, because it repeats the work under three contexts.
6. **Positive controls.** Six mutants, each one exact replacement. For each one, the runner replays
   the mission's unit tests and the differential on a copy of the tree, and names what caught it.
   - M1: the Set does not pass its signal to the rule.
   - M2: a stopped child is taken as exhaustion.
   - M3: no delivery check.
   - M4: a stop keeps `remain`.
   - M5: the error is relabelled after a natural end.
   - M6: the dedupe drops a value.

   **M2 is recorded as equivalent in what the caller sees**, values and errors. With the guard
   removed, the Set's next merge charge and its delivery check both see the latched stop before any
   value is returned. The only difference is memory: the EXDATE list can stay referenced until the
   iterator is dropped. The runner fails if M2 is
   ever caught, so the record has to be updated.

## Run

From the candidate tree's root:

```bash
BASE=$(mktemp -d); WORK=$(mktemp -d)
SRC=$(GOWORK=off GOFLAGS=-mod=mod go mod download -json github.com/kentonium3/rrule-go@v1.12.2 \
  | sed -n 's/^[[:space:]]*"Dir": "\(.*\)",$/\1/p')
cp -R "$SRC/." "$BASE" && chmod -R u+w "$BASE"   # the module cache is read-only
go run ./docs/repro/17-cancellation/main.go -baseline-tree "$BASE" -work "$WORK"
```

It takes about 15 minutes on 32 threads. It ends with `RESULT: PASS` or exits non-zero.

## Latest result (2026-12-16)

This result is M1's evidence, from before #48's fix (kentonium3/rrule-go#49) reached dev main. That
fix changes rules that mix numbered and plain BYDAY values on purpose. A rerun against v1.12.2 will
report those rows as differences, for example the `dup-byday-setpos` fixture, so read such a rerun
with that in mind.

```text
cases: 5878 (4678 fixtures, 1200 random); kept: 5844
  accepted, empty                  142
  accepted, non-empty             5681
  form:rule                       2301
  form:set                        3543
  refused                           21
  windows                        34938
candidate context comparisons (IteratorContext and BetweenContext against Iterator and Between):
  background                     40761
  cancel                         40761
  deadline                       40761
M1-set-no-signal         unit tests: FAIL TestSetIteratorContextOutcome TestSetIteratorContextOutcome/rule_stopped_mid-search_is_not_exhaustion TestSetIteratorContextStopsAtEachSite differential cases changed: 0
M2-stopped-child-as-end  unit tests: pass (not caught)                        differential cases changed: 0
  equivalent: equivalent in what the caller sees (values and errors): a stopped rule iterator's false removes it from the merge, but the next merge charge and the delivery check both see the latched stop before a value is returned; it can keep the EXDATE list referenced until the iterator is dropped
M3-no-delivery-check     unit tests: FAIL TestIteratorContextOutcome TestIteratorContextOutcome/cancel_with_a_value_buffered TestBetweenContextPrefix TestBetweenContextPublicPrefix differential cases changed: 0
M4-stop-keeps-remain     unit tests: FAIL TestExhaustStops                    differential cases changed: 0
M5-error-relabelled      unit tests: FAIL TestIteratorContextOutcome TestIteratorContextOutcome/count_1_then_cancel:_ended_wins TestIteratorContextOutcome/drained_then_cancel TestIteratorContextOutcome/empty_rule_drained,_then_cancelled TestIteratorContextBudgetOneKeepsValues TestSetIteratorContextOutcome TestSetIteratorContextOutcome/drained_then_cancelled differential cases changed: 0
M6-dedupe-drops-value    unit tests: FAIL TestDistinctIntsKeepsListsWithoutRepeats differential cases changed: 47
RESULT: PASS
```

Left out (v1.12.2 did not finish in 20 s), 34 random cases:

```text
random-0035 random-0054 random-0100 random-0110 random-0215 random-0270 random-0287 random-0331
random-0352 random-0360 random-0361 random-0409 random-0413 random-0467 random-0479 random-0502
random-0540 random-0549 random-0599 random-0642 random-0683 random-0755 random-0804 random-0810
random-0851 random-0930 random-0943 random-0947 random-0952 random-0961 random-0968 random-1097
random-1106 random-1123
```
