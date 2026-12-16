//go:build ignore
// +build ignore

// Differential for mission until-every-zone (kentonium3/rrule-go#46): the
// zone-independent UNTIL stop must not change any occurrence. It builds the
// driver against the published v1.12.2 (a copy of its module), against the
// candidate tree, and against a mutant of the candidate whose stop is one day
// early, runs all three over the same cases, and compares them. See README.md.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/ioutil"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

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
	Start  string `json:"start"`
	Until  string `json:"until"`
}

type Result struct {
	ID     string   `json:"id"`
	String string   `json:"string"`
	Error  string   `json:"error"`
	Occ    []string `json:"occ"`
	Status string   `json:"status"`
	Millis int64    `json:"ms"`
}

const (
	mutantOld = "return iterator.frontier().After(iterator.ii.rrule.until)"
	mutantNew = "return iterator.frontier().Add(24 * time.Hour).After(iterator.ii.rrule.until)"
	driverDir = ".until15-driver"
	wall      = "20060102T150405"
	utcForm   = "20060102T150405Z"
)

var namedZones = []string{"America/New_York", "America/Sao_Paulo", "Pacific/Apia", "Australia/Lord_Howe"}

// fixtureStarts sit just before a transition, a skipped day or a year end.
var fixtureStarts = map[string][]string{
	"America/New_York":    {"20260307T000000", "20261031T000000", "20261230T000000"},
	"America/Sao_Paulo":   {"20181103T000000", "20190215T000000"},
	"Pacific/Apia":        {"20111228T000000", "20110923T000000"},
	"Australia/Lord_Howe": {"20260404T000000", "20261003T000000"},
}

var fixedZones = []Fixed{{Name: "p14", Offset: 14 * 3600}, {Name: "m12", Offset: -12 * 3600},
	{Name: "p0545", Offset: 5*3600 + 45*60}, {Name: "UTC", Offset: 0}}

var freqRules = []struct{ freq, rule string }{
	{"YEARLY", "FREQ=YEARLY;BYMONTH=1,12;BYMONTHDAY=1,31;BYHOUR=0,12"},
	{"MONTHLY", "FREQ=MONTHLY;BYMONTHDAY=1,-1;BYHOUR=0,12"},
	{"WEEKLY", "FREQ=WEEKLY;WKST=SU;BYDAY=SU,MO,SA;BYHOUR=0,12"},
	{"DAILY", "FREQ=DAILY;BYHOUR=0,12,23"},
	{"HOURLY", "FREQ=HOURLY;BYMINUTE=0,30"},
	{"MINUTELY", "FREQ=MINUTELY;INTERVAL=7;BYSECOND=0,30"},
	{"SECONDLY", "FREQ=SECONDLY;INTERVAL=1301"},
}

func main() {
	baseline := flag.String("baseline-tree", "", "writable copy of the v1.12.2 module")
	work := flag.String("work", "", "empty work directory")
	seed := flag.Int64("seed", 15, "random-tier seed")
	randomCount := flag.Int("random", 1500, "random-tier cases")
	countCount := flag.Int("count", 300, "random-tier cases with COUNT as well as UNTIL (seed+1)")
	timeout := flag.Duration("timeout", 3*time.Second, "per-case limit for every driver")
	long := flag.Duration("long", 0, "rerun v1.12.2 timeouts outside the oracle with this limit (0: skip)")
	jobs := flag.Int("jobs", runtime.NumCPU()/2, "parallel driver processes")
	flag.Parse()
	if *baseline == "" || *work == "" {
		fatal(errors.New("-baseline-tree and -work are required"))
	}
	if *jobs < 1 {
		*jobs = 1
	}
	candidate, err := os.Getwd()
	must(err)
	driverSrc := filepath.Join(candidate, "docs/repro/15-until-every-zone/driver/main.go")

	cases := fixtures()
	cases = append(cases, randomCases(*seed, *randomCount)...)
	cases = append(cases, countCases(*seed+1, *countCount)...)
	casesFile := filepath.Join(*work, "cases.json")
	writeJSON(casesFile, cases)

	mutant := filepath.Join(*work, "mutant")
	makeMutant(candidate, mutant)
	bins := map[string]string{}
	for name, tree := range map[string]string{"v1.12.2": *baseline, "candidate": candidate, "mutant": mutant} {
		bins[name] = filepath.Join(*work, "driver-"+name)
		build(tree, driverSrc, bins[name])
	}
	results := map[string]map[string]Result{}
	for _, name := range []string{"v1.12.2", "candidate", "mutant"} {
		begin := time.Now()
		results[name] = runAll(bins[name], casesFile, len(cases), *timeout, *jobs)
		fmt.Printf("ran %-9s %d cases in %s\n", name, len(results[name]), time.Since(begin).Round(time.Millisecond))
	}
	base, cand, mut := results["v1.12.2"], results["candidate"], results["mutant"]

	var failures []string
	counts := map[string]int{}
	var pending []Case
	var maxMillis int64
	for _, c := range cases {
		b, k := base[c.ID], cand[c.ID]
		if k.Status != "end" {
			failures = append(failures, fmt.Sprintf("%s: candidate timed out", c.ID))
			continue
		}
		if k.Millis > maxMillis {
			maxMillis = k.Millis
		}
		if b.Status != "end" {
			if c.Tier == "fixture" {
				failures = append(failures, fmt.Sprintf("%s: fixture timed out on v1.12.2 (fixtures may not be excluded)", c.ID))
				continue
			}
			pending = append(pending, c)
			continue
		}
		counts[c.Tier+"-compared"]++
		if same(b, k) {
			continue
		}
		failures = append(failures, fmt.Sprintf("%s: differs from v1.12.2\n    v1.12.2   = %s\n    candidate = %s", c.ID, show(b), show(k)))
	}

	// Positive control: the mutant must differ from the candidate in every group.
	groups := map[string]bool{}
	caught := map[string]int{}
	for _, c := range cases {
		for _, g := range c.Groups {
			groups[g] = true
			if m := mut[c.ID]; m.Status == "end" && cand[c.ID].Status == "end" && !same(m, cand[c.ID]) {
				caught[g]++
			}
		}
	}
	var names []string
	for g := range groups {
		names = append(names, g)
	}
	sort.Strings(names)
	for _, g := range names {
		if caught[g] == 0 {
			failures = append(failures, fmt.Sprintf("mutant not detected in group %s", g))
		}
	}

	// Timed-out v1.12.2 cases: the oracle where it applies, then a long rerun.
	oracleChecked, outside := 0, pending
	if len(pending) != 0 {
		var err error
		oracleChecked, outside, err = oracle(candidate, *work, pending, cand)
		if err != nil {
			failures = append(failures, "oracle: "+err.Error())
		}
	}
	longCompared, neither := 0, len(outside)
	var neitherIDs []string
	for _, c := range outside {
		neitherIDs = append(neitherIDs, c.ID)
	}
	if *long > 0 && len(outside) != 0 {
		longFile := filepath.Join(*work, "long-cases.json")
		writeJSON(longFile, outside)
		rerun := runAll(bins["v1.12.2"], longFile, len(outside), *long, *jobs)
		neither, neitherIDs = 0, nil
		for _, c := range outside {
			b := rerun[c.ID]
			if b.Status != "end" {
				neither++
				neitherIDs = append(neitherIDs, c.ID)
				continue
			}
			longCompared++
			if !same(b, cand[c.ID]) {
				failures = append(failures, fmt.Sprintf("%s: differs from v1.12.2 (long rerun)\n    v1.12.2   = %s\n    candidate = %s", c.ID, show(b), show(cand[c.ID])))
			}
		}
	}

	fmt.Printf("cases: %d fixtures, %d random (%d with COUNT)\n", count(cases, "fixture"), count(cases, "random"), *countCount)
	fmt.Printf("fixtures compared with v1.12.2: %d (excluded: 0 allowed)\n", counts["fixture-compared"])
	fmt.Printf("random compared with v1.12.2: %d\n", counts["random-compared"])
	fmt.Printf("random timed out on v1.12.2 after %s: %d\n", *timeout, len(pending))
	fmt.Printf("  checked by the DST oracle: %d\n", oracleChecked)
	if *long > 0 {
		fmt.Printf("  compared with v1.12.2 rerun at %s: %d\n", *long, longCompared)
	} else {
		fmt.Printf("  long rerun: skipped (-long 0)\n")
	}
	fmt.Printf("  checked by neither: %d\n", neither)
	for _, id := range neitherIDs {
		for _, c := range cases {
			if c.ID == id {
				fmt.Printf("    %s %s\n", id, strings.Join(c.Lines, " | "))
			}
		}
	}
	fmt.Printf("candidate slowest case: %d ms\n", maxMillis)
	for _, g := range names {
		fmt.Printf("mutant caught in %-28s %d cases\n", g+":", caught[g])
	}
	if len(failures) != 0 {
		for _, f := range failures {
			fmt.Println("FAIL", f)
		}
		fmt.Println("RESULT: FAIL")
		os.Exit(1)
	}
	fmt.Println("RESULT: PASS")
}

func same(a, b Result) bool {
	return a.String == b.String && a.Error == b.Error && strings.Join(a.Occ, " ") == strings.Join(b.Occ, " ")
}

func show(r Result) string {
	occ := r.Occ
	if len(occ) > 6 {
		occ = append(append([]string{}, occ[:3]...), append([]string{"..."}, occ[len(occ)-3:]...)...)
	}
	return fmt.Sprintf("string=%q error=%q n=%d occ=%v status=%s", r.String, r.Error, len(r.Occ), occ, r.Status)
}

func count(cases []Case, tier string) int {
	n := 0
	for _, c := range cases {
		if c.Tier == tier {
			n++
		}
	}
	return n
}

// boundaries returns UNTIL instants around civil day d in loc: its local
// midnight, and the day's start read as UTC minus the offsets in force a day
// before and two days after (the frontier of a period starting that day),
// each plus clock, and each also one second either side.
func boundaries(d time.Time, loc *time.Location, clock time.Duration) []time.Time {
	y, m, day := d.Date()
	utcMid := time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
	_, before := utcMid.Add(-24 * time.Hour).In(loc).Zone()
	_, after := utcMid.Add(48 * time.Hour).In(loc).Zone()
	points := []time.Time{
		time.Date(y, m, day, 0, 0, 0, 0, loc).Add(clock),
		utcMid.Add(clock - time.Duration(before)*time.Second),
		utcMid.Add(clock - time.Duration(after)*time.Second),
	}
	var out []time.Time
	seen := map[int64]bool{}
	for _, p := range points {
		for _, delta := range []time.Duration{-time.Second, 0, time.Second} {
			u := p.Add(delta)
			if !seen[u.Unix()] {
				seen[u.Unix()] = true
				out = append(out, u)
			}
		}
	}
	return out
}

// boundaryDays are the civil days, after a start on day s, whose boundaries
// a rule of the frequency is tested at, with the clocks added to each.
func boundaryDays(freq string, s time.Time) ([]time.Time, []time.Duration) {
	y, m, d := s.Date()
	day := func(yy int, mm time.Month, dd int) time.Time { return time.Date(yy, mm, dd, 0, 0, 0, 0, time.UTC) }
	switch freq {
	case "YEARLY":
		return []time.Time{day(y+1, 1, 1), day(y+1, 12, 31), day(y+2, 1, 1)}, []time.Duration{0, 12 * time.Hour}
	case "MONTHLY":
		return []time.Time{day(y, m+1, 1), day(y, m+2, 0), day(y, m+2, 1)}, []time.Duration{0, 12 * time.Hour}
	case "WEEKLY":
		var out []time.Time
		for i := 1; i <= 14 && len(out) < 4; i++ {
			if t := day(y, m, d+i); t.Weekday() == time.Sunday || t.Weekday() == time.Saturday {
				out = append(out, t)
			}
		}
		return out, []time.Duration{0, 12 * time.Hour}
	case "DAILY":
		return []time.Time{day(y, m, d+1), day(y, m, d+2), day(y, m, d+3), day(y, m, d+4)}, []time.Duration{0, 12 * time.Hour}
	}
	return []time.Time{day(y, m, d), day(y, m, d+1), day(y, m, d+2)}, []time.Duration{0, 2 * time.Hour, 3 * time.Hour}
}

func fixtures() []Case {
	var cases []Case
	add := func(c Case) {
		c.ID = fmt.Sprintf("f%05d-%s", len(cases), c.ID)
		c.Tier = "fixture"
		cases = append(cases, c)
	}
	for _, zone := range namedZones {
		loc, err := time.LoadLocation(zone)
		must(err)
		for _, start := range fixtureStarts[zone] {
			s, err := time.ParseInLocation(wall, start, loc)
			must(err)
			for _, fr := range freqRules {
				days, clocks := boundaryDays(fr.freq, s)
				for _, d := range days {
					for _, clock := range clocks {
						for _, u := range boundaries(d, loc, clock) {
							if u.Before(s) {
								continue
							}
							add(Case{ID: fr.freq + "-" + zone, Groups: []string{"freq:" + fr.freq, "zone:" + zone},
								Lines: []string{"DTSTART;TZID=" + zone + ":" + start, "RRULE:" + fr.rule + ";UNTIL=" + u.UTC().Format(utcForm)}})
						}
					}
				}
			}
			// A set: the rule stops at UNTIL, its RDATE is after UNTIL, and
			// EXDATEs fall on both sides.
			for _, fr := range freqRules[3:5] {
				days, _ := boundaryDays("DAILY", s)
				for _, u := range boundaries(days[1], loc, 0) {
					after := s.AddDate(0, 0, 5).Add(10 * time.Hour)
					add(Case{ID: "set-" + fr.freq + "-" + zone, Groups: []string{"form:set", "zone:" + zone, "freq:" + fr.freq},
						Lines: []string{"DTSTART;TZID=" + zone + ":" + start, "RRULE:" + fr.rule + ";UNTIL=" + u.UTC().Format(utcForm),
							"RDATE;TZID=" + zone + ":" + after.Format(wall),
							"EXDATE;TZID=" + zone + ":" + s.AddDate(0, 0, 1).Add(12*time.Hour).Format(wall) + "," + s.AddDate(0, 0, 6).Format(wall)}})
				}
			}
		}
	}
	// Floating and DATE DTSTART, read in a default location.
	for _, zone := range []string{"Pacific/Apia", "America/New_York"} {
		start := map[string]string{"Pacific/Apia": "20111228", "America/New_York": "20260306"}[zone]
		s, _ := time.Parse("20060102", start)
		for _, fr := range freqRules[:4] {
			days, _ := boundaryDays(fr.freq, s)
			for _, d := range days {
				for _, clock := range []string{"T000000", "T000001", "T120000"} {
					add(Case{ID: "floating-" + fr.freq + "-" + zone, Groups: []string{"form:floating", "freq:" + fr.freq}, Loc: zone,
						Lines: []string{"DTSTART:" + start + "T000000", "RRULE:" + fr.rule + ";UNTIL=" + d.Format("20060102") + clock}})
				}
				prev := d.AddDate(0, 0, -1).Format("20060102") + "T235959"
				add(Case{ID: "floating-" + fr.freq + "-" + zone, Groups: []string{"form:floating", "freq:" + fr.freq}, Loc: zone,
					Lines: []string{"DTSTART:" + start + "T000000", "RRULE:" + fr.rule + ";UNTIL=" + prev}})
				rule := strings.Split(fr.rule, ";BYHOUR")[0]
				for _, dd := range []time.Time{d.AddDate(0, 0, -1), d} {
					add(Case{ID: "date-" + fr.freq + "-" + zone, Groups: []string{"form:date", "freq:" + fr.freq}, Loc: zone,
						Lines: []string{"DTSTART;VALUE=DATE:" + start, "RRULE:" + rule + ";UNTIL=" + dd.Format("20060102")}})
				}
			}
		}
	}
	// Fixed offsets, set as a time.Location.
	for _, f := range fixedZones {
		loc := time.FixedZone(f.Name, f.Offset)
		s := time.Date(2026, 12, 30, 0, 0, 0, 0, loc)
		for _, fr := range freqRules {
			days, clocks := boundaryDays(fr.freq, s)
			for _, d := range days {
				for _, clock := range clocks {
					for _, u := range boundaries(d, loc, clock) {
						ff := f
						ff.Start, ff.Until = s.Format(wall), u.UTC().Format(utcForm)
						add(Case{ID: "fixed-" + f.Name + "-" + fr.freq, Groups: []string{"form:fixed", "freq:" + fr.freq},
							Lines: []string{"RRULE:" + fr.rule}, Fixed: &ff})
					}
				}
			}
		}
	}
	// A later-fold DTSTART: the second of two instants with the same wall
	// clock, which text cannot name, so it is given as an instant.
	for _, f := range foldStarts {
		loc, err := time.LoadLocation(f.zone)
		must(err)
		s := laterFold(f.wall, loc)
		for _, fr := range freqRules {
			days, clocks := boundaryDays(fr.freq, s)
			for _, d := range days {
				for _, clock := range clocks {
					for _, u := range boundaries(d, loc, clock) {
						if u.Before(s) {
							continue
						}
						add(Case{ID: "fold-" + fr.freq + "-" + f.zone, Groups: []string{"form:fold", "freq:" + fr.freq, "zone:" + f.zone},
							Lines: []string{"RRULE:" + fr.rule}, Instant: &Instant{Zone: f.zone, Unix: s.Unix(), Until: u.UTC().Format(utcForm)}})
					}
				}
			}
		}
	}
	// Years 0 and 9999. UNTIL values past 9999-12-31 cannot be written.
	for _, start := range []string{"00001230T000000", "99991220T000000"} {
		zone := "America/New_York"
		loc, err := time.LoadLocation(zone)
		must(err)
		s, err := time.ParseInLocation(wall, start, loc)
		must(err)
		for _, fr := range freqRules {
			days, clocks := boundaryDays(fr.freq, s)
			for _, d := range days {
				for _, clock := range clocks {
					for _, u := range boundaries(d, loc, clock) {
						if u.Before(s) || u.UTC().Year() > 9999 {
							continue
						}
						add(Case{ID: "year-" + start[:4] + "-" + fr.freq, Groups: []string{"form:year-edge", "freq:" + fr.freq},
							Lines: []string{"DTSTART;TZID=" + zone + ":" + start, "RRULE:" + fr.rule + ";UNTIL=" + u.UTC().Format(utcForm)}})
					}
				}
			}
		}
	}
	return cases
}

// foldStarts are wall clocks that occur twice, as an offset falls back.
var foldStarts = []struct{ zone, wall string }{
	{"America/New_York", "20261101T013000"},
	{"America/Sao_Paulo", "20190216T233000"},
	{"Pacific/Apia", "20110402T033000"},
	{"Australia/Lord_Howe", "20260405T014500"},
}

// laterFold returns the later of the two instants with this wall clock, and
// stops the run if the wall clock does not occur twice.
func laterFold(w string, loc *time.Location) time.Time {
	t, err := time.ParseInLocation(wall, w, loc)
	must(err)
	later, found := t, 0
	for k := -2 * time.Hour; k <= 2*time.Hour; k += time.Minute {
		if u := t.Add(k); u.Format(wall) == w {
			found++
			if u.After(later) {
				later = u
			}
		}
	}
	if found < 2 {
		fatal(fmt.Errorf("%s in %s is not a fold", w, loc))
	}
	return later
}

// countCases are random rules with COUNT as well as UNTIL (lenient parsing),
// drawn from their own seed so that the main random tier is unchanged.
func countCases(seed int64, n int) []Case {
	rnd := rand.New(rand.NewSource(seed ^ 0x5eed))
	cases := randomCases(seed, n)
	for i := range cases {
		c := &cases[i]
		c.ID = "k" + c.ID[1:]
		c.Groups = []string{"random-count"}
		at := len(c.Lines) - 1
		c.Lines[at] += ";COUNT=" + strconv.Itoa(1+rnd.Intn(60))
	}
	return cases
}

// transitions are dates near offset changes and year ends, for random starts.
var transitions = []string{"20260308", "20261101", "20261231", "20181104", "20190217", "20111230",
	"20110924", "20260405", "20261004", "20270101", "20000101"}

func randomCases(seed int64, n int) []Case {
	rnd := rand.New(rand.NewSource(seed))
	pick := func(k int, gen func() int) string {
		seen := map[int]bool{}
		var vals []string
		for len(vals) < k {
			v := gen()
			if !seen[v] {
				seen[v] = true
				vals = append(vals, strconv.Itoa(v))
			}
		}
		return strings.Join(vals, ",")
	}
	signed := func(lo, hi int) func() int {
		return func() int {
			v := lo + rnd.Intn(hi-lo+1)
			if rnd.Intn(4) == 0 {
				return -v
			}
			return v
		}
	}
	rangeOf := func(lo, hi int) func() int { return func() int { return lo + rnd.Intn(hi-lo+1) } }
	freqs := []string{"YEARLY", "MONTHLY", "WEEKLY", "DAILY", "HOURLY", "MINUTELY", "SECONDLY"}
	spans := []time.Duration{3 * 366 * 24 * time.Hour, 200 * 24 * time.Hour, 60 * 24 * time.Hour,
		12 * 24 * time.Hour, 3 * 24 * time.Hour, 30 * time.Hour, 3 * time.Hour}
	days := []string{"MO", "TU", "WE", "TH", "FR", "SA", "SU"}
	var cases []Case
	for i := 0; i < n; i++ {
		fi := rnd.Intn(len(freqs))
		parts := []string{"FREQ=" + freqs[fi]}
		if rnd.Intn(3) == 0 {
			parts = append(parts, "INTERVAL="+strconv.Itoa(1+rnd.Intn(10)))
		}
		if rnd.Intn(5) == 0 {
			parts = append(parts, "BYMONTH="+pick(1+rnd.Intn(3), rangeOf(1, 12)))
		}
		if rnd.Intn(3) == 0 {
			parts = append(parts, "BYMONTHDAY="+pick(1+rnd.Intn(3), signed(1, 31)))
		}
		if rnd.Intn(3) == 0 {
			var vals []string
			for k := 0; k < 1+rnd.Intn(3); k++ {
				v := days[rnd.Intn(7)]
				if fi <= 1 && rnd.Intn(2) == 0 {
					v = strconv.Itoa(signed(1, 5)()) + v
				}
				vals = append(vals, v)
			}
			parts = append(parts, "BYDAY="+strings.Join(vals, ","))
		}
		if rnd.Intn(5) < 2 {
			parts = append(parts, "BYHOUR="+pick(1+rnd.Intn(3), rangeOf(0, 23)))
		}
		if rnd.Intn(10) < 3 {
			parts = append(parts, "BYMINUTE="+pick(1+rnd.Intn(3), rangeOf(0, 59)))
		}
		if rnd.Intn(5) == 0 {
			parts = append(parts, "BYSECOND="+pick(1+rnd.Intn(2), rangeOf(0, 59)))
		}
		if rnd.Intn(7) == 0 {
			parts = append(parts, "BYSETPOS="+pick(1+rnd.Intn(2), signed(1, 3)))
		}
		if rnd.Intn(20) == 0 {
			parts = append(parts, "BYYEARDAY="+pick(1+rnd.Intn(2), signed(1, 366)))
		}
		if fi == 0 && rnd.Intn(10) == 0 {
			parts = append(parts, "BYWEEKNO="+pick(1, signed(1, 53)))
		}
		if rnd.Intn(20) == 0 {
			parts = append(parts, "BYEASTER="+strconv.Itoa(rnd.Intn(5)-2))
		}
		if fi == 2 && rnd.Intn(2) == 0 {
			parts = append(parts, "WKST="+days[rnd.Intn(7)])
		}
		base, _ := time.Parse("20060102", transitions[rnd.Intn(len(transitions))])
		clock := time.Duration(rnd.Intn(24))*time.Hour + time.Duration([]int{0, 30, rnd.Intn(60)}[rnd.Intn(3)])*time.Minute
		startWall := base.AddDate(0, 0, rnd.Intn(7)-4).Add(clock)
		c := Case{ID: fmt.Sprintf("r%05d-%s", i, freqs[fi]), Tier: "random", Lenient: true, Groups: []string{"random"}}
		var loc *time.Location
		zone := ""
		switch k := rnd.Intn(20); {
		case k < 14:
			zone = namedZones[rnd.Intn(len(namedZones))]
			loc, _ = time.LoadLocation(zone)
		case k < 18:
			f := fixedZones[rnd.Intn(len(fixedZones))]
			loc = time.FixedZone(f.Name, f.Offset)
			c.Fixed = &f
		default:
			loc = time.UTC
		}
		start := time.Date(startWall.Year(), startWall.Month(), startWall.Day(), startWall.Hour(), startWall.Minute(), 0, 0, loc)
		until := start.Add(time.Duration(rnd.Int63n(int64(spans[fi]))))
		if rnd.Intn(2) == 0 {
			b := boundaries(until, loc, time.Duration(rnd.Intn(4))*time.Hour)
			until = b[rnd.Intn(len(b))]
		}
		rule := strings.Join(parts, ";")
		switch {
		case c.Fixed != nil:
			f := *c.Fixed
			f.Start, f.Until = start.Format(wall), until.UTC().Format(utcForm)
			c.Fixed = &f
			c.Lines = []string{"RRULE:" + rule}
		case zone != "":
			c.Lines = []string{"DTSTART;TZID=" + zone + ":" + start.Format(wall), "RRULE:" + rule + ";UNTIL=" + until.UTC().Format(utcForm)}
		default:
			c.Lines = []string{"DTSTART:" + start.Format(utcForm), "RRULE:" + rule + ";UNTIL=" + until.UTC().Format(utcForm)}
		}
		cases = append(cases, c)
	}
	return cases
}

// makeMutant copies the candidate package (root Go files and go.mod) and moves
// the stop one day early, by an exact replacement that must match once.
func makeMutant(candidate, dir string) {
	must(os.MkdirAll(dir, 0o755))
	files, err := filepath.Glob(filepath.Join(candidate, "*.go"))
	must(err)
	for _, f := range append(files, filepath.Join(candidate, "go.mod")) {
		data, err := ioutil.ReadFile(f)
		must(err)
		if filepath.Base(f) == "rrule.go" {
			if n := bytes.Count(data, []byte(mutantOld)); n != 1 {
				fatal(fmt.Errorf("mutant: %q occurs %d times in rrule.go, want 1", mutantOld, n))
			}
			data = bytes.Replace(data, []byte(mutantOld), []byte(mutantNew), 1)
		}
		must(ioutil.WriteFile(filepath.Join(dir, filepath.Base(f)), data, 0o644))
	}
}

// build compiles the driver inside tree, so it imports that tree's package.
func build(tree, driverSrc, out string) {
	dir := filepath.Join(tree, driverDir)
	must(os.MkdirAll(dir, 0o755))
	defer os.RemoveAll(dir)
	data, err := ioutil.ReadFile(driverSrc)
	must(err)
	must(ioutil.WriteFile(filepath.Join(dir, "main.go"), data, 0o644))
	cmd := exec.Command("go", "build", "-o", out, "./"+driverDir+"/main.go")
	cmd.Dir = tree
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	cmd.Stderr = os.Stderr
	must(cmd.Run())
}

// runAll runs the driver over n cases in chunks, restarting after each timeout.
func runAll(bin, casesFile string, n int, timeout time.Duration, jobs int) map[string]Result {
	type chunk struct{ from, to int }
	work := make(chan chunk)
	var mu sync.Mutex
	results := map[string]Result{}
	var wg sync.WaitGroup
	for w := 0; w < jobs; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for c := range work {
				for from := c.from; from < c.to; {
					cmd := exec.Command(bin, "-cases", casesFile, "-from", strconv.Itoa(from), "-to", strconv.Itoa(c.to),
						"-timeout", timeout.String())
					var stdout bytes.Buffer
					cmd.Stdout = &stdout
					cmd.Stderr = os.Stderr
					err := cmd.Run()
					var exit *exec.ExitError
					if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 3) {
						fatal(fmt.Errorf("%s: %v", bin, err))
					}
					scanner := bufio.NewScanner(&stdout)
					scanner.Buffer(make([]byte, 1<<20), 1<<30)
					got := 0
					for scanner.Scan() {
						var r Result
						must(json.Unmarshal(scanner.Bytes(), &r))
						mu.Lock()
						results[r.ID] = r
						mu.Unlock()
						got++
					}
					must(scanner.Err())
					if err == nil && from+got != c.to {
						fatal(fmt.Errorf("%s: %d results for cases %d..%d", bin, got, from, c.to))
					}
					from += got
				}
			}
		}()
	}
	const size = 25
	for from := 0; from < n; from += size {
		to := from + size
		if to > n {
			to = n
		}
		work <- chunk{from, to}
	}
	close(work)
	wg.Wait()
	return results
}

// oracle checks timed-out cases with the package's DST oracle, through
// TestUntilZoneOracleCases in the candidate tree. It returns how many it
// checked and the cases outside the oracle's subset.
func oracle(candidate, work string, pending []Case, cand map[string]Result) (int, []Case, error) {
	type oracleCase struct {
		Case
		Occ []string `json:"occ"`
	}
	var in []oracleCase
	for _, c := range pending {
		in = append(in, oracleCase{c, cand[c.ID].Occ})
	}
	inFile := filepath.Join(work, "oracle-cases.json")
	outFile := filepath.Join(work, "oracle-outside.json")
	writeJSON(inFile, in)
	cmd := exec.Command("go", "test", "-count=1", "-run", "^TestUntilZoneOracleCases$", "-v", ".")
	cmd.Dir = candidate
	cmd.Env = append(os.Environ(), "RRULE_UNTIL_ORACLE_CASES="+inFile, "RRULE_UNTIL_ORACLE_OUTSIDE="+outFile)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, pending, fmt.Errorf("%v\n%s", err, output)
	}
	var outsideIDs []string
	data, err := ioutil.ReadFile(outFile)
	if err != nil {
		return 0, pending, err
	}
	must(json.Unmarshal(data, &outsideIDs))
	set := map[string]bool{}
	for _, id := range outsideIDs {
		set[id] = true
	}
	var outside []Case
	for _, c := range pending {
		if set[c.ID] {
			outside = append(outside, c)
		}
	}
	return len(pending) - len(outside), outside, nil
}

func writeJSON(file string, v interface{}) {
	data, err := json.MarshalIndent(v, "", " ")
	must(err)
	must(ioutil.WriteFile(file, data, 0o644))
}

func must(err error) {
	if err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(2)
}
