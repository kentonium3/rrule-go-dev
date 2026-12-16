//go:build ignore
// +build ignore

// Candidate side of the cancellation differential: under each of three
// contexts that are never cancelled, IteratorContext must yield what Iterator
// yields and BetweenContext must return what Between returns, with a nil
// error. Between's answers come from the shared part.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/kentonium3/rrule-go"
)

type contextual interface {
	IteratorContext(ctx context.Context) (rrule.Next, func() error)
	BetweenContext(ctx context.Context, after, before time.Time, inc bool) ([]time.Time, error)
}

func selfCheck(c Case, s schedule, occ []time.Time, between []string) ([]string, map[string]int) {
	cs := s.(contextual)
	withCancel, cancel := context.WithCancel(context.Background())
	defer cancel()
	withDeadline, cancelDeadline := context.WithTimeout(context.Background(), time.Hour)
	defer cancelDeadline()
	contexts := []struct {
		name string
		ctx  context.Context
	}{{"background", context.Background()}, {"cancel", withCancel}, {"deadline", withDeadline}}
	var diffs []string
	checked := map[string]int{}
	want := digest(occ)
	for _, k := range contexts {
		next, errFn := cs.IteratorContext(k.ctx)
		got := take(next, len(occ))
		// When Iterator gave fewer than occLimit values it ended: so must this.
		if len(occ) < occLimit {
			if v, ok := next(); ok {
				got = append(got, v)
			}
		}
		if d := digest(got); d != want || errFn() != nil {
			diffs = append(diffs, fmt.Sprintf("%s IteratorContext: %s, err %v; Iterator %s", k.name, d, errFn(), want))
		}
		checked[k.name]++
		i := 0
		for _, w := range windows(c, s) {
			for _, inc := range []bool{true, false} {
				got, err := cs.BetweenContext(k.ctx, w[0], w[1], inc)
				e := between[i]
				i++
				if d := digest(got); d != e || err != nil {
					diffs = append(diffs, fmt.Sprintf("%s BetweenContext %v inc=%v: %s, err %v; Between %s", k.name, w, inc, d, err, e))
				}
				checked[k.name]++
			}
		}
	}
	return diffs, checked
}
