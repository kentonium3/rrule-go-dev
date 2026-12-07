//go:build pcdefault
// +build pcdefault

// Candidate default parsing: rrule.Parser{}.
package main

import (
	"errors"
	"time"

	rrule "github.com/kentonium3/rrule-go"
)

func parseOption(s string, loc *time.Location) (*rrule.ROption, error) {
	return rrule.Parser{}.ROption(s, loc)
}

func parseSet(lines []string, loc *time.Location) (*rrule.Set, error) {
	return rrule.Parser{}.RRuleSetFromLines(lines, loc)
}

func parseRRule(s string) (*rrule.RRule, error) {
	return rrule.Parser{}.RRule(s)
}

func nonconforming(e error) bool {
	return errors.Is(e, rrule.ErrNonConformingRule)
}
