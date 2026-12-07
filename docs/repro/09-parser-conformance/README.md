# 09-parser-conformance: golden comparison against v1.10.0

Public issues: [kentonium3/rrule-go#15](https://github.com/kentonium3/rrule-go/issues/15)
(reject the rule forms RFC 5545 section 3.3.10 forbids, with a lenient opt-out) and
[kentonium3/rrule-go#25](https://github.com/kentonium3/rrule-go/issues/25) (a set names the
RRULE line that failed and wraps the cause).

`main.go` checks that the change rejects what it should, and that nothing else changes compared
with the published v1.10.0: every accepted rule gives the same `String()`, occurrences and
exhaustion in both parsing modes, and every error text is unchanged except the #25 form.

## Files

- `driver/`: the 05-07 golden driver (`../05-07-backlog/golden/main.go`) extended with a per-row
  occurrence `limit` (default 16), an `anchor` for sets without a DTSTART (the set is parsed as
  written, `unanchored_string` records its `String()`, then `Set.DTStart(anchor)` anchors
  evaluation; a trailing `Z` is a UTC instant, otherwise a local time in the row's location), an
  `options-only` action (records the options parser's `RRuleString()` without calling
  `NewRRule`), and the parse calls in one file per variant: `parse_baseline.go` (the v1.10.0 functions),
  `parse_default.go` (`rrule.Parser{}`) and `parse_lenient.go` (`rrule.Parser{Lenient: true}`).
  The candidate variants record `nonconforming` (`errors.Is(err, rrule.ErrNonConformingRule)`).
  New output fields are `omitempty`, so rows of the inherited corpora keep the 05-07 schema.
  `driver/main.go` and `main.go` are `//go:build ignore` and each `parse_*.go` has its own tag,
  so `go build`, `go vet` and `go test` over `./...` skip them. A variant is built by naming its
  files explicitly.
- `corpus-conformance.json`: the new corpus (below).
- `overrides.json`: an overlay for the inherited corpora, which are never edited.

## Run

From the candidate tree's root:

```bash
BASE=$(mktemp -d); WORK=$(mktemp -d)
SRC=$(GOWORK=off GOFLAGS=-mod=mod go mod download -json github.com/kentonium3/rrule-go@v1.10.0 \
  | sed -n 's/^[[:space:]]*"Dir": "\(.*\)",$/\1/p')
cp -R "$SRC/." "$BASE" && chmod -R u+w "$BASE"   # the module cache is read-only
go run ./docs/repro/09-parser-conformance/main.go -baseline-tree "$BASE" -work "$WORK"
```

The module zip carries the library source only, not `docs/`, so every driver file comes from the
candidate tree. The comparator builds, with `GOWORK=off GOFLAGS=-mod=mod`:

| Binary | Built in | Files |
|---|---|---|
| `v110-original` | `$BASE` | `docs/repro/05-07-backlog/golden/main.go` (unchanged 05-07 driver) |
| `v110-extended` | `$BASE` | `driver/main.go driver/parse_baseline.go` |
| `candidate-default` | candidate | `driver/main.go driver/parse_default.go` |
| `candidate-lenient` | candidate | `driver/main.go driver/parse_lenient.go` |

A driver imports `github.com/kentonium3/rrule-go`, so the tree it is built in decides the library
version. By hand, for example:

```bash
D="$PWD/docs/repro/09-parser-conformance/driver"
(cd "$BASE" && GOWORK=off GOFLAGS=-mod=mod go build -o "$WORK/v110-extended" "$D/main.go" "$D/parse_baseline.go")
GOWORK=off go build -o "$WORK/candidate-default" "$D/main.go" "$D/parse_default.go"
"$WORK/candidate-default" -corpus "$PWD/docs/repro/09-parser-conformance/corpus-conformance.json" -out "$WORK/default.json"
```

It exits non-zero if the self-check fails, a row breaks a rule, a catalogue check has no
`expect_reject` row, or a doctored output goes undetected. Outputs stay in `$WORK`.

## What it checks

1. **Self-check.** `v110-original` and `v110-extended` run over the three inherited corpora
   (`05-07-backlog/golden/corpus-dst.json` 811 rows, `corpus-forms.json` 158,
   `08-dst-gap/corpus-gap.json` 28) on the same v1.10.0 source; their outputs must be
   byte-identical. This shows the extension changes nothing for existing rows.
2. **Comparison** (research R-8), over those three corpora and `corpus-conformance.json`, with the
   overlay applied. For each row, comparing v1.10.0 (`v110-extended`) with both candidate modes:
   - **`expect_reject`**: v1.10.0 must accept it (so an unchanged parser cannot pass); lenient
     output must equal v1.10.0's byte for byte; under the default it must fail, with
     `nonconforming` true and an error containing `expected_part`, checked separately.
   - **accepted by v1.10.0**, not `expect_reject`: both modes byte-identical to v1.10.0
     (`String()`, occurrences up to the row's limit, exhaustion, `unanchored_string`).
   - **rejected by v1.10.0**: still rejected in both modes, with identical text and fields, except
     a row with `expected_cause`: a set RRULE-line failure (v1.10.0's text starts
     `StrToROption failed:` or `NewRRule failed:`), where both modes must give exactly
     `invalid RRULE line "<expected_line>": <expected_cause>` (the line quoted as Go's `%q` does).
   - anything else fails, printing the row id and the three rows.
3. **Sensitivity.** Copies of the outputs are doctored in seven ways, and each must be detected at
   the doctored row: a lenient row changed; an `expect_reject` row accepted; an unexpected
   rejection; a `String()` change; a wrapped cause changed identically in both candidate outputs;
   a cleared `nonconforming` flag; a changed exhaustion flag.

## The conformance corpus

`corpus-conformance.json` uses the 05-07 fixture fields plus `limit`, `anchor`, and for the
comparator `expect_reject`, `expected_part`, `check` (data-model catalogue number), `expected_line`
and `expected_cause`. It holds:

- every catalogue form (checks 0 to 10), as single rules and as set lines, marked `expect_reject`,
  including rows with several faults (the first in the R-6 order is the one named);
- the permitted controls and positive grammar controls (`COUNT=01`, `BYDAY=+01MO`,
  `BYSETPOS=-001`, `COUNT=2;FREQ=DAILY`, `BYSECOND=60` through the options parser, and others);
- DATE-start rules with BYHOUR, BYMINUTE or BYSECOND, as accepted rows (research R-1 item 10:
  the RFC says to ignore such parts, not reject them);
- errors v1.10.0 already returned, unchanged in both modes (ranges, unknown parts, empty values,
  malformed numbers, a repeated part whose last value is out of range);
- every DTSTART path: shared DTSTART before and after the RRULE line; matching, conflicting and
  repeated inline DTSTART; bare and `VALUE=DATE` starts; TZID starts; fragments without DTSTART
  with floating, DATE and UTC UNTIL (anchored); overwritten RRULE lines; EXRULE time-part
  validation, and EXRULE forms that stay ignored;
- set RRULE-line failures v1.10.0 rejected, with `expected_line` and `expected_cause` written by
  hand from the effective shared DTSTART and location, including the 05-07 `shared-overwritten-pos0`
  pattern and a lower-case line name (the line is quoted as given).

Accepted rows with COUNT record up to 400 occurrences (`limit`), so a COUNT change late in a
series is caught.

## The overlay

`overrides.json` maps `corpora.<corpus>.<row id>` to expectations for inherited rows:

- `expect_reject`, `expected_part`, `check` and `rfc` (the RFC 5545 section 3.3.10 rule the
  row breaks) for an accepted row that is a forbidden form. Each must be a form the RFC forbids;
  if the default rejects a row the RFC allows, the check is wrong and goes back to the library.
- `expected_line`, `expected_cause` and `shared_dtstart` for a set RRULE-line failure v1.10.0
  already rejected; the cause is written from the shared DTSTART against the line's UNTIL or
  inline DTSTART.

The comparator fails on an overlay entry that names no row.

## Adding a row

Append a case to `corpus-conformance.json` with a unique `id` and the `rule` text (lines joined
with `\n`; `"set": true` for a rule set). Then:

- a form the RFC forbids that v1.10.0 accepts: add `"expect_reject": true`, `"expected_part"`
  (the part and value as written, as the message names it) and `"check"`;
- a set whose RRULE line v1.10.0 rejects: add `"expected_line"` (the line as given) and
  `"expected_cause"`, written by hand, never copied from candidate output;
- an accepted rule with COUNT: add `"limit": 400`; a set without DTSTART: add `"anchor"`;
- a result of the options parser alone (no `NewRRule`): add `"action": "options-only"`.

Run the comparator; a new row must pass.

## Fuzzing and benchmarks

`str_conformance_fuzz_test.go` (`FuzzParseConformance`, Go 1.18+) checks both modes against a
predicate written in the test from the RFC productions:

```bash
go test -run='^$' -fuzz='^FuzzParseConformance$' -fuzztime=60s .
```

`parse_bench_test.go` (`BenchmarkParse`) times a simple rule, a rule with many BY parts, a
DTSTART+RRULE pair and a five-line set, in the default mode (the `StrTo` functions) and leniently.
To compare with v1.10.0, run the same texts in `$BASE`: remove the lines marked `candidate-only`
(they use `Parser`, which v1.10.0 lacks), build both test binaries, and alternate them:

```bash
sed '/candidate-only/d' parse_bench_test.go > "$BASE/parse_bench_test.go"
(cd "$BASE" && GOWORK=off go test -c -o "$WORK/base.test" .)
go test -c -o "$WORK/cand.test" .
for i in $(seq 10); do
  "$WORK/base.test" -test.run '^$' -test.bench '^BenchmarkParse$' -test.benchmem -test.benchtime=500ms | grep ^Benchmark >> "$WORK/base.txt"
  "$WORK/cand.test" -test.run '^$' -test.bench '^BenchmarkParse$' -test.benchmem -test.benchtime=500ms | grep ^Benchmark >> "$WORK/cand.txt"
done
```

Compare the medians of the ten runs per benchmark (for example with `benchstat`). The target is
the default path within 10% of v1.10.0.
