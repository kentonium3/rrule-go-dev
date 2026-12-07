# WP01 cycle 2 evidence

Fix commit `d9deb2f` on the WP01 lane, addressing reviews/wp01-review-2.md. Recorded 2026-12-07.

- `gates.txt`: gofmt, vet, test, race, Go 1.16.15.
- `comparator.txt`: WP02's golden comparator (`docs/repro/09-parser-conformance/main.go`, lane-b commit `a57637e`) run on a scratch export of lane-b with WP01's `d9deb2f` library files laid over it, against the published v1.10.0 module: 1159 rows, 0 failures, 7 of 7 doctorings detected. The two BYSECOND rows that failed on cycle 1 pass.
- `bench-interleaved.txt`, `bench-summary.txt`: BenchmarkParse, v1.10.0 and candidate test binaries alternated 10 times at 1 s each (v1.10.0 runs the same texts with the candidate-only lines removed). Medians: default path -3.4% to +9.3%; allocations below v1.10.0 in every case.
- `bench-simple-*.txt`: the `simple` case alone, alternated 15 times (+7.8%), run because the full suite showed order-dependent noise on that case (+9.3% to +25.8% across runs).
- `fuzz.txt`: FuzzParseConformance 60 s and FuzzIterate 30 s on the same tree.
