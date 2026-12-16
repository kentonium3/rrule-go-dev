# Everyday queries: differential against v1.12.2

Mission everyday-queries adds `AfterN`, `Count` and `Contains` to `RRule` and `Set`
([#42](https://github.com/kentonium3/rrule-go/issues/42),
[#43](https://github.com/kentonium3/rrule-go/issues/43),
[#44](https://github.com/kentonium3/rrule-go/issues/44)). Each must give the answer of a
composition that v1.12.2 code can already compute:

| Method | Composition on v1.12.2 |
|--------|------------------------|
| `AfterN(dt, n, inc)` | the first occurrence `After(dt, inc)` would return and the ones after it, at most n |
| `Count()` | `len(All())`; a schedule with no COUNT or UNTIL is refused with `ErrUnbounded` instead |
| `Contains(dt)` | the first occurrence at or after dt exists and equals dt |

This program checks that, and checks that it would notice if one did not.

## What it does

1. **Cases.** 605 fixtures and 600 random cases (seed 16):
   - every frequency in America/New_York, America/Sao_Paulo, Pacific/Apia, Australia/Lord_Howe
     and UTC, starting before an offset change or a year end, ending with COUNT, with UNTIL, or
     with both (either one first), each as a rule and as a set;
   - DST gaps and folds;
   - COUNT and UNTIL edges: COUNT=1, UNTIL on or one second before an occurrence, UNTIL before
     DTSTART, COUNT with a distant UNTIL, a rule that never occurs;
   - set edges: RDATE and EXDATE on one instant, an RDATE on a rule occurrence, DATE-TIME and
     DATE EXDATEs, a DATE EXDATE with the same instant given as an RDATE on another date, DATE
     RDATEs, RDATE-only and empty sets, and an RDATE at the zero time;
   - unbounded schedules (`policy:unbounded`), which `Count` must refuse whatever v1.12.2 would
     take to count them.

   Random rules take BY parts from small domains, always with COUNT or UNTIL, and half are sets
   with RDATEs and EXDATEs.
2. **Plan.** The baseline driver lists each case's occurrences on v1.12.2. The query times come
   from that list: occurrences and the instants one second and half a second around them,
   before DTSTART, after the end, and the zero time. Instants that are not occurrences are
   queried too: each UTC EXDATE value, an instant a DATE EXDATE removes, and both instants of a
   folded wall time. Some times are given in Asia/Tokyo. AfterN takes n from 1, 3, 0, −1, one
   less than the occurrences remaining, those remaining and five more, each with `inc` both
   ways.
   A random case that v1.12.2 cannot list in the time limit (a timeout, nothing else) is left
   out, by name. These are
   rules that never match, without UNTIL or zoned with UNTIL (#46). A fixture that times out
   fails the run.
3. **Answers.** `driver/common.go` with `driver/baseline.go` is built against the v1.12.2
   module and answers with the compositions. With `driver/candidate.go` it is built against the
   candidate tree and answers with the methods. Lists longer than eight compare by SHA-256.
4. **Comparison.** Every query of every case must match. For an unbounded case's count, the
   candidate must answer `unbounded`. A case that either side cannot finish fails the run.
5. **Positive controls.** Four mutants of the candidate, each one exact replacement, must change
   at least one answer of their method in rule form and in set form:
   - M-a inverts `inc` in `afterN`;
   - M-c makes `countOccurrences` count one too many;
   - M-m makes `isOccurrence` true at the next occurrence;
   - M-u makes `bounded` always true, so the unbounded schedules are counted, or time out.

## Run

From the candidate tree's root:

```bash
BASE=$(mktemp -d); WORK=$(mktemp -d)
SRC=$(GOWORK=off GOFLAGS=-mod=mod go mod download -json github.com/kentonium3/rrule-go@v1.12.2 \
  | sed -n 's/^[[:space:]]*"Dir": "\(.*\)",$/\1/p')
cp -R "$SRC/." "$BASE" && chmod -R u+w "$BASE"   # the module cache is read-only
go run ./docs/repro/16-everyday-queries/main.go -baseline-tree "$BASE" -work "$WORK"
```

It takes a few minutes; M-u spends 40 s timing out on the dense unbounded
rule. It ends with `RESULT: PASS` or exits non-zero.

## Latest result (2026-12-16)

```text
random cases left out because v1.12.2 did not finish the plan in 20s: 13
cases: 1192 (605 fixtures, 587 random), queries compared: 243321
  method:AfterN form:rule               102440
  method:AfterN form:set                107798
  method:Contains form:rule              15380
  method:Contains form:set               16511
  method:Count form:rule                   587
  method:Count form:set                    597
  method:policy:unbounded form:rule          4
  method:policy:unbounded form:set           4
M-a (method aftern) changed answers: rule 33944, set 35162
M-c (method count) changed answers: rule 484, set 574
M-m (method contains) changed answers: rule 9684, set 10478
M-u (method policy) changed answers: rule 4, set 4
RESULT: PASS
```

The benchmarks are `BenchmarkQueries` in `rrule_query_bench_test.go`. The brief
`docs/issues/16-everyday-queries.md` records their ratios.
