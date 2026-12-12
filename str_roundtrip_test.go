package rrule

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io/ioutil"
	"strings"
	"testing"
	"time"
)

// TestRoundTripCorpora checks the round-trip property (FR-011, research
// R-10a) over every row of every golden corpus: a set that parses, has a
// DTSTART and prints non-empty text gives, parsed again by the same Parser
// with the same default location, the same occurrences and the same String().
// A set without a DTSTART is anchored when it is built, so only its String()
// is compared.
func TestRoundTripCorpora(t *testing.T) {
	corpora := []string{
		"docs/repro/05-07-backlog/golden/corpus-dst.json",
		"docs/repro/05-07-backlog/golden/corpus-forms.json",
		"docs/repro/08-dst-gap/corpus-gap.json",
		"docs/repro/09-parser-conformance/corpus-conformance.json",
		"docs/repro/10-crashes-and-races/corpus-year0.json",
		"docs/repro/12-calendar-text-interop/corpus-content-lines.json",
	}
	var full, stringOnly int
	kinds := map[string]int{} // sets compared in full, by default-location kind
	for _, path := range corpora {
		b, err := ioutil.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var c struct {
			Cases []struct {
				ID           string `json:"id"`
				Rule         string `json:"rule"`
				Location     string `json:"location"`
				LocationKind string `json:"location_kind"`
				Offset       int    `json:"offset"`
			} `json:"cases"`
		}
		if err := json.Unmarshal(b, &c); err != nil {
			t.Fatal(err)
		}
		for _, row := range c.Cases {
			loc, err := roundTripLocation(row.Location, row.LocationKind, row.Offset)
			if err != nil {
				t.Fatalf("%s: location: %v", row.ID, err)
			}
			for _, mode := range []bool{false, true} {
				p := Parser{Lenient: mode}
				if roundTripNamesZone(row.Rule) {
					p.Resolver = roundTripResolver
				}
				first, err := p.RRuleSetFromLines(strings.Split(row.Rule, "\n"), loc)
				if err != nil {
					continue
				}
				text := first.String()
				if text == "" {
					continue
				}
				again, err := p.RRuleSetFromLines(strings.Split(text, "\n"), loc)
				if err != nil {
					t.Errorf("%s lenient=%v: reparse of %q: %v", row.ID, mode, text, err)
					continue
				}
				if got := again.String(); got != text {
					t.Errorf("%s lenient=%v: String() changed:\n first %q\nsecond %q", row.ID, mode, text, got)
				}
				if first.GetDTStart().IsZero() {
					stringOnly++
					continue
				}
				full++
				switch {
				case row.LocationKind != "":
					kinds[row.LocationKind]++
				case row.Location != "":
					kinds["named"]++
				default:
					kinds["utc"]++
				}
				if a, b := roundTripOccurrences(first), roundTripOccurrences(again); a != b {
					t.Errorf("%s lenient=%v: occurrences changed for %q:\n first %s\nsecond %s", row.ID, mode, text, a, b)
				}
			}
		}
	}
	t.Logf("round trip: %d sets compared in full, %d by String() only; full by location: %v", full, stringOnly, kinds)
	// Measured on 2026-12-12: 1163 sets in full and 23 by String() only, over
	// both modes (rule-only rows have no property lines and do not parse as
	// sets). A lower count means rows are being skipped by mistake.
	if full < 1100 || stringOnly < 20 {
		t.Errorf("too few rows checked: %d full, %d String() only", full, stringOnly)
	}
	// Each kind of default location the corpora use must be exercised.
	for _, kind := range []string{"utc", "named", "fixed", "tzif"} {
		if kinds[kind] == 0 {
			t.Errorf("no set compared in full with a %s default location", kind)
		}
	}
}

// roundTripResolver is the 12 comparator's fixed test table.
var roundTripZones = map[string]string{
	"Eastern Standard Time": "America/New_York",
	"Custom:East":           "", // a fixed zone whose Go name nothing can load
	"Pacific;Test":          "America/Los_Angeles",
	"Tokyo,Std":             "Asia/Tokyo",
}

var roundTripResolver = TZIDResolverFunc(func(name string) (*time.Location, error) {
	zone, ok := roundTripZones[name]
	if !ok {
		return nil, errors.New("not in the test table")
	}
	if zone == "" {
		return time.FixedZone("CustomEast", -5*3600), nil
	}
	return time.LoadLocation(zone)
})

func roundTripNamesZone(text string) bool {
	for name := range roundTripZones {
		if strings.Contains(text, name) {
			return true
		}
	}
	return false
}

// roundTripLocation builds a row's default location as the 09 driver does.
func roundTripLocation(name, kind string, offset int) (*time.Location, error) {
	switch {
	case kind == "fixed":
		return time.FixedZone(name, offset), nil
	case kind == "tzif":
		data := make([]byte, 54)
		copy(data, "TZif")
		binary.BigEndian.PutUint32(data[36:40], 1)
		binary.BigEndian.PutUint32(data[40:44], 4)
		binary.BigEndian.PutUint32(data[44:48], uint32(offset))
		copy(data[50:], "XTZ\x00")
		return time.LoadLocationFromTZData(name, data)
	case name != "":
		return time.LoadLocation(name)
	}
	return time.UTC, nil
}

// roundTripOccurrences gives the first 200 occurrences, bounded.
func roundTripOccurrences(s *Set) string {
	var out []string
	next := s.Iterator()
	for i := 0; i < 200; i++ {
		v, ok := next()
		if !ok {
			break
		}
		out = append(out, v.Format(time.RFC3339))
	}
	return strings.Join(out, ",")
}
