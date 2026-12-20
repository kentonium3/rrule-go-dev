//go:build ignore
// +build ignore

// The driver for comparator 25 (../main.go). It is built against each tree
// with one of zone_candidate.go or zone_baseline.go, runs every row and
// prints the results as JSON. The rows are the same on both sides; only
// parseVTimezone differs, since v1.14.0 has no ParseVTimezone.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/kentonium3/rrule-go"
)

type result struct {
	ID          string   `json:"id"`
	String      string   `json:"string,omitempty"`
	Error       string   `json:"error,omitempty"`
	Occurrences []string `json:"occurrences,omitempty"`
}

func instants(ts []time.Time) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.Format(time.RFC3339) + "[" + t.Location().String() + "]"
	}
	return out
}

func setResult(id string, s *rrule.Set, err error) result {
	if err != nil {
		return result{ID: id, Error: err.Error()}
	}
	return result{ID: id, String: s.String(), Occurrences: instants(s.All())}
}

func ruleResult(id string, r *rrule.RRule, err error) result {
	if err != nil {
		return result{ID: id, Error: err.Error()}
	}
	return result{ID: id, String: r.String(), Occurrences: instants(r.All())}
}

// Fixtures.

const rule = "DTSTART;TZID=America/New_York:20250307T090000\nRRULE:FREQ=DAILY;COUNT=3"

// outlookEastern is a VTIMEZONE as Outlook and Exchange write it: every
// DTSTART at 1601-01-01 02:00, off its rule's dates.
const outlookEastern = `BEGIN:VTIMEZONE
TZID:Eastern Standard Time
BEGIN:STANDARD
DTSTART:16010101T020000
TZOFFSETFROM:-0400
TZOFFSETTO:-0500
RRULE:FREQ=YEARLY;BYDAY=1SU;BYMONTH=11
END:STANDARD
BEGIN:DAYLIGHT
DTSTART:16010101T020000
TZOFFSETFROM:-0500
TZOFFSETTO:-0400
RRULE:FREQ=YEARLY;BYDAY=2SU;BYMONTH=3
END:DAYLIGHT
END:VTIMEZONE`

const outlookEvent = "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Example//EN\n" + outlookEastern + `
BEGIN:VEVENT
UID:1
SUMMARY:Stand-up
DTSTART;TZID=Eastern Standard Time:20250307T090000
RRULE:FREQ=DAILY;COUNT=3
END:VEVENT
END:VCALENDAR`

const outlookRule = outlookEastern + "\nDTSTART;TZID=Eastern Standard Time:20250307T090000\nRRULE:FREQ=DAILY;COUNT=3"

// briefExample is the design brief's misread example: a VTIMEZONE defining
// Foo, then a set whose DTSTART names the IANA zone Europe/Berlin.
const briefExample = `BEGIN:VTIMEZONE
TZID:Foo
BEGIN:STANDARD
DTSTART:19701025T030000
RRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU
TZOFFSETFROM:+0200
TZOFFSETTO:+0100
END:STANDARD
END:VTIMEZONE
DTSTART;TZID=Europe/Berlin:20250101T090000
RRULE:FREQ=DAILY;COUNT=2`

// shadowNY defines America/New_York with daylight time from the first Sunday
// of March, a week before IANA's second Sunday.
const shadowNY = `BEGIN:VTIMEZONE
TZID:America/New_York
BEGIN:STANDARD
DTSTART:19701101T020000
TZOFFSETFROM:-0400
TZOFFSETTO:-0500
RRULE:FREQ=YEARLY;BYMONTH=11;BYDAY=1SU
TZNAME:EST
END:STANDARD
BEGIN:DAYLIGHT
DTSTART:19700301T020000
TZOFFSETFROM:-0500
TZOFFSETTO:-0400
RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=1SU
TZNAME:EDT
END:DAYLIGHT
END:VTIMEZONE`

// compiledUTC defines a zone named UTC at +0000 in winter and +0100 in
// summer (research R-7's documented limit).
const compiledUTC = `BEGIN:VTIMEZONE
TZID:UTC
BEGIN:STANDARD
DTSTART:19701025T020000
TZOFFSETFROM:+0100
TZOFFSETTO:+0000
RRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU
END:STANDARD
BEGIN:DAYLIGHT
DTSTART:19700329T010000
TZOFFSETFROM:+0000
TZOFFSETTO:+0100
RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=-1SU
END:DAYLIGHT
END:VTIMEZONE`

// Locations used in code: names with ';', ':' and ',', which only a
// Resolver or ParseVTimezone supplies when text is parsed, and a location
// named UTC with a non-zero offset, which a VTIMEZONE with TZID:UTC
// produces.
var codeZones = []struct {
	key string
	loc *time.Location
}{
	{"semicolon", time.FixedZone("Pac;Test", -8*3600)},
	{"colon", time.FixedZone("Custom:East", -5*3600)},
	{"comma", time.FixedZone("Tokyo,Std", 9*3600)},
	{"utc-plus1", time.FixedZone("UTC", 3600)},
	{"utc-zero", time.FixedZone("UTC", 0)},
	{"time-utc", time.UTC},
	{"new-york", mustLoad("America/New_York")},
}

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// resolver supplies the punctuated names to parsed text.
var resolver = rrule.TZIDResolverFunc(func(name string) (*time.Location, error) {
	for _, z := range codeZones[:3] {
		if z.loc.String() == name {
			return z.loc, nil
		}
	}
	return nil, fmt.Errorf("unknown zone %q", name)
})

func main() {
	var out []result
	add := func(r result) { out = append(out, r) }

	deep := "BEGIN:VCALENDAR\nBEGIN:VEVENT\n" + rule
	var tail string
	for i := 0; i < 12; i++ {
		deep += fmt.Sprintf("\nBEGIN:X-LEVEL%d\nX-PROP:%d", i, i)
		tail = fmt.Sprintf("\nEND:X-LEVEL%d", i) + tail
	}
	deep += tail + "\nEND:VEVENT\nEND:VCALENDAR"
	setRows := []struct{ id, text string }{
		// Compatibility rows (brief section 1): unchanged.
		{"compat-vevent", "BEGIN:VEVENT\n" + rule + "\nEND:VEVENT"},
		{"compat-vcalendar", "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Example//EN\n" + rule + "\nEND:VCALENDAR"},
		{"compat-vcalendar-vevent", "BEGIN:VCALENDAR\nVERSION:2.0\nBEGIN:VEVENT\nUID:1\n" + rule +
			"\nRDATE;TZID=America/New_York:20250320T090000\nEXDATE;TZID=America/New_York:20250308T090000\nEND:VEVENT\nEND:VCALENDAR"},
		{"compat-valarm", "BEGIN:VEVENT\n" + rule + "\nBEGIN:VALARM\nACTION:DISPLAY\nTRIGGER:-PT15M\nDESCRIPTION:Reminder\nEND:VALARM\nEND:VEVENT"},
		{"compat-lower-case", "begin:vevent\n" + rule + "\nend:vevent"},
		{"compat-deep-nesting", deep},
		{"compat-zone-free", rule + "\nRDATE:20250320T120000Z"},
		{"compat-zone-free-error", rule + "\nRDATE:2025032"},
		// Changed rows.
		{"changed-brief-example", briefExample},
		{"changed-outlook-event", outlookEvent},
		{"changed-unbalanced", outlookEastern + "\nBEGIN:VEVENT\n" + rule},
		{"changed-stray-end", rule + "\nEND:VEVENT"},
		{"changed-two-vevents", "BEGIN:VEVENT\n" + rule + "\nEND:VEVENT\nBEGIN:VEVENT\n" +
			"DTSTART;TZID=America/New_York:20250401T090000\nRRULE:FREQ=WEEKLY;COUNT=2\nEND:VEVENT"},
		{"changed-duplicate-tzid", outlookEastern + "\n" + outlookEastern + "\n" +
			"DTSTART;TZID=Eastern Standard Time:20250307T090000\nRRULE:FREQ=DAILY;COUNT=3"},
	}
	ruleRows := []struct{ id, text string }{
		{"compat-zone-free-rule", rule},
		{"changed-brief-example-rule", briefExample},
		{"changed-outlook-rule", outlookRule},
		{"changed-vevent-rule", "BEGIN:VEVENT\n" + rule + "\nEND:VEVENT"},
	}
	for _, mode := range []struct {
		name string
		p    rrule.Parser
	}{{"default", rrule.Parser{}}, {"lenient", rrule.Parser{Lenient: true}}} {
		for _, row := range setRows {
			s, err := mode.p.RRuleSet(row.text)
			add(setResult(row.id+"/"+mode.name, s, err))
		}
		for _, row := range ruleRows {
			r, err := mode.p.RRule(row.text)
			add(ruleResult(row.id+"/"+mode.name, r, err))
		}
	}

	// Writer rows (research R-7): each location used in code for DTSTART
	// (in a rule and in a set), RDATE and EXDATE. A PERIOD RDATE cannot be
	// built in code, so its rows parse text through the Resolver.
	for _, z := range codeZones {
		start := time.Date(2025, 3, 7, 9, 0, 0, 0, z.loc)
		r, err := rrule.NewRRule(rrule.ROption{Freq: rrule.DAILY, Count: 2, Dtstart: start})
		add(ruleResult("writer-"+z.key+"-dtstart-rule", r, err))
		if err != nil {
			continue
		}
		s := &rrule.Set{}
		s.DTStart(start)
		s.RRule(r)
		add(setResult("writer-"+z.key+"-dtstart-set", s, nil))

		utcStart := time.Date(2025, 3, 7, 9, 0, 0, 0, time.UTC)
		ur, _ := rrule.NewRRule(rrule.ROption{Freq: rrule.DAILY, Count: 2, Dtstart: utcStart})
		rd := &rrule.Set{}
		rd.DTStart(utcStart)
		rd.RRule(ur)
		rd.RDate(time.Date(2025, 3, 20, 9, 0, 0, 0, z.loc))
		add(setResult("writer-"+z.key+"-rdate", rd, nil))
		ex := &rrule.Set{}
		ex.DTStart(utcStart)
		ex.RRule(ur)
		ex.ExDate(time.Date(2025, 3, 8, 9, 0, 0, 0, z.loc))
		add(setResult("writer-"+z.key+"-exdate", ex, nil))
	}
	p := rrule.Parser{Resolver: resolver}
	for _, z := range codeZones[:3] {
		text := fmt.Sprintf("DTSTART:20250307T090000Z\nRRULE:FREQ=DAILY;COUNT=2\nRDATE;VALUE=PERIOD;TZID=\"%s\":20250320T090000/PT1H",
			z.loc.String())
		s, err := p.RRuleSet(text)
		add(setResult("writer-"+z.key+"-period", s, err))
		if err == nil {
			back, err := p.RRuleSet(s.String())
			add(setResult("writer-"+z.key+"-period-reread", back, err))
		}
	}
	// A floating PERIOD RDATE read in a location named UTC at +1: its start
	// is written through the UTC conversion, unchanged from v1.14.0.
	{
		utc1 := codeZones[3].loc
		text := []string{"DTSTART:20250307T090000", "RRULE:FREQ=DAILY;COUNT=2", "RDATE;VALUE=PERIOD:20250320T090000/PT1H"}
		s, err := rrule.StrSliceToRRuleSetInLoc(text, utc1)
		add(setResult("writer-utc-plus1-period", s, err))
		if err == nil {
			back, err := rrule.StrSliceToRRuleSetInLoc(strings.Split(s.String(), "\n"), utc1)
			add(setResult("writer-utc-plus1-period-reread", back, err))
		}
	}
	// The punctuated DTSTART, RDATE and EXDATE written, read back through the
	// Resolver.
	for _, z := range codeZones[:3] {
		start := time.Date(2025, 3, 7, 9, 0, 0, 0, z.loc)
		r, _ := rrule.NewRRule(rrule.ROption{Freq: rrule.DAILY, Count: 3, Dtstart: start})
		s := &rrule.Set{}
		s.DTStart(start)
		s.RRule(r)
		s.RDate(time.Date(2025, 3, 20, 9, 0, 0, 0, z.loc))
		s.ExDate(time.Date(2025, 3, 8, 9, 0, 0, 0, z.loc))
		back, err := p.RRuleSet(s.String())
		add(setResult("writer-"+z.key+"-reread", back, err))
	}

	// The compiled-UTC limit (research R-7): a compiled zone named UTC whose
	// offset changes, used in code, writes a winter DTSTART with Z; read back
	// with the definition, summer occurrences are an hour later.
	if loc, err := parseVTimezone(compiledUTC); err != nil {
		add(result{ID: "limit-compiled-utc", Error: err.Error()})
		add(result{ID: "limit-compiled-utc-reread", Error: err.Error()})
	} else {
		r, err := rrule.NewRRule(rrule.ROption{Freq: rrule.MONTHLY, Count: 7, Dtstart: time.Date(2025, 1, 6, 9, 0, 0, 0, loc)})
		add(ruleResult("limit-compiled-utc", r, err))
		back, err := rrule.StrToRRuleSet(compiledUTC + "\n" + r.String())
		add(setResult("limit-compiled-utc-reread", back, err))
	}

	// Round trips (research R-8).
	// An unknown name, written by name only, restored through the Resolver
	// with ParseVTimezone.
	if s, err := rrule.StrToRRuleSet(outlookEvent); err != nil {
		add(result{ID: "roundtrip-resolver", Error: err.Error()})
	} else {
		rp := rrule.Parser{Resolver: rrule.TZIDResolverFunc(func(name string) (*time.Location, error) {
			if name != "Eastern Standard Time" {
				return nil, fmt.Errorf("unknown zone %q", name)
			}
			return parseVTimezone(outlookEastern)
		})}
		back, err := rp.RRuleSet(s.String())
		add(setResult("roundtrip-resolver", back, err))
	}
	// A definition shadowing an IANA name: read back without the VTIMEZONE,
	// the name loads the IANA zone; with it prepended, the defined zone.
	shadow := shadowNY + "\nDTSTART;TZID=America/New_York:20250301T090000\nRRULE:FREQ=DAILY;COUNT=3"
	if s, err := rrule.StrToRRuleSet(shadow); err != nil {
		add(result{ID: "roundtrip-shadow-without", Error: err.Error()})
		add(result{ID: "roundtrip-shadow-with", Error: err.Error()})
	} else {
		without, err := rrule.StrToRRuleSet(s.String())
		add(setResult("roundtrip-shadow-without", without, err))
		with, err := rrule.StrToRRuleSet(shadowNY + "\n" + s.String())
		add(setResult("roundtrip-shadow-with", with, err))
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
