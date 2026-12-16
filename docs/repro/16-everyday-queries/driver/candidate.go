//go:build ignore
// +build ignore

// Candidate side of the everyday-queries differential: each query answered by
// the new method. Built with common.go against the candidate tree and against
// each mutant.
package main

import (
	"errors"
	"strconv"
	"time"

	"github.com/kentonium3/rrule-go"
)

type queries interface {
	AfterN(time.Time, int, bool) []time.Time
	Count() (int, error)
	Contains(time.Time) bool
}

func afterN(c Case, s schedule, dt time.Time, n int, inc bool) []time.Time {
	return s.(queries).AfterN(dt, n, inc)
}

func count(c Case, s schedule) string {
	n, err := s.(queries).Count()
	switch {
	case errors.Is(err, rrule.ErrUnbounded):
		if n != 0 {
			return "unbounded with " + strconv.Itoa(n)
		}
		return "unbounded"
	case err != nil:
		return "error: " + err.Error()
	}
	return strconv.Itoa(n)
}

func contains(c Case, s schedule, dt time.Time) bool {
	return s.(queries).Contains(dt)
}
