//go:build ignore
// +build ignore

package main

import (
	"errors"
	"time"
)

// parseVTimezone stands in for rrule.ParseVTimezone, which v1.14.0 does not
// have.
func parseVTimezone(text string) (*time.Location, error) {
	return nil, errors.New("ParseVTimezone: not in this version")
}
