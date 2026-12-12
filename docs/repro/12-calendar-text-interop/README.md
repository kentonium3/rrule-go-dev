# 12-calendar-text-interop: golden comparison against v1.11.1

Milestone v1.12.0: content lines as calendar clients write them (CRLF and bare-CR line
endings, folds, lower-case names and values, parameters, quoted values), a hook that resolves
non-IANA TZID names, DATE RDATE and EXDATE values written as DATE, and the RFC 5545 rules for
time parts on a DATE DTSTART and for BYSECOND=60.

`main.go` checks that the change alters only the rows it lists, compared with the published
v1.11.1, in both parsing modes: every other row of every corpus gives the same `String()`,
error, occurrences and exhaustion.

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
  candidate that passes shows every earlier row unchanged from v1.12.0.
- `overrides.json`: the rows expected to change, each with its reason. Expected results are
  written by hand from RFC 5545 and the specification's scenarios; where a row is an
  equivalent form of a control row, `same_as` names the control, and the row must equal the
  control's v1.11.1 result. Six rows of earlier corpora change on purpose and are listed too:
  `option-007` and `set-error-bysecond-60` (BYSECOND=60), `existing-error-02` (lower-case
  names), and `datestart-byhour`, `datestart-byminute-bysecond` and `datestart-byhour-set`
  (time parts on a DATE DTSTART).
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
