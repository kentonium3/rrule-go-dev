//go:build pcbaseline
// +build pcbaseline

// Baseline parse calls: the v1.10.0 functions. v1.10.0 has no ErrNonConformingRule.
package main

import (
	"time"

	rrule "github.com/kentonium3/rrule-go"
)

func parseOption(s string, loc *time.Location) (*rrule.ROption, error) {
	return rrule.StrToROptionInLocation(s, loc)
}

func parseSet(lines []string, loc *time.Location) (*rrule.Set, error) {
	return rrule.StrSliceToRRuleSetInLoc(lines, loc)
}

func parseRRule(s string) (*rrule.RRule, error) {
	return rrule.StrToRRule(s)
}

func nonconforming(e error) bool {
	return false
}
