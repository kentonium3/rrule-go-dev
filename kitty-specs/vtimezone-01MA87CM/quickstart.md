# Quickstart: VTIMEZONE definitions

## Event text with its zone

```go
text := `BEGIN:VCALENDAR
BEGIN:VTIMEZONE
TZID:Eastern Standard Time
BEGIN:STANDARD
DTSTART:16010101T020000
RRULE:FREQ=YEARLY;BYMONTH=11;BYDAY=1SU
TZOFFSETFROM:-0400
TZOFFSETTO:-0500
END:STANDARD
BEGIN:DAYLIGHT
DTSTART:16010101T020000
RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=2SU
TZOFFSETFROM:-0500
TZOFFSETTO:-0400
END:DAYLIGHT
END:VTIMEZONE
BEGIN:VEVENT
DTSTART;TZID=Eastern Standard Time:20250307T090000
RRULE:FREQ=DAILY;COUNT=3
END:VEVENT
END:VCALENDAR`
set, err := rrule.StrToRRuleSet(text)
// 2025-03-07 09:00 -0500, 2025-03-08 09:00 -0500, 2025-03-09 09:00 -0400
```

## A zone stored separately

```go
loc, err := rrule.ParseVTimezone(storedVTimezone)
p := rrule.Parser{Resolver: rrule.TZIDResolverFunc(func(name string) (*time.Location, error) {
	if name == loc.String() {
		return loc, nil
	}
	return nil, fmt.Errorf("unknown zone %q", name)
})}
r, err := p.RRule("DTSTART;TZID=Eastern Standard Time:20250307T090000\nRRULE:FREQ=DAILY;COUNT=3")
```

## Writing back

`set.String()` writes `DTSTART;TZID=Eastern Standard Time:20250307T090000` and the rule, never the VTIMEZONE. To read the output back with the same zone:

- **A name Go cannot load**, such as `Eastern Standard Time`: supply the zone again, through `Parser.Resolver` (with `ParseVTimezone`) or by prepending the VTIMEZONE.
- **A definition that shadows an IANA name**, such as `TZID:America/New_York`: prepend the VTIMEZONE. Without it, the name loads the IANA zone, and the Resolver is never asked.

## Validating locally

```bash
go test ./... && go test -race ./... && go vet ./... && gofmt -l .
go test -run=^$ -fuzz=FuzzVTimezone -fuzztime=60s
go test -run=^$ -fuzz=FuzzComponents -fuzztime=60s
go run ./docs/repro/25-vtimezone/main.go -baseline-tree <v1.14.0 tree>
```
