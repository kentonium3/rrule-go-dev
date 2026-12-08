# WP02 evidence: iteration does not mutate (public kentonium3/rrule-go#28)

Implemented by claude-opus-5-5 (implementer-ivan), 2026-12-08.

- `red-v1110.txt`: the new tests run against the published v1.11.0 module source, with
  `rrule_concurrency_test.go` copied in.
  - `TestConcurrentIteration` reports data races under `-race`. When all its subtests run in one
    process, "two sets sharing an rrule" passes, because the race detector reports each racing
    code pair once per process and earlier subtests had already reported it. Run alone, each of
    the five subtests fails.
  - `TestIterationKeepsSetOrder` fails without `-race`: each of `All`, `Between` and a partly
    consumed `Iterator` sorted the set's RDATE and EXDATE lists.
  - `TestIterationKeepsRRuleState` passes on v1.11.0, as expected: the field that iteration
    wrote, `len`, is unexported. It guards the exported state.
- `race-write-sites-v1110.txt`: the write sides of every race reported on v1.11.0. They are only
  `rIterator.finish` (called from `emit`), which wrote `RRule.len`, and the in-place
  `timeSlice` sort. This matches the R-6 audit; no other write was found.
- `gates.txt`: `go test`, `go test -race`, `go vet`, `gofmt -l`, the changelog check, Go 1.16.15
  test and vet, and `TestConcurrentIteration` repeated 5 times under `-race`. All exit 0.
- `golden.txt`: `docs/repro/10-crashes-and-races/main.go` on the combined WP01 + WP02 tree
  against v1.11.0: only the seven listed year-0 rows change; all seven doctorings are detected.
- `bench-raw.txt` and `bench-summary.txt`: `BenchmarkIterator` and `BenchmarkSetIterator`,
  test binaries built from v1.11.0 (with the same benchmark text added in a scratch copy) and
  from the candidate, run interleaved 10 times. The summary gives medians. Every delta is
  within the +10% ns/op budget; the largest is SECONDLY at +6.7%, on a path whose only change is
  a removed field write. `BenchmarkSetIterator` is +1.1% with 3 more allocations per call.
  On v1.11.0 only the first `Iterator` call sorted unsorted input, since it sorted the set
  itself; the candidate sorts a fresh copy each call.

Out-of-map edits: `rrule.go` (removal of `RRule.len` and its write in `finish`; R-3, plan D-3)
and `CHANGELOG.md` (#28 entries), as recorded in the WP prompt.
