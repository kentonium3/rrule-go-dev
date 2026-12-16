//go:build ignore
// +build ignore

// Baseline side of the everyday-queries differential: each query answered by
// its composition on v1.12.2 code, the answer the new methods must equal.
// Built with common.go against a copy of the v1.12.2 module.
package main

import (
	"strconv"
	"time"
)

// afterN: the first occurrence After(dt, inc) would return and the ones that
// follow it, at most n. A bounded case reads All(), so a zero-time RDATE is
// not mistaken for "none"; an unbounded case chains After calls, which is the
// composition kentonium3/rrule-go#42 replaces.
func afterN(c Case, s schedule, dt time.Time, n int, inc bool) []time.Time {
	result := []time.Time{}
	if c.Unbounded {
		v := s.After(dt, inc)
		for len(result) < n && !v.IsZero() {
			result = append(result, v)
			v = s.After(v, false)
		}
		return result
	}
	all := all(s)
	i := 0
	for i < len(all) && !(inc && !all[i].Before(dt) || !inc && all[i].After(dt)) {
		i++
	}
	for ; i < len(all) && len(result) < n; i++ {
		result = append(result, all[i])
	}
	return result
}

// allCache keeps each schedule's All(), which every query of a bounded case
// reads; a driver runs one case at a time.
var allCache = map[schedule][]time.Time{}

func all(s schedule) []time.Time {
	if v, ok := allCache[s]; ok {
		return v
	}
	v := s.All()
	allCache[s] = v
	return v
}

// count: len(All()). Not answered for an unbounded case, which the methods
// refuse by policy.
func count(c Case, s schedule) string {
	if c.Unbounded {
		return "skip"
	}
	return strconv.Itoa(len(all(s)))
}

// contains: the first occurrence at or after dt exists and is dt. A bounded
// case reads it from All(), which v1.12.2 builds once per case (a zoned rule
// with UNTIL that rarely matches is slow to walk there, kentonium3/rrule-go#46);
// an unbounded case walks the iterator.
func contains(c Case, s schedule, dt time.Time) bool {
	if !c.Unbounded {
		for _, v := range all(s) {
			if !v.Before(dt) {
				return v.Equal(dt)
			}
		}
		return false
	}
	next := iterator(s)
	for {
		v, ok := next()
		if !ok {
			return false
		}
		if !v.Before(dt) {
			return v.Equal(dt)
		}
	}
}
