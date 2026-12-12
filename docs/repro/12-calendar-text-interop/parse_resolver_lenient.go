//go:build pc12lenient
// +build pc12lenient

// Candidate lenient parsing for the 12 comparator: the 09 driver's
// parse_lenient.go plus a fixed test resolver. The comparator copies this file
// and the driver's main.go into a build directory and names both files, so
// the build tag only keeps go build ./... and go vet ./... away from it.
//
// The resolver is used only for text that names a zone in its table; all
// other text parses with the plain Parser, exactly as parse_lenient.go does.
// Otherwise a row with an unloadable zone and no resolver row in mind would
// report the resolver's error instead of v1.11.1's.
package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	rrule "github.com/kentonium3/rrule-go"
)

// resolverZones is the fixed table. Its names contain a space, ':', ';' and
// ',' so the rows cover quoting.
var resolverZones = map[string]string{
	"Eastern Standard Time": "America/New_York",
	"Custom:East":           "", // a fixed zone whose Go name nothing can load
	"Pacific;Test":          "America/Los_Angeles",
	"Tokyo,Std":             "Asia/Tokyo",
}

var testResolver = rrule.TZIDResolverFunc(func(name string) (*time.Location, error) {
	zone, ok := resolverZones[name]
	if !ok {
		return nil, fmt.Errorf("not in the test table")
	}
	if zone == "" {
		return time.FixedZone("CustomEast", -5*3600), nil
	}
	return time.LoadLocation(zone)
})

func namesResolverZone(text string) bool {
	for name := range resolverZones {
		if strings.Contains(text, name) {
			return true
		}
	}
	return false
}

func parser(text string) rrule.Parser {
	if namesResolverZone(text) {
		return rrule.Parser{Lenient: true, Resolver: testResolver}
	}
	return rrule.Parser{Lenient: true}
}

func parseOption(s string, loc *time.Location) (*rrule.ROption, error) {
	return parser(s).ROption(s, loc)
}

func parseSet(lines []string, loc *time.Location) (*rrule.Set, error) {
	return parser(strings.Join(lines, "\n")).RRuleSetFromLines(lines, loc)
}

func parseRRule(s string) (*rrule.RRule, error) {
	return parser(s).RRule(s)
}

func nonconforming(e error) bool {
	return errors.Is(e, rrule.ErrNonConformingRule)
}
