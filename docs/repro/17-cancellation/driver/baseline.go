//go:build ignore
// +build ignore

// Baseline side of the cancellation differential: v1.12.2 has no context
// methods, so it only lists occurrences and windows.
package main

import "time"

func selfCheck(c Case, s schedule, occ []time.Time, between []string) ([]string, map[string]int) {
	return nil, nil
}
