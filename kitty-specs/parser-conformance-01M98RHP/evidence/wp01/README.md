# WP01 evidence

Implementation commit `c971466` on the WP01 lane. Recorded 2026-12-07; absolute paths replaced with `<repo>`.

- `red-T001.txt`: #25 tests on the unfixed parser (`NewRRule failed: <nil>`).
- `red-catalogue.txt`: the 35 catalogue forms all parsed by the unfixed parser (35 "parsed, want" failures); the 31 permitted controls passed.
- `audit-first.txt`: the full suite after the checks first landed, before the existing-test audit: seven tests failed, each on a form RFC 5545 forbids.
- `halfrevert-count.txt`, `halfrevert-bysetpos.txt`: the suite with the COUNT check, then the BYSETPOS check, disabled; the named tests fail.
- `gates-wp01.txt`: gofmt, vet, test, race, and the Go 1.16.15 run.
- `fuzz-wp01.txt`: FuzzIterate and FuzzIterateZoned, 60 s each.

v1.10.0 reference values in `str_conformance_test.go` (`v110Results`) and the DATE-start values in `parser_test.go` were recorded from a separate consumer module importing `github.com/kentonium3/rrule-go@v1.10.0`.
