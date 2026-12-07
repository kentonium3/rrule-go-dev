# WP02 evidence

Harness commit `a57637e` on the WP02 lane. Recorded 2026-12-07; absolute paths replaced.

- `selfcheck.txt`: the 05-07 driver and the extended baseline driver on the same v1.10.0 source, byte-identical over corpus-dst (811), corpus-forms (158), corpus-gap (28).
- `comparator-before-wp01-fix.txt`: first comparator run, on WP01 cycle 1: 2 failures (BYSECOND range text), which led to WP01 review 2.
- `comparator.txt`: after WP01's cycle-2 fix `d9deb2f` merged into the lane by the claim: 1159 rows, 0 failures, 7 of 7 doctorings detected.
- `bench-before-wp01-fix.txt`: BenchmarkParse on WP01 cycle 1 (NFR-003 not met). The passing measurement is in `../wp01-cycle2/`.
- `fuzz-60s.txt`: FuzzParseConformance, 60 s.
- `gates-wp02.txt`: gofmt, vet, build, test, race, Go 1.16.15.
