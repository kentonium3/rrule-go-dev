# Quickstart: calendar-text interoperability

## Parse text from a CalDAV client

```go
p := rrule.Parser{}
set, err := p.RRuleSet("DTSTART;TZID=\"America/New_York\":20260101T090000\r\n" +
	"rrule:freq=weekly;byday=mo,\r\n we;count=4\r\n")
```

The parser handles CRLF line endings, the fold before ` we`, lower-case names and values, and the
quoted TZID without help.

## Resolve Windows zone names

```go
windows := map[string]string{"Eastern Standard Time": "America/New_York"}
p := rrule.Parser{Resolver: rrule.TZIDResolverFunc(func(name string) (*time.Location, error) {
	if iana, ok := windows[name]; ok {
		return time.LoadLocation(iana)
	}
	return nil, fmt.Errorf("unknown Windows zone %q", name)
})}
set, err := p.RRuleSet("DTSTART;TZID=Eastern Standard Time:20260101T090000\nRRULE:FREQ=DAILY;COUNT=2")
fmt.Println(set.String()) // DTSTART;TZID=Eastern Standard Time:20260101T090000 ...
```

## Keep DATE values

```go
set, _ := rrule.StrToRRuleSet("DTSTART;VALUE=DATE:20260101\nRRULE:FREQ=DAILY;COUNT=3\nEXDATE;VALUE=DATE:20260102")
fmt.Println(set.String())
// DTSTART;VALUE=DATE:20260101
// RRULE:FREQ=DAILY;COUNT=3
// EXDATE;VALUE=DATE:20260102
```

## Verify

```bash
go test ./... && go test -race ./... && go vet ./... && gofmt -l .
go test -run=^$ -fuzz=FuzzParseContentLines -fuzztime=60s
go run ./docs/repro/12-calendar-text-interop/main.go
```
