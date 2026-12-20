//go:build ignore
// +build ignore

package main

import (
	"time"

	"github.com/kentonium3/rrule-go"
)

// parseVTimezone is rrule.ParseVTimezone, which the candidate has.
func parseVTimezone(text string) (*time.Location, error) { return rrule.ParseVTimezone(text) }
