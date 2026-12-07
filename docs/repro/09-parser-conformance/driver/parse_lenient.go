//go:build pclenient
// +build pclenient

// Candidate lenient parsing: rrule.Parser{Lenient: true}.
package main

import (
	"errors"
	"time"

	rrule "github.com/kentonium3/rrule-go"
)

func parseOption(s string, loc *time.Location) (*rrule.ROption, error) {
	return rrule.Parser{Lenient: true}.ROption(s, loc)
}

func parseSet(lines []string, loc *time.Location) (*rrule.Set, error) {
	return rrule.Parser{Lenient: true}.RRuleSetFromLines(lines, loc)
}

func parseRRule(s string) (*rrule.RRule, error) {
	return rrule.Parser{Lenient: true}.RRule(s)
}

func nonconforming(e error) bool {
	return errors.Is(e, rrule.ErrNonConformingRule)
}
