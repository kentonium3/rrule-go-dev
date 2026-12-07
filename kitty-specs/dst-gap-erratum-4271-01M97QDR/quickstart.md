# Quickstart: verifying the DST gap change

From the repository root on the mission or fix branch:

```sh
go test ./...                      # includes the new DST regression tests
go test -race ./...
go vet ./...
gofmt -l .                         # must print nothing
go test -run='^$' -fuzz='^FuzzIterate$' -fuzztime=60s
go test -run='^$' -fuzz='^FuzzIterateZoned$' -fuzztime=60s
go test -run='^$' -bench='BenchmarkIterator|BenchmarkDSTAnnualBysetpos' -count=10   # includes the Zoned variant
```

## See the behaviour change

```go
r, _ := rrule.StrToRRule("DTSTART;TZID=America/New_York:20270313T023000\nRRULE:FREQ=DAILY;COUNT=3")
for _, t := range r.All() {
	fmt.Println(t)
}
// v1.9.0: 2027-03-13 02:30 EST, 2027-03-15 02:30 EDT, 2027-03-16 02:30 EDT
// now:    2027-03-13 02:30 EST, 2027-03-14 03:30 EDT, 2027-03-15 02:30 EDT
```

## Golden comparison against v1.9.0

Use baseline commit `21cc96e` (library identical to `v1.9.0`). Export it with `git archive` into a
temporary directory and run the mission comparator in `docs/repro/08-dst-gap/` against both trees,
on `corpus-dst.json`, `corpus-forms.json` and `corpus-gap.json`. Every row must have byte-equal
`String()`, error status and exhaustion. An occurrence may differ only when it is individually
explained as (a) a gap instance now included, (b) its COUNT/UNTIL/BYSETPOS consequence in the same
row, or (c) an ordering repair. The three sensitivity checks must fail. See plan.md, *Golden
comparison*.
