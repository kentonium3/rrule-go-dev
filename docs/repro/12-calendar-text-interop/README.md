# 12-calendar-text-interop: golden comparison against v1.11.1, and strict mode

Milestone v1.12.0: content lines as calendar clients write them (CRLF and bare-CR line
endings, folds, lower-case names and values, parameters, quoted values), a hook that resolves
non-IANA TZID names, DATE RDATE and EXDATE values written as DATE, and the RFC 5545 rules for
time parts on a DATE DTSTART and for BYSECOND=60.

`main.go` checks that the change alters only the rows it lists, compared with the published
v1.11.1, in both parsing modes: every other row of every corpus gives the same `String()`,
error, occurrences and exhaustion. Since v1.14.0 it also has a strict mode, which compares
the candidate with a later release built the same way, without overrides (below).

## Files

- `main.go`: the comparator (`//go:build ignore`). It builds the 09 driver
  (`../09-parser-conformance/driver/`) unchanged against v1.11.1, with `parse_default.go` and
  with `parse_lenient.go`. For the candidate it copies the driver's `main.go` and this
  directory's `parse_resolver_default.go` or `parse_resolver_lenient.go` into a temporary
  build directory inside the candidate tree, removed afterwards.
- `parse_resolver_default.go`, `parse_resolver_lenient.go`: the driver's parse functions plus
  a fixed test `TZIDResolver` (names with a space, `:`, `;` and `,`; one maps to a fixed zone
  that no `time.LoadLocation` can load). The resolver is used only for text that names a zone
  in its table, so every other row parses exactly as the 09 driver does. The build tags
  `pc12default` and `pc12lenient` keep `go build ./...` and `go vet ./...` away from them.
- `corpus-content-lines.json`: control rows that must not change, the control set in each
  content-line form, resolver rows, DATE RDATE and EXDATE rows (a date-only EXDATE against
  timed occurrences, in UTC, New York and HOURLY), DATE-DTSTART rules with time parts for each
  frequency, BYSECOND=60 for each frequency and ending, an indented line after an ignored
  line, and unterminated quoted values. Rows with source `ascii-case-fold` were added for
  v1.12.1: names and values with U+0131 or U+017F, and RRULE lines without a colon; all but
  two equal v1.11.1 and are not listed. v1.12.0 passes with the other 73 overrides, so a
  candidate that passes shows every earlier row unchanged from v1.12.0. Rows with source
  `rdate-transition` were added for v1.14.0 (#58): an RDATE and an EXDATE with a TZID at a
  local time in the New York spring-forward gap, the Berlin fall-back fold and the Lord Howe
  fall-back fold.
- `overrides.json`: the rows expected to change, each with its reason. Expected results are
  written by hand from RFC 5545 and the specification's scenarios; where a row is an
  equivalent form of a control row, `same_as` names the control, and the row must equal the
  control's v1.11.1 result. Six rows of earlier corpora change on purpose and are listed too:
  `option-007` and `set-error-bysecond-60` (BYSECOND=60), `existing-error-02` (lower-case
  names), and `datestart-byhour`, `datestart-byminute-bysecond` and `datestart-byhour-set`
  (time parts on a DATE DTSTART). For v1.14.0, `cl-e2-rdate` (an RDATE with
  `VALUE=PERIOD`) expects the accepted set instead of an error (#56), and the six
  `rdate-transition` rows expect the instants RFC 5545 section 3.3.5 gives (#58).
- `strict-expected.json`: for strict mode, the rows each baseline version is expected to
  differ on, with reasons.
- `samples/main.go`: the private check of success criterion SC-002 (below).

## Rules

- A row not in `overrides.json` must be byte-identical to v1.11.1.
- A listed row must equal its expected result (or its `same_as` control's v1.11.1 result,
  with any field the override gives explicitly) and must differ from v1.11.1.
- Every override must be used in both modes.
- Sensitivity: eight doctored copies of the candidate output (an inherited row's occurrence,
  `String()` and error; an unlisted new row; a listed row's `String()` and occurrence; a
  resolver row rejected; a newly accepted row rejected again) must each be detected.

## Run

From the candidate tree's root:

```bash
BASE=$(mktemp -d); WORK=$(mktemp -d)
SRC=$(GOWORK=off GOFLAGS=-mod=mod go mod download -json github.com/kentonium3/rrule-go@v1.11.1 \
  | sed -n 's/^[[:space:]]*"Dir": "\(.*\)",$/\1/p')
cp -R "$SRC/." "$BASE" && chmod -R u+w "$BASE"   # the module cache is read-only
go run ./docs/repro/12-calendar-text-interop/main.go -baseline-tree "$BASE" -work "$WORK"
```

It prints one line per corpus and mode, then the sensitivity results, and ends with
`RESULT: PASS` or exits non-zero.

## Strict mode

The established mode compares with v1.11.1 through recorded overrides, and v1.11.1 has no
`Parser.Resolver`, so its baseline uses the 09 driver's adapters. Strict mode compares with
a later release directly:

- both sides are built from the candidate's `driver/main.go` with this directory's
  `parse_resolver_default.go` and `parse_resolver_lenient.go`: default parsing, Lenient
  parsing, and the resolver for rows that name a zone in its table;
- no override applies;
- the rows expected to differ are listed explicitly, by default as the `-baseline-version`
  entry of `strict-expected.json`, or with `-expect id,id,...` (`-expect none` for an empty
  list). Every listed row must differ from the baseline in both modes, and every other row
  of every corpus must be identical;
- built-in sensitivity checks doctor an unlisted row's occurrence, `String()` and error,
  and set a listed row back to its baseline value; each must be detected;
- `PC12_STRICT_DOCTOR=occurrence` or `PC12_STRICT_DOCTOR=string` doctors the candidate
  output of the unlisted row `cl-control-set` (default mode) before the comparison, so a
  control run can show that the comparison itself fails.

From the candidate tree's root, with `$BASE` a writable copy of the baseline release's
source (for example `git archive v1.13.0 | tar -x -C "$BASE"` in a clone of
`kentonium3/rrule-go`):

```bash
go run ./docs/repro/12-calendar-text-interop/main.go -strict -baseline-version v1.13.0 \
  -baseline-tree "$BASE" -work "$WORK"
```

It prints one line per corpus and mode, each listed row's baseline and candidate result,
the sensitivity results, and `RESULT: PASS`, or exits non-zero.

### v1.14.0 runs (2026-12-18)

The expected-difference list for v1.13.0 is exactly seven rows: `cl-e2-rdate` (#56) and the
six `rdate-transition` rows (#58).

| Run | Candidate | Expected list | Result |
| --- | --- | --- | --- |
| Strict comparison | v1.14.0 candidate | the seven rows | PASS: the seven rows differ in both modes; the other 1,267 rows of the six corpora are identical in each mode |
| Control 1 | unchanged v1.13.0 code (a second copy of the release, with this tree's `docs/repro`) | `-expect none` | PASS: no row differs |
| Control 2 | v1.14.0 candidate, `PC12_STRICT_DOCTOR=occurrence` | the seven rows | FAIL, as required: `default cl-control-set: unlisted difference` |
| Control 3 | v1.14.0 candidate, `PC12_STRICT_DOCTOR=string` | the seven rows | FAIL, as required: `default cl-control-set: unlisted difference` |

The established mode passes for the same candidate against v1.11.1, with the updated
`cl-e2-rdate` override and the six new overrides.

## Other checks

- `str_roundtrip_test.go` (`TestRoundTripCorpora`): every accepted set with a DTSTART in every
  corpus, parsed again from its `String()` with the same parser, gives the same occurrences and
  the same text; sets without a DTSTART are compared by `String()` only. It enforces a minimum
  row count so that it cannot pass vacuously.
- `str_contentline_fuzz_test.go` (`FuzzParseContentLines`): mutated calendar text through every
  entry point, in both modes; CRLF, folded and lower-case forms must give the same result, and
  accepted sets must round-trip. Run with
  `go test -run='^$' -fuzz='^FuzzParseContentLines$' -fuzztime=60s .`.
- `parse_bench_test.go`: the benchmark comparison follows
  `../09-parser-conformance/README.md`, against v1.11.1. Both modes are compared (v1.11.1 has
  `Parser{Lenient: true}`); only the input cases marked `candidate-only`, forms v1.11.1
  rejects, are removed for the baseline. On a shared machine, pin both binaries to one CPU
  (`taskset -c N`); unpinned runs varied by up to 10% between rounds.
- `samples/main.go`: given a directory of CalDAV sample files (JSON, one `body` per sample),
  it takes each VTODO or VEVENT's DTSTART, RRULE, RDATE and EXDATE content lines exactly as
  written and parses them in both modes. It prints counts and fixed error-class labels only,
  never error or sample text. The sample files are private and are not in this repository.

  ```bash
  go run ./docs/repro/12-calendar-text-interop/samples/main.go <dir>
  ```
