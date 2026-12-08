//go:build ignore
// +build ignore

// Probe rrule-go for the rows of docs/features.json. Run from the repository root:
//
//	go run ./tools/features/probe/probe.go
//
// Each line names a probe and shows OK with the result, ERR with the error,
// or PANIC. See README.md for how each row maps to a probe.
package main

import (
	"fmt"
	"time"

	rrule "github.com/kentonium3/rrule-go"
)

func t(name string, f func() (interface{}, error)) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", name, r)
		}
	}()
	v, err := f()
	if err != nil {
		fmt.Printf("%s: ERR %v\n", name, err)
		return
	}
	fmt.Printf("%s: OK %v\n", name, v)
}
func rr(s string) func() (interface{}, error) {
	return func() (interface{}, error) {
		r, err := rrule.StrToRRule("DTSTART:20270101T090000Z\nRRULE:" + s)
		if err != nil {
			return nil, err
		}
		return r.All(), nil
	}
}
func rs(s string) func() (interface{}, error) {
	return func() (interface{}, error) {
		r, err := rrule.StrToRRuleSet(s)
		if err != nil {
			return nil, err
		}
		return r.All(), nil
	}
}
func rsl(s string) func() (interface{}, error) {
	return func() (interface{}, error) {
		r, err := rrule.Parser{Lenient: true}.RRuleSet(s)
		if err != nil {
			return nil, err
		}
		return r.All(), nil
	}
}
func main() {
	t("secondly", rr("FREQ=SECONDLY;COUNT=2"))
	t("bysetpos", rr("FREQ=MONTHLY;BYDAY=MO,TU,WE,TH,FR;BYSETPOS=-1;COUNT=2"))
	t("byweekno", rr("FREQ=YEARLY;BYWEEKNO=20;BYDAY=MO;COUNT=1"))
	t("byeaster", rr("FREQ=YEARLY;BYEASTER=0;COUNT=1"))
	t("byyearday-neg", rr("FREQ=YEARLY;BYYEARDAY=-1;COUNT=1"))
	t("bysecond60", rr("FREQ=MINUTELY;BYSECOND=60;COUNT=1"))
	t("count+until", rr("FREQ=DAILY;COUNT=2;UNTIL=20270105T000000Z"))
	t("count+until lenient", rsl("DTSTART:20270101T090000Z\nRRULE:FREQ=DAILY;COUNT=2;UNTIL=20270105T000000Z"))
	t("byweekno+monthly", rr("FREQ=MONTHLY;BYWEEKNO=2;COUNT=1"))
	t("byday ordinal weekly", rr("FREQ=WEEKLY;BYDAY=1MO;COUNT=1"))
	t("lowercase", rr("freq=daily;count=1"))
	t("x-name part", rr("FREQ=DAILY;COUNT=1;X-FOO=1"))
	t("folded", rs("DTSTART:20270101T090000Z\r\nRRULE:FREQ=DAILY;\r\n COUNT=2"))
	t("tzid", rs("DTSTART;TZID=America/New_York:20270101T090000\nRRULE:FREQ=DAILY;COUNT=1"))
	t("tzid quoted (same input as quoted tzid in probe.py)", rs("DTSTART;TZID=\"America/New_York\":20270101T090000\nRRULE:FREQ=DAILY;COUNT=1"))
	t("multi rrule", rs("DTSTART:20270101T090000Z\nRRULE:FREQ=WEEKLY;BYDAY=MO;COUNT=2\nRRULE:FREQ=WEEKLY;BYDAY=FR;COUNT=2"))
	t("exrule", rs("DTSTART:20270101T090000Z\nRRULE:FREQ=DAILY;COUNT=5\nEXRULE:FREQ=DAILY;INTERVAL=2;COUNT=3"))
	t("rdate DATE", rs("DTSTART:20270101T090000Z\nRRULE:FREQ=DAILY;COUNT=1\nRDATE;VALUE=DATE:20270110"))
	t("rdate PERIOD", rs("DTSTART:20270101T090000Z\nRRULE:FREQ=DAILY;COUNT=1\nRDATE;VALUE=PERIOD:20270110T090000Z/PT1H"))
	t("dtstart DATE byhour", rs("DTSTART;VALUE=DATE:20270101\nRRULE:FREQ=DAILY;COUNT=1;BYHOUR=9"))
	t("ignored param", rs("DTSTART;X-FOO=1:20270101T090000Z\nRRULE:FREQ=DAILY;COUNT=1"))
	t("set string", func() (interface{}, error) {
		s, err := rrule.StrToRRuleSet("DTSTART:20270101T090000Z\nRRULE:FREQ=DAILY;COUNT=2\nEXDATE:20270102T090000Z")
		if err != nil {
			return nil, err
		}
		return s.String(), nil
	})
	t("set string DATE roundtrip", func() (interface{}, error) {
		s, err := rrule.StrToRRuleSet("DTSTART;VALUE=DATE:20270101\nRRULE:FREQ=DAILY;COUNT=2\nEXDATE;VALUE=DATE:20270102")
		if err != nil {
			return nil, err
		}
		return s.String(), nil
	})
	ny, _ := time.LoadLocation("America/New_York")
	t("dst gap daily", func() (interface{}, error) {
		r, err := rrule.NewRRule(rrule.ROption{Freq: rrule.DAILY, Count: 2, Dtstart: time.Date(2027, 3, 13, 2, 30, 0, 0, ny)})
		if err != nil {
			return nil, err
		}
		return r.All(), nil
	})
	t("dst hourly", func() (interface{}, error) {
		r, err := rrule.NewRRule(rrule.ROption{Freq: rrule.HOURLY, Count: 3, Dtstart: time.Date(2027, 3, 14, 1, 0, 0, 0, ny)})
		if err != nil {
			return nil, err
		}
		return r.All(), nil
	})
	t("feb30", rr("FREQ=MONTHLY;BYMONTHDAY=30;COUNT=2"))
	t("rscale", rr("RSCALE=GREGORIAN;FREQ=MONTHLY;SKIP=FORWARD;COUNT=2"))
	t("until DATE", rr("FREQ=DAILY;UNTIL=20270103"))
	t("interval0", rr("FREQ=DAILY;INTERVAL=0;COUNT=1"))
	t("year0", rs("DTSTART:00000101T000000Z\nRRULE:FREQ=MONTHLY;COUNT=2"))
}
