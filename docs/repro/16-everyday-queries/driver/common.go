//go:build ignore
// +build ignore

// Driver for the everyday-queries differential, shared part. The runner copies
// this file and one of baseline.go (compositions, built against v1.12.2) or
// candidate.go (the new methods) into a tree and builds them together, so each
// side answers with its own tree's code.
//
// With -plan it prints each case's occurrences, which the runner uses to choose
// the query times. Otherwise it answers each case's queries and prints one JSON
// line per case. After a timeout it exits with status 3, since the iteration
// cannot be stopped; the runner restarts it after that case.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/kentonium3/rrule-go"
)

// Case is one rule or set, parsed as set text with Loc as the default
// location. Form "rule" queries the set's RRULE alone. Unbounded cases have no
// COUNT or UNTIL: the plan takes only their first occurrences, and the
// baseline does not answer their count.
type Case struct {
	ID        string   `json:"id"`
	Groups    []string `json:"groups"`
	Lenient   bool     `json:"lenient,omitempty"`
	Lines     []string `json:"lines"`
	Loc       string   `json:"loc,omitempty"`
	Form      string   `json:"form"`
	Unbounded bool     `json:"unbounded,omitempty"`
	Queries   []Query  `json:"queries,omitempty"`
}

// Query is one call. T is RFC 3339 with nanoseconds, or empty for the zero
// time; Loc names the location T is given in (default UTC).
type Query struct {
	Kind string `json:"kind"` // aftern, count or contains
	T    string `json:"t,omitempty"`
	Loc  string `json:"loc,omitempty"`
	N    int    `json:"n,omitempty"`
	Inc  bool   `json:"inc,omitempty"`
}

type Result struct {
	ID      string   `json:"id"`
	String  string   `json:"string"`
	Error   string   `json:"error"`
	Occ     []string `json:"occ,omitempty"`
	Ended   bool     `json:"ended,omitempty"`
	Answers []string `json:"answers,omitempty"`
	Status  string   `json:"status"` // end or timeout
	Millis  int64    `json:"ms"`
}

// schedule is the part of *RRule and *Set both sides may use.
type schedule interface {
	All() []time.Time
	After(time.Time, bool) time.Time
	String() string
}

// planLimit is how many occurrences the plan takes from an unbounded case.
const planLimit = 60

// iterator returns s's iterator; RRule and Set declare it with different
// result types.
func iterator(s schedule) rrule.Next {
	switch v := s.(type) {
	case *rrule.RRule:
		return v.Iterator()
	case *rrule.Set:
		return v.Iterator()
	}
	panic("unknown schedule")
}

func load(c Case) (schedule, error) {
	loc := time.UTC
	if c.Loc != "" {
		var err error
		if loc, err = time.LoadLocation(c.Loc); err != nil {
			return nil, err
		}
	}
	set, err := rrule.Parser{Lenient: c.Lenient}.RRuleSetFromLines(c.Lines, loc)
	if err != nil {
		return nil, err
	}
	if c.Form == "rule" {
		r := set.GetRRule()
		if r == nil {
			return nil, fmt.Errorf("case %s: form rule without an RRULE", c.ID)
		}
		return r, nil
	}
	return set, nil
}

func queryTime(q Query) time.Time {
	if q.T == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339Nano, q.T)
	must(err)
	if q.Loc != "" {
		loc, err := time.LoadLocation(q.Loc)
		must(err)
		t = t.In(loc)
	}
	return t
}

func formatTimes(ts []time.Time) string {
	if ts == nil {
		return "<nil>"
	}
	parts := make([]string, len(ts))
	for i, t := range ts {
		parts[i] = t.UTC().Format(time.RFC3339)
	}
	text := strings.Join(parts, ",")
	if len(ts) <= 8 {
		return "[" + text + "]"
	}
	// Long lists compare by digest, which keeps the output small.
	return fmt.Sprintf("[%d: %s .. %s sha256:%x]", len(ts), parts[0], parts[len(ts)-1], sha256.Sum256([]byte(text)))
}

// answer runs one query with this side's implementation.
func answer(c Case, s schedule, q Query) string {
	dt := queryTime(q)
	switch q.Kind {
	case "aftern":
		return formatTimes(afterN(c, s, dt, q.N, q.Inc))
	case "count":
		return count(c, s)
	case "contains":
		return strconv.FormatBool(contains(c, s, dt))
	}
	panic("unknown query kind " + q.Kind)
}

func plan(c Case, s schedule) ([]string, bool) {
	var occ []time.Time
	ended := true
	if c.Unbounded {
		next := iterator(s)
		for len(occ) < planLimit {
			v, ok := next()
			if !ok {
				break
			}
			occ = append(occ, v)
		}
		ended = len(occ) < planLimit
	} else {
		occ = s.All()
	}
	out := make([]string, len(occ))
	for i, v := range occ {
		out[i] = v.UTC().Format(time.RFC3339)
	}
	return out, ended
}

func main() {
	casesFile := flag.String("cases", "", "case file (JSON array)")
	from := flag.Int("from", 0, "first case index")
	to := flag.Int("to", -1, "end case index (exclusive); -1 for all")
	timeout := flag.Duration("timeout", 5*time.Second, "per-case time limit")
	planMode := flag.Bool("plan", false, "print occurrences instead of answering queries")
	flag.Parse()
	data, err := ioutil.ReadFile(*casesFile)
	must(err)
	var cases []Case
	must(json.Unmarshal(data, &cases))
	if *to < 0 || *to > len(cases) {
		*to = len(cases)
	}
	out := json.NewEncoder(os.Stdout)
	for _, c := range cases[*from:*to] {
		res := Result{ID: c.ID, Status: "end"}
		s, err := load(c)
		if err != nil {
			res.Error = err.Error()
			must(out.Encode(res))
			continue
		}
		res.String = s.String()
		done := make(chan struct{})
		begin := time.Now()
		go func() {
			if *planMode {
				res.Occ, res.Ended = plan(c, s)
			} else {
				res.Answers = make([]string, len(c.Queries))
				for i, q := range c.Queries {
					res.Answers[i] = answer(c, s, q)
				}
			}
			close(done)
		}()
		select {
		case <-done:
			res.Millis = time.Since(begin).Milliseconds()
		case <-time.After(*timeout):
			must(out.Encode(Result{ID: c.ID, String: res.String, Status: "timeout", Millis: time.Since(begin).Milliseconds()}))
			os.Exit(3)
		}
		must(out.Encode(res))
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
