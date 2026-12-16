# 15-until-every-zone: differential against v1.12.2

Mission until-every-zone (public [#46](https://github.com/kentonium3/rrule-go/issues/46)):
iteration of a rule with UNTIL now ends once no later period can produce an instant at or before
UNTIL, for any DTSTART location, not only `time.UTC`. This is a performance fix: no occurrence and
no `String()` output may change. `main.go` checks that against the published v1.12.2.

## Files

- `driver/main.go` (`//go:build ignore`): evaluates a JSON case list with whichever rrule-go it is
  built against, and prints one JSON line per case: `String()`, the error, every occurrence in RFC
  3339 UTC, and `end` or `timeout`. An iteration cannot be stopped, so after a timeout it exits
  with status 3 and the runner restarts it after that case.
- `main.go` (`//go:build ignore`): the runner. It generates the cases, builds the driver three
  times (against a copy of the v1.12.2 module, against the candidate tree, and against a
  **mutant** of the candidate), runs all three, and compares them.
- `tzscan/main.go` (`//go:build ignore`): the tzdata scan behind the proof of the stop (research
  R-1 of the mission). It reads every zone file under a zoneinfo directory, samples 1800 to 2100
  every 15 minutes, and reports the offset extremes, the largest step and the closest offset
  changes, with a verdict on the condition the stop relies on: offsets within 24 hours of UTC,
  and offset changes at least 72 hours apart.

## Cases

**Fixtures** (deterministic, mandatory): rules that keep matching after UNTIL, so v1.12.2 also
finishes them. None may be excluded; a fixture that times out on v1.12.2 fails the run.

- Each frequency (`YEARLY` to `SECONDLY`) in each named zone (America/New_York,
  America/Sao_Paulo, Pacific/Apia, Australia/Lord_Howe), from starts just before a DST change,
  Sao Paulo's 2018-11-04 midnight gap, Apia's skipped 2011-12-30, Lord Howe's half-hour changes
  and a year end.
- UNTIL at the boundaries of later periods: the local midnight of the day, and the day's start
  read as UTC minus the offset in force a day before and two days after (the iterator's frontier
  for a period starting that day), with clocks added for sub-daily rules and noon added inside the
  period, each also one second either side.
- Sets: the rule stops at UNTIL, an RDATE comes after UNTIL, and EXDATEs fall on both sides.
- Floating and DATE DTSTART and UNTIL, read with Pacific/Apia (across 2011-12-30) and
  America/New_York as the default location.
- Fixed offsets as a `time.Location`: +14:00, −12:00, +05:45 and `time.FixedZone("UTC", 0)`.
- A later-fold DTSTART in each named zone: the second of two instants with the same wall clock
  as an offset falls back, given to the driver as an instant because text cannot name it.
- DTSTART in years 0 and 9999 (America/New_York), with UNTIL values up to 9999-12-31.

**Random** (seed 15): rules from small BY-part domains, read leniently, in the named zones, the
fixed offsets and UTC, from starts near offset changes, with UNTIL at a random instant or snapped
to a boundary. A further 300 (seed 16) add COUNT to UNTIL, leaving the first 1,500 unchanged.
Some never match, and v1.12.2 then scans to the year 9999. Each random case is
compared with v1.12.2 where v1.12.2 finishes within the per-case limit. A case v1.12.2 cannot
finish is checked:

1. by the DST oracle (`TestUntilZoneOracleCases` in `rrule_until_zone_test.go`, run with
   `RRULE_UNTIL_ORACLE_CASES`), which expands the rule independently and knows nothing of the
   stop, where the rule is in the oracle's subset (no BYYEARDAY, BYWEEKNO or BYEASTER);
2. otherwise, with `-long`, by running v1.12.2 again with a limit of minutes.

The runner prints the count for each method and the number checked by neither.

**Positive control.** The mutant is the candidate with the stop moved one day early
(`frontier().Add(24 * time.Hour)`, applied by an exact replacement that must match once). It must
differ from the candidate in every group: each frequency, each named zone, the fixed offsets, the
floating and DATE forms, the sets and the random tier. A group the mutant leaves unchanged fails
the run.

## Run

From the candidate tree's root:

```bash
BASE=$(mktemp -d); WORK=$(mktemp -d)
SRC=$(GOWORK=off GOFLAGS=-mod=mod go mod download -json github.com/kentonium3/rrule-go@v1.12.2 \
  | sed -n 's/^[[:space:]]*"Dir": "\(.*\)",$/\1/p')
cp -R "$SRC/." "$BASE" && chmod -R u+w "$BASE"   # the module cache is read-only
go run ./docs/repro/15-until-every-zone/main.go -baseline-tree "$BASE" -work "$WORK"
# Add -long 10m to rerun v1.12.2 on the timeouts the oracle cannot check.
go run ./docs/repro/15-until-every-zone/tzscan/main.go /usr/share/zoneinfo
```

The runner ends with `RESULT: PASS` or exits non-zero.

## Latest results

Run with `-long 10m` on the fix with the post-merge review changes, Linux amd64, Go 1.27.3,
tzdata 2026f:

```text
cases: 4049 fixtures, 1800 random (300 with COUNT)
fixtures compared with v1.12.2: 4049 (excluded: 0 allowed)
random compared with v1.12.2: 1758
random timed out on v1.12.2 after 3s: 42
  checked by the DST oracle: 30
  compared with v1.12.2 rerun at 10m0s: 5
  checked by neither: 7
candidate slowest case: 3 ms
RESULT: PASS
```

The mutant differed from the candidate in all 19 groups. The 7 cases checked by neither are
sub-daily rules with BYEASTER or BYYEARDAY; the fix returns no occurrences for each, and the
issue brief (`docs/issues/15-until-every-zone.md`, Verification) shows by hand why none exists.

`tzscan`: 554 zones, offsets −15:56:08 to +15:13:42, largest step 24:00, offset changes at
least 344,700 s apart at the scan's 15-minute step (Africa/Freetown, 1939; exactly 344,400 s):
`CONDITION: HOLDS`.
