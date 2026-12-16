//go:build ignore
// +build ignore

// Driver for the cancellation differential, shared part. The runner copies this
// file and one of baseline.go (built against v1.12.2) or candidate.go (built
// against the candidate tree) into a tree and builds them together.
//
// For each case it prints the schedule's String(), its first occurrences from
// Iterator and Between over the case's windows, as digests. The candidate side
// also checks IteratorContext and BetweenContext against Iterator and Between
// under three contexts. After a timeout it exits with status 3; the runner
// restarts it after that case.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
	"time"

	"github.com/kentonium3/rrule-go"
)

// Case is one rule or set, parsed as set text with Loc as the default
// location. Form "rule" uses the set's RRULE alone. Fixed and Instant are the
// rule forms of repro 15: Lines hold one RRULE fragment, and the rule starts
// in a fixed zone or at an exact instant. Windows are RFC 3339 pairs; without
// them, three windows are taken relative to the schedule's DTSTART.
type Case struct {
	ID      string      `json:"id"`
	Groups  []string    `json:"groups"`
	Lenient bool        `json:"lenient,omitempty"`
	Lines   []string    `json:"lines"`
	Loc     string      `json:"loc,omitempty"`
	Form    string      `json:"form"`
	Fixed   *Fixed      `json:"fixed,omitempty"`
	Instant *Instant    `json:"instant,omitempty"`
	Windows [][2]string `json:"windows,omitempty"`
}

type Fixed struct {
	Name   string `json:"name"`
	Offset int    `json:"offset"`
	Start  string `json:"start"` // 20060102T150405, wall clock in the zone
	Until  string `json:"until"` // 20060102T150405Z
}

type Instant struct {
	Zone  string `json:"zone"`
	Unix  int64  `json:"unix"`
	Until string `json:"until"` // 20060102T150405Z
}

type Result struct {
	ID      string   `json:"id"`
	String  string   `json:"string"`
	Error   string   `json:"error"`
	Count   int      `json:"count"`
	Occ     string   `json:"occ"`
	Between []string `json:"between,omitempty"`
	// Self lists the candidate's own disagreements between the context and
	// plain methods; Checked counts the comparisons made, per context.
	Self    []string       `json:"self,omitempty"`
	Checked map[string]int `json:"checked,omitempty"`
	Status  string         `json:"status"` // end or timeout
	Millis  int64          `json:"ms"`
}

// occLimit is how many occurrences each side takes from Iterator.
const occLimit = 2000

type schedule interface {
	Between(after, before time.Time, inc bool) []time.Time
	GetDTStart() time.Time
	String() string
}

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
	parser := rrule.Parser{Lenient: c.Lenient}
	if c.Fixed != nil || c.Instant != nil {
		opt, err := parser.ROption(strings.Join(c.Lines, "\n"), time.UTC)
		if err != nil {
			return nil, err
		}
		var until string
		if c.Fixed != nil {
			zone := time.FixedZone(c.Fixed.Name, c.Fixed.Offset)
			if opt.Dtstart, err = time.ParseInLocation("20060102T150405", c.Fixed.Start, zone); err != nil {
				return nil, err
			}
			until = c.Fixed.Until
		} else {
			zone, err := time.LoadLocation(c.Instant.Zone)
			if err != nil {
				return nil, err
			}
			opt.Dtstart = time.Unix(c.Instant.Unix, 0).In(zone)
			until = c.Instant.Until
		}
		if opt.Until, err = time.Parse("20060102T150405Z", until); err != nil {
			return nil, err
		}
		return rrule.NewRRule(*opt)
	}
	loc := time.UTC
	if c.Loc != "" {
		var err error
		if loc, err = time.LoadLocation(c.Loc); err != nil {
			return nil, err
		}
	}
	set, err := parser.RRuleSetFromLines(c.Lines, loc)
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

func take(next rrule.Next, limit int) []time.Time {
	var out []time.Time
	for len(out) < limit {
		v, ok := next()
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}

// digest names each time with its location, so a location change is a
// difference too.
func digest(ts []time.Time) string {
	var b strings.Builder
	for _, t := range ts {
		b.WriteString(t.Format(time.RFC3339))
		b.WriteString(" ")
		b.WriteString(t.Location().String())
		b.WriteString("\n")
	}
	return fmt.Sprintf("%d:%x", len(ts), sha256.Sum256([]byte(b.String())))
}

func windows(c Case, s schedule) [][2]time.Time {
	if len(c.Windows) == 0 {
		t, day := s.GetDTStart(), 24*time.Hour
		return [][2]time.Time{{t.Add(-5 * day), t.Add(2 * day)}, {t.Add(day), t.Add(30 * day)}, {t.Add(100 * day), t.Add(400 * day)}}
	}
	var out [][2]time.Time
	for _, w := range c.Windows {
		a, err := time.Parse(time.RFC3339, w[0])
		must(err)
		b, err := time.Parse(time.RFC3339, w[1])
		must(err)
		out = append(out, [2]time.Time{a, b})
	}
	return out
}

func evaluate(c Case, s schedule, res *Result) {
	occ := take(iterator(s), occLimit)
	res.Count = len(occ)
	res.Occ = digest(occ)
	for _, w := range windows(c, s) {
		for _, inc := range []bool{true, false} {
			res.Between = append(res.Between, digest(s.Between(w[0], w[1], inc)))
		}
	}
	res.Self, res.Checked = selfCheck(c, s, occ, res.Between)
}

func main() {
	casesFile := flag.String("cases", "", "case file (JSON array)")
	from := flag.Int("from", 0, "first case index")
	to := flag.Int("to", -1, "end case index (exclusive); -1 for all")
	timeout := flag.Duration("timeout", 5*time.Second, "per-case time limit")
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
			evaluate(c, s, &res)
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
