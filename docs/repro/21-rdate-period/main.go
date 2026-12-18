//go:build ignore
// +build ignore

// Reproduction for RDATE values of type PERIOD (kentonium3/rrule-go#56) and
// for RDATE and EXDATE date-times in a daylight-saving gap or fold
// (kentonium3/rrule-go#58). Each case prints what the library returns and
// whether it matches RFC 5545; the run ends with RESULT: PASS or FAIL and
// exits non-zero on FAIL. Run from the module root:
//
//	go run ./docs/repro/21-rdate-period/main.go
//
// out-v1.13.0.txt is the output against v1.13.0, which fails.
package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/kentonium3/rrule-go"
)

var failed bool

func check(name, got, want string) {
	status := "ok"
	if got != want {
		status = "WRONG, want " + want
		failed = true
	}
	fmt.Printf("%-34s %s  [%s]\n", name, got, status)
}

func instants(ts []time.Time) string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.UTC().Format(time.RFC3339)
	}
	return strings.Join(out, ",")
}

// parse returns the set's occurrences and String(), or the error, in both
// modes; the modes must agree.
func parse(text string) (occ, str string) {
	var res [2][2]string
	for i, p := range []rrule.Parser{{}, {Lenient: true}} {
		s, err := p.RRuleSet(text)
		if err != nil {
			res[i] = [2]string{"error: " + err.Error(), ""}
			continue
		}
		res[i] = [2]string{instants(s.All()), s.String()}
	}
	if res[0] != res[1] {
		failed = true
		fmt.Printf("modes differ for %q: %q, %q\n", text, res[0], res[1])
	}
	return res[0][0], res[0][1]
}

func main() {
	fmt.Println("# #56 RDATE values of type PERIOD")
	explicit := "DTSTART:20260101T090000Z\nRRULE:FREQ=WEEKLY;COUNT=2\nRDATE;VALUE=PERIOD:20260110T090000Z/20260110T100000Z"
	duration := "DTSTART:20260101T090000Z\nRRULE:FREQ=WEEKLY;COUNT=2\nRDATE;VALUE=PERIOD:20260110T090000Z/PT1H"
	want := "2026-01-01T09:00:00Z,2026-01-08T09:00:00Z,2026-01-10T09:00:00Z"
	for _, c := range []struct{ name, text string }{{"explicit end", explicit}, {"duration", duration}} {
		occ, str := parse(c.text)
		check(c.name+": occurrences", occ, want)
		check(c.name+": String()", strings.Replace(str, "\n", `\n`, -1), strings.Replace(c.text, "\n", `\n`, -1))
		if str != "" {
			again, againStr := parse(str)
			check(c.name+": read back", again+" "+strings.Replace(againStr, "\n", `\n`, -1),
				want+" "+strings.Replace(c.text, "\n", `\n`, -1))
		}
	}
	berlin := "DTSTART:20260101T090000Z\nRRULE:FREQ=WEEKLY;COUNT=2\nRDATE;TZID=Europe/Berlin;VALUE=PERIOD:20260110T090000/20260110T100000"
	occ, _ := parse(berlin)
	check("TZID start: occurrences", occ, "2026-01-01T09:00:00Z,2026-01-08T09:00:00Z,2026-01-10T08:00:00Z")
	occ, _ = parse("DTSTART:20260101T090000Z\nRDATE;VALUE=PERIOD:20260110T100000Z/20260110T090000Z")
	check("reversed period: rejected", occ, "error: RDATE: period end is not after its start: \"20260110T100000Z/20260110T090000Z\"")
	occ, _ = parse("DTSTART:20260101T090000Z\nRRULE:FREQ=DAILY;COUNT=2\nEXDATE;VALUE=PERIOD:20260102T090000Z/PT1H")
	check("EXDATE PERIOD: still rejected", occ, "error: EXDATE: unsupported VALUE=PERIOD")

	fmt.Println()
	fmt.Println("# #58 date-times in a daylight-saving gap or fold (RFC 5545 section 3.3.5)")
	for _, c := range []struct{ name, line, want string }{
		{"New York gap 02:30 RDATE", "RDATE;TZID=America/New_York:20260308T023000", "2026-03-08T07:30:00Z"},
		{"Berlin fold 02:30 RDATE", "RDATE;TZID=Europe/Berlin:20261025T023000", "2026-10-25T00:30:00Z"},
		{"Lord Howe fold 01:45 RDATE", "RDATE;TZID=Australia/Lord_Howe:20260405T014500", "2026-04-04T14:45:00Z"},
	} {
		occ, _ := parse("DTSTART:20260101T120000Z\n" + c.line)
		check(c.name, occ, c.want)
	}
	occ, _ = parse("DTSTART:20261025T003000Z\nRRULE:FREQ=HOURLY;COUNT=3\nEXDATE;TZID=Europe/Berlin:20261025T023000")
	check("Berlin fold 02:30 EXDATE", occ, "2026-10-25T01:30:00Z,2026-10-25T02:30:00Z")
	ny, _ := time.LoadLocation("America/New_York")
	ts, err := rrule.StrToDatesInLoc("20260308T023000", ny)
	got := instants(ts)
	if err != nil {
		got = "error: " + err.Error()
	}
	check("New York gap StrToDatesInLoc", got, "2026-03-08T07:30:00Z")

	if failed {
		fmt.Println("RESULT: FAIL")
		os.Exit(1)
	}
	fmt.Println("RESULT: PASS")
}
