//go:build ignore
// +build ignore

// Driver for the until-every-zone differential. It evaluates the cases in a
// JSON file with whichever rrule-go it is built against, and prints one JSON
// line per case: its String(), error, occurrences in UTC, and whether it ended
// or ran out of time. After a timeout it exits with status 3, since the
// iteration cannot be stopped; the runner restarts it after that case.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
	"time"

	"github.com/kentonium3/rrule-go"
)

// Case is one rule or set. Lines are parsed as a set with Loc as the default
// location. When Fixed is set, Lines hold one RRULE fragment (no DTSTART),
// and the rule starts at Start in a fixed zone, with UNTIL from Until. When
// Instant is set, Lines hold one RRULE fragment and the rule starts at that
// instant in the named zone.
type Case struct {
	ID      string   `json:"id"`
	Groups  []string `json:"groups"`
	Tier    string   `json:"tier"`
	Lenient bool     `json:"lenient,omitempty"`
	Lines   []string `json:"lines"`
	Loc     string   `json:"loc,omitempty"`
	Fixed   *Fixed   `json:"fixed,omitempty"`
	Instant *Instant `json:"instant,omitempty"`
}

// Instant starts a rule (one RRULE fragment in Lines) at an exact instant in
// a named zone, such as the later of two instants sharing a wall clock.
type Instant struct {
	Zone  string `json:"zone"`
	Unix  int64  `json:"unix"`
	Until string `json:"until"` // 20060102T150405Z
}

type Fixed struct {
	Name   string `json:"name"`
	Offset int    `json:"offset"`
	Start  string `json:"start"` // 20060102T150405, wall clock in the zone
	Until  string `json:"until"` // 20060102T150405Z
}

type Result struct {
	ID     string   `json:"id"`
	String string   `json:"string"`
	Error  string   `json:"error"`
	Occ    []string `json:"occ"`
	Status string   `json:"status"` // end or timeout
	Millis int64    `json:"ms"`
}

func evaluate(c Case) (string, string, func() []time.Time) {
	parser := rrule.Parser{Lenient: c.Lenient}
	if c.Fixed != nil {
		opt, err := parser.ROption(strings.Join(c.Lines, "\n"), time.UTC)
		if err != nil {
			return "", err.Error(), nil
		}
		zone := time.FixedZone(c.Fixed.Name, c.Fixed.Offset)
		start, err := time.ParseInLocation("20060102T150405", c.Fixed.Start, zone)
		if err != nil {
			return "", err.Error(), nil
		}
		until, err := time.Parse("20060102T150405Z", c.Fixed.Until)
		if err != nil {
			return "", err.Error(), nil
		}
		opt.Dtstart, opt.Until = start, until
		r, err := rrule.NewRRule(*opt)
		if err != nil {
			return "", err.Error(), nil
		}
		return r.String(), "", r.All
	}
	if c.Instant != nil {
		opt, err := parser.ROption(strings.Join(c.Lines, "\n"), time.UTC)
		if err != nil {
			return "", err.Error(), nil
		}
		zone, err := time.LoadLocation(c.Instant.Zone)
		if err != nil {
			return "", err.Error(), nil
		}
		until, err := time.Parse("20060102T150405Z", c.Instant.Until)
		if err != nil {
			return "", err.Error(), nil
		}
		opt.Dtstart, opt.Until = time.Unix(c.Instant.Unix, 0).In(zone), until
		r, err := rrule.NewRRule(*opt)
		if err != nil {
			return "", err.Error(), nil
		}
		return r.String(), "", r.All
	}
	loc := time.UTC
	if c.Loc != "" {
		var err error
		if loc, err = time.LoadLocation(c.Loc); err != nil {
			return "", err.Error(), nil
		}
	}
	set, err := parser.RRuleSetFromLines(c.Lines, loc)
	if err != nil {
		return "", err.Error(), nil
	}
	return set.String(), "", set.All
}

func main() {
	casesFile := flag.String("cases", "", "case file (JSON array)")
	from := flag.Int("from", 0, "first case index")
	to := flag.Int("to", -1, "end case index (exclusive); -1 for all")
	timeout := flag.Duration("timeout", 3*time.Second, "per-case time limit")
	only := flag.String("only", "", "comma-separated case IDs to run (default all in range)")
	flag.Parse()
	data, err := ioutil.ReadFile(*casesFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	var cases []Case
	if err := json.Unmarshal(data, &cases); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if *to < 0 || *to > len(cases) {
		*to = len(cases)
	}
	selected := map[string]bool{}
	for _, id := range strings.Split(*only, ",") {
		if id != "" {
			selected[id] = true
		}
	}
	out := json.NewEncoder(os.Stdout)
	for _, c := range cases[*from:*to] {
		if len(selected) != 0 && !selected[c.ID] {
			continue
		}
		res := Result{ID: c.ID, Occ: []string{}, Status: "end"}
		str, errText, all := evaluate(c)
		res.String, res.Error = str, errText
		if all != nil {
			done := make(chan []time.Time, 1)
			begin := time.Now()
			go func() { done <- all() }()
			select {
			case occ := <-done:
				res.Millis = time.Since(begin).Milliseconds()
				for _, t := range occ {
					res.Occ = append(res.Occ, t.UTC().Format(time.RFC3339))
				}
			case <-time.After(*timeout):
				res.Status = "timeout"
				res.Millis = time.Since(begin).Milliseconds()
				must(out.Encode(res))
				os.Exit(3)
			}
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
