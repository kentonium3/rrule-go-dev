# Feature comparison probes

These programs check the rows of [`docs/features.json`](../../../docs/features.json). Re-run both before changing the `checked` date there, and update any row whose result has changed.

```sh
# rrule-go: the module in this checkout
go run ./tools/features/probe/probe.go
go doc -all .                     # confirms which API rows exist

# python-dateutil: the version named in docs/features.json
python3 -m venv .venv
./.venv/bin/pip install python-dateutil==4.0.0
./.venv/bin/python -I tools/features/probe/probe.py
```

Rule-behaviour rows run the same input through both libraries. API rows call the dateutil API, or confirm in `go doc -all .` that rrule-go has no such identifier. A row concluded from source, not by running code, has `"basis": "source"` in the data.

Where the probe names differ between the two programs, the table gives them as `Go / Python`.

| Row | Probe |
| --- | --- |
| FREQ: all seven frequencies | secondly |
| INTERVAL, COUNT, UNTIL | between |
| BY* parts | byweekno, byyearday-neg (Go), wkst (Python) |
| BYSETPOS and WKST | bysetpos, wkst |
| Skip invalid dates | feb30 / feb30 monthly |
| Leap second BYSECOND=60 | bysecond60 / bysecond60 parse |
| Reject COUNT with UNTIL | count+until, count+until lenient, count+until warning |
| Reject forbidden combinations | byweekno+monthly, byday ordinal weekly, bymonthday+weekly, interval0 / interval 0 |
| UNTIL type matches DTSTART | until DATE / until DATE vs DT |
| Case-insensitive names and values | lowercase |
| Year 0 to 9999 | year0, minyear |
| DTSTART as UTC, floating or TZID | tzid |
| DTSTART as a DATE value | dtstart DATE byhour / dtstart DATE |
| Ignore BYHOUR, BYMINUTE, BYSECOND with a DATE DTSTART | dtstart DATE byhour / dtstart DATE |
| Times in a daylight-saving gap | dst gap daily, dst hourly |
| Quoted TZID parameter | tzid quoted / quoted tzid |
| TZID Go or Python cannot load | tzid windows, tzinfos (Python); Go has no resolver parameter in go doc |
| VTIMEZONE definitions | No VTIMEZONE parser in either API |
| RDATE and EXDATE as DATE-TIME | set string, exrule |
| RDATE and EXDATE as DATE | rdate DATE, set string DATE roundtrip, exdate DATE |
| RDATE as PERIOD | rdate PERIOD |
| Several RRULEs in one set | multi rrule |
| EXRULE | exrule |
| Folded lines and CRLF | folded, crlf only |
| Ignore unknown parameters | ignored param |
| Write a rule as text | str (Python); String() in go doc |
| Write a whole set as text that parses back | set string, set string DATE roundtrip, set str / rruleset str |
| Lazy iteration | API: rrule iterator, Iterator() in go doc |
| All, between, before, after with an inclusive flag | between; API listing |
| Next N occurrences after a time | xafter |
| Count occurrences | count() |
| Membership test | contains |
| Copy a rule with changes | replace |
| Index access | getitem |
| Result caching | count() uses cache=True; Go has no cache option in go doc |
| Concurrent iteration of one value | Python: read from source (rrulebase._iter_cached and its lock). Go: TestConcurrentIteration under -race |
| BYEASTER | byeaster |
| RSCALE and SKIP | rscale / rscale skip |
| Calendar arithmetic | relativedelta |
| Gap and fold helpers | tz helpers |
| Standalone Easter dates | easter methods; Go keeps easter() unexported |
| Free-form date parsing | parser; Go parses only RFC 5545 forms |
