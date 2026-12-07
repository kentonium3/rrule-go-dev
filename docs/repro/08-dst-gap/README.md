# 08-dst-gap: golden comparison for RFC 5545 Erratum 4271

Public issue: [kentonium3/rrule-go#14](https://github.com/kentonium3/rrule-go/issues/14).

`main.go` checks that the Erratum 4271 change (a generated local time in a spring-forward gap
resolves with the offset before the gap, and counts) changes nothing else compared with v1.9.0.

## Run

```bash
BASE=$(mktemp -d); WORK=$(mktemp -d)
git archive 21cc96e | tar -x -C "$BASE"   # library files byte-identical to v1.9.0
go run ./docs/repro/08-dst-gap/main.go -baseline-tree "$BASE" -work "$WORK" > report.md
```

It runs the unchanged inherited driver `docs/repro/05-07-backlog/golden/main.go` in both trees
(first 16 occurrences or exhaustion per fixture, each in a killable subprocess) on three corpora:

- `05-07-backlog/golden/corpus-dst.json` (811 fixtures) and `corpus-forms.json` (158), inherited;
- `corpus-gap.json` (28): New York, Sydney, Lord Howe, Santiago, Beirut, Apia and Nuuk gap fixtures
  across frequencies, BYSETPOS, UNTIL, COUNT and RRuleSet/EXDATE, plus controls. `expect_change`
  is set by hand.

## Acceptance

- `String()`, error and exhaustion are byte-equal in every row.
- A row whose occurrences differ from v1.9.0 must be **exactly** what the package's independent
  reference oracle (`rrule_dst_oracle_test.go`, the brute-force RFC 5545 expansion that also backs
  `FuzzIterateZoned`) produces for that fixture, under the driver's sampling: the first 16
  instants, exhausted when fewer exist, with EXDATE applied after COUNT. The comparator hands the
  changed rows to `TestGoldenChangedRowsMatchOracle` (skipped in normal test runs). The test
  builds each oracle rule from the same options the driver builds (`StrToROptionInLocation` in the
  row's location, a fragment's start supplied as a `time.Time`, and an EXDATE without a zone in the
  shared DTSTART's location). A row the oracle cannot model
  fails. The comparator deletes any earlier verdict file first, and a failing oracle run fails the
  comparison, so stale verdicts are never reused.
- Each differing occurrence is also labelled, for the report: (a) a gap instance now included
  (the instant lies in the first gap-length seconds after a spring-forward transition, where a
  nonexistent clock lands); (b) a consequence of (a) in the same row (BYSETPOS, COUNT, EXDATE or
  the 16-value sample); or (c) an ordering repair. An occurrence that fits no label also fails.
  The labels explain; the oracle decides.
- A `corpus-gap.json` row changes if and only if it is marked `expect_change`.
- Sensitivity: the comparator must fail on eleven doctored copies of the current output, including
  the counterexamples from both WP01 review cycles (wrong-minute gap instances, inserted or lost
  BYSETPOS values, COUNT rows one too long or short, and EXDATE credit for a time the rule never
  generates). For the six oracle-protection checks the oracle itself must reject the doctored
  row. The program exits non-zero if any comparison fails or any check goes undetected.

The comparator uses `time.Location.ZoneBounds` (Go 1.19+). It is a `//go:build ignore` program,
so the library's Go 1.16 minimum is unaffected.
