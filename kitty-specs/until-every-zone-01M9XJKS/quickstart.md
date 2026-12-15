# Quickstart: UNTIL early stop in every time zone

```bash
go test -run 'TestUntilZone|TestUntil' -v .
go test ./... && go test -race ./... && go vet ./... && test -z "$(gofmt -l .)"
go run ./docs/repro/15-until-every-zone/runner.go      # differential vs v1.12.2 (see its README)
go test -run '^$' -bench BenchmarkUntilZoned -count=10 . # compare with main via benchstat
```

The #46 rule (`DTSTART;TZID=America/Sao_Paulo:20250209T004301`,
`FREQ=MINUTELY;BYMONTH=10,5,11;BYHOUR=18,9;BYEASTER=2;UNTIL=20250210T035419Z`) returns no
occurrences in under 100 ms.
