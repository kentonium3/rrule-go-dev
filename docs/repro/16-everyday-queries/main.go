//go:build ignore
// +build ignore

// Differential for mission everyday-queries (kentonium3/rrule-go#42, #43 and
// #44): AfterN, Count and Contains must give the answer of their compositions
// on v1.12.2. It builds the baseline driver (the compositions) against the
// published v1.12.2, and the candidate driver (the methods) against the
// candidate tree and against four mutants of it, runs them over the same cases
// and queries, and compares. See README.md.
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
	ID        string   `json:"id"`
	Groups    []string `json:"groups"`
	Lenient   bool     `json:"lenient,omitempty"`
	Lines     []string `json:"lines"`
	Loc       string   `json:"loc,omitempty"`
	Form      string   `json:"form"`
	Unbounded bool     `json:"unbounded,omitempty"`
	Probes    []string `json:"probes,omitempty"` // extra query times, 20060102T150405Z
	Queries   []Query  `json:"queries,omitempty"`
}

type Query struct {
	Kind string `json:"kind"`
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
	Status  string   `json:"status"`
	Millis  int64    `json:"ms"`
}

// mutant is one wrong implementation, made by an exact replacement that must
// match once in File. Method names the queries that must catch it.
type mutant struct {
	Name, File, Old, New, Method string
}

var mutants = []mutant{
	{"M-a", "util.go",
		"if len(result) == 0 && !(inc && !v.Before(dt) || !inc && v.After(dt)) {",
		"if len(result) == 0 && !(!inc && !v.Before(dt) || inc && v.After(dt)) {", "aftern"},
	{"M-c", "util.go",
		"\t\t\treturn count\n",
		"\t\t\tif count > 0 {\n\t\t\t\treturn count + 1\n\t\t\t}\n\t\t\treturn count\n", "count"},
	{"M-m", "util.go", "return v.Equal(dt)", "return true", "contains"},
	{"M-u", "rrule.go", "return r.count > 0 || !r.until.Equal", "return true || r.count > 0 || !r.until.Equal", "policy"},
}

const (
	driverDir = ".q16-driver"
	wall      = "20060102T150405"
	utcForm   = "20060102T150405Z"
)

var zones = []string{"America/New_York", "America/Sao_Paulo", "Pacific/Apia", "Australia/Lord_Howe", "UTC"}

func main() {
	baseline := flag.String("baseline-tree", "", "writable copy of the v1.12.2 module")
	work := flag.String("work", "", "empty work directory")
	seed := flag.Int64("seed", 16, "random-case seed")
	randomCount := flag.Int("random", 600, "random cases")
	timeout := flag.Duration("timeout", 20*time.Second, "per-case limit for every driver")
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
	driver := filepath.Join(candidate, "docs/repro/16-everyday-queries/driver")
	common := filepath.Join(driver, "common.go")

	cases := append(fixtures(), randomCases(*seed, *randomCount)...)
	checkIDs(cases)

	bins := map[string]string{"v1.12.2": filepath.Join(*work, "driver-v1.12.2"), "candidate": filepath.Join(*work, "driver-candidate")}
	build(*baseline, []string{common, filepath.Join(driver, "baseline.go")}, bins["v1.12.2"])
	build(candidate, []string{common, filepath.Join(driver, "candidate.go")}, bins["candidate"])
	for _, m := range mutants {
		tree := filepath.Join(*work, m.Name)
		makeMutant(candidate, tree, m)
		bins[m.Name] = filepath.Join(*work, "driver-"+m.Name)
		build(tree, []string{common, filepath.Join(driver, "candidate.go")}, bins[m.Name])
	}

	// Plan: the query times come from v1.12.2's occurrences.
	planFile := filepath.Join(*work, "plan-cases.json")
	writeJSON(planFile, cases)
	planned := runAll(bins["v1.12.2"], planFile, len(cases), *timeout, *jobs, true)
	// A random rule that never matches and has no UNTIL (BYSETPOS=2 on
	// SECONDLY, say) scans to its default horizon on every version, COUNT or
	// not; a zoned rule with UNTIL that rarely matches scanned to the year 9999
	// on v1.12.2 (kentonium3/rrule-go#46). The plan cannot finish either, so
	// such random cases are left out, by name; a fixture may not be.
	var failures []string
	var kept []Case
	var excluded []string
	for _, c := range cases {
		p := planned[c.ID]
		switch {
		case p.Status == "timeout" && c.Groups[0] == "random":
			excluded = append(excluded, c.ID)
			continue
		case p.Status != "end" || p.Error != "":
			failures = append(failures, fmt.Sprintf("%s: v1.12.2 plan %s %s", c.ID, p.Status, p.Error))
			continue
		case !c.Unbounded && !p.Ended:
			failures = append(failures, fmt.Sprintf("%s: bounded case did not end", c.ID))
			continue
		}
		c.Queries = queriesFor(c, p)
		kept = append(kept, c)
	}
	if len(failures) != 0 {
		report(failures)
	}
	fmt.Printf("random cases left out because v1.12.2 did not finish the plan in %s: %d %v\n", *timeout, len(excluded), excluded)
	cases = kept
	casesFile := filepath.Join(*work, "cases.json")
	writeJSON(casesFile, cases)

	results := map[string]map[string]Result{}
	for _, name := range append([]string{"v1.12.2", "candidate"}, mutantNames()...) {
		begin := time.Now()
		results[name] = runAll(bins[name], casesFile, len(cases), *timeout, *jobs, false)
		fmt.Printf("ran %-9s %d cases in %s\n", name, len(results[name]), time.Since(begin).Round(time.Millisecond))
	}
	base, cand := results["v1.12.2"], results["candidate"]

	compared := map[string]int{}
	total := 0
	var maxMillis int64
	for _, c := range cases {
		b, k := base[c.ID], cand[c.ID]
		if b.Status != "end" || k.Status != "end" {
			failures = append(failures, fmt.Sprintf("%s: v1.12.2 %s, candidate %s (every case must be compared)", c.ID, b.Status, k.Status))
			continue
		}
		if k.Millis > maxMillis {
			maxMillis = k.Millis
		}
		if b.String != k.String || b.Error != k.Error {
			failures = append(failures, fmt.Sprintf("%s: the schedules differ: %q %q / %q %q", c.ID, b.String, b.Error, k.String, k.Error))
			continue
		}
		if len(b.Answers) != len(c.Queries) || len(k.Answers) != len(c.Queries) {
			failures = append(failures, fmt.Sprintf("%s: %d queries, %d and %d answers", c.ID, len(c.Queries), len(b.Answers), len(k.Answers)))
			continue
		}
		for i, q := range c.Queries {
			want := b.Answers[i]
			if want == "skip" {
				want = "unbounded"
			}
			total++
			for _, g := range queryGroups(c, q) {
				compared[g]++
			}
			if k.Answers[i] != want {
				failures = append(failures, fmt.Sprintf("%s: %s differs\n    v1.12.2   = %s\n    candidate = %s", c.ID, show(q), want, k.Answers[i]))
			}
		}
	}

	// Positive controls: each mutant must change an answer in every group of
	// its method (a timed-out case counts as changed).
	caught := map[string]map[string]int{}
	for _, m := range mutants {
		caught[m.Name] = map[string]int{}
		mut := results[m.Name]
		for _, c := range cases {
			k, x := cand[c.ID], mut[c.ID]
			for i, q := range c.Queries {
				if queryMethod(c, q) != m.Method {
					continue
				}
				if x.Status != "end" || i >= len(x.Answers) || x.Answers[i] != k.Answers[i] {
					caught[m.Name]["form:"+c.Form]++
				}
			}
		}
		for _, form := range []string{"rule", "set"} {
			if caught[m.Name]["form:"+form] == 0 {
				failures = append(failures, fmt.Sprintf("%s not detected in method:%s form:%s", m.Name, m.Method, form))
			}
		}
	}

	fmt.Printf("cases: %d (%d fixtures, %d random), queries compared: %d\n", len(cases), len(cases)-*randomCount+len(excluded), *randomCount-len(excluded), total)
	var names []string
	for g := range compared {
		names = append(names, g)
	}
	sort.Strings(names)
	for _, g := range names {
		fmt.Printf("  %-36s %7d\n", g, compared[g])
	}
	fmt.Printf("candidate slowest case: %d ms\n", maxMillis)
	for _, m := range mutants {
		fmt.Printf("%s (method %s) changed answers: rule %d, set %d\n", m.Name, m.Method, caught[m.Name]["form:rule"], caught[m.Name]["form:set"])
	}
	report(failures)
}

func mutantNames() []string {
	var names []string
	for _, m := range mutants {
		names = append(names, m.Name)
	}
	return names
}

func report(failures []string) {
	if len(failures) != 0 {
		for _, f := range failures {
			fmt.Println("FAIL", f)
		}
		fmt.Println("RESULT: FAIL")
		os.Exit(1)
	}
	fmt.Println("RESULT: PASS")
}

// queryMethod is the mutant method a query exercises: an unbounded case's
// count is the policy.
func queryMethod(c Case, q Query) string {
	if q.Kind == "count" && c.Unbounded {
		return "policy"
	}
	return q.Kind
}

func queryGroups(c Case, q Query) []string {
	method := map[string]string{"aftern": "AfterN", "count": "Count", "contains": "Contains", "policy": "policy:unbounded"}[queryMethod(c, q)]
	groups := []string{"method:" + method + " form:" + c.Form}
	for _, g := range c.Groups {
		groups = append(groups, g)
	}
	return groups
}

func show(q Query) string {
	t := q.T
	if t == "" {
		t = "zero"
	}
	if q.Loc != "" {
		t += " in " + q.Loc
	}
	switch q.Kind {
	case "aftern":
		return fmt.Sprintf("AfterN(%s, %d, %v)", t, q.N, q.Inc)
	case "contains":
		return fmt.Sprintf("Contains(%s)", t)
	}
	return "Count()"
}

// queriesFor picks the query times from the case's v1.12.2 occurrences: some
// occurrences, the instants one second and half a second around them, before
// the start, after the end and the zero time.
func queriesFor(c Case, p Result) []Query {
	var occ []time.Time
	for _, s := range p.Occ {
		t, err := time.Parse(time.RFC3339, s)
		must(err)
		occ = append(occ, t)
	}
	type at struct {
		t      time.Time
		remain int // occurrences from t on, or -1 when unknown
	}
	var times []at
	add := func(t time.Time, remain int) { times = append(times, at{t, remain}) }
	seen := map[int]bool{}
	for _, i := range []int{0, 1, 2, 3, 4, len(occ) / 2, len(occ) - 2, len(occ) - 1} {
		if i < 0 || i >= len(occ) || seen[i] {
			continue
		}
		seen[i] = true
		remain := len(occ) - i
		if !p.Ended {
			remain = -1
		}
		add(occ[i], remain)
		add(occ[i].Add(time.Second), -1)
		add(occ[i].Add(-time.Second), -1)
		add(occ[i].Add(500*time.Millisecond), -1)
	}
	// Instants that are not occurrences because a set removes them, or a
	// fold's second instant: the case's probes and its UTC EXDATE values.
	probes := append([]string{}, c.Probes...)
	for _, line := range c.Lines {
		if strings.HasPrefix(line, "EXDATE:") {
			probes = append(probes, strings.Split(strings.TrimPrefix(line, "EXDATE:"), ",")...)
		}
	}
	for _, pr := range probes {
		t, err := time.Parse(utcForm, pr)
		must(err)
		add(t, -1)
	}
	anchor := time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)
	if len(occ) != 0 {
		anchor = occ[0]
		if p.Ended {
			add(occ[len(occ)-1].Add(24*time.Hour), 0)
		}
	}
	add(anchor.Add(-24*time.Hour), len(occ))
	add(time.Time{}, len(occ))

	format := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.UTC().Format(time.RFC3339Nano)
	}
	queries := []Query{{Kind: "count"}}
	for i, a := range times {
		t := format(a.t)
		queries = append(queries, Query{Kind: "contains", T: t})
		ns := []int{1, 3}
		if a.remain >= 0 && i%4 == 0 || a.t.IsZero() {
			ns = append(ns, 0, -1)
			if a.remain > 0 {
				ns = append(ns, a.remain-1, a.remain, a.remain+5)
			} else {
				ns = append(ns, 25)
			}
		}
		for _, n := range ns {
			for _, inc := range []bool{false, true} {
				queries = append(queries, Query{Kind: "aftern", T: t, N: n, Inc: inc})
			}
		}
	}
	// The same instants given in another location.
	if len(occ) > 1 {
		t := format(occ[1])
		queries = append(queries, Query{Kind: "contains", T: t, Loc: "Asia/Tokyo"},
			Query{Kind: "aftern", T: t, Loc: "Asia/Tokyo", N: 3, Inc: true},
			Query{Kind: "aftern", T: t, Loc: "Asia/Tokyo", N: 3, Inc: false})
	}
	return queries
}

var freqRules = []struct{ freq, rule string }{
	{"YEARLY", "FREQ=YEARLY;BYMONTH=1,3,11,12;BYMONTHDAY=1,-1;BYHOUR=1,12"},
	{"MONTHLY", "FREQ=MONTHLY;BYMONTHDAY=1,14,-1;BYHOUR=0,2,12"},
	{"WEEKLY", "FREQ=WEEKLY;WKST=SU;BYDAY=SU,MO,SA;BYHOUR=0,2,12"},
	{"DAILY", "FREQ=DAILY;BYHOUR=0,1,2,3,12"},
	{"HOURLY", "FREQ=HOURLY;BYMINUTE=0,30"},
	{"MINUTELY", "FREQ=MINUTELY;INTERVAL=13;BYSECOND=0,30"},
	{"SECONDLY", "FREQ=SECONDLY;INTERVAL=47"},
}

// zoneStarts sit before offset changes and year ends.
var zoneStarts = map[string][]string{
	"America/New_York":    {"20270313T000000", "20271106T000000", "20271231T000000"},
	"America/Sao_Paulo":   {"20181103T000000", "20190215T000000"},
	"Pacific/Apia":        {"20111229T000000", "20110923T000000"},
	"Australia/Lord_Howe": {"20270403T000000", "20271002T000000"},
	"UTC":                 {"20271231T000000"},
}

// spans keep a SECONDLY or MINUTELY schedule from growing large.
var spans = map[string]time.Duration{"YEARLY": 3 * 366 * 24 * time.Hour, "MONTHLY": 300 * 24 * time.Hour,
	"WEEKLY": 40 * 24 * time.Hour, "DAILY": 6 * 24 * time.Hour, "HOURLY": 50 * time.Hour,
	"MINUTELY": 26 * time.Hour, "SECONDLY": 3 * time.Hour}

func dtstartLine(zone, start string) string {
	if zone == "UTC" {
		return "DTSTART:" + start + "Z"
	}
	return "DTSTART;TZID=" + zone + ":" + start
}

func untilFor(zone, start string, span time.Duration) string {
	loc, err := time.LoadLocation(zone)
	must(err)
	t, err := time.ParseInLocation(wall, start, loc)
	must(err)
	return t.Add(span).UTC().Format(utcForm)
}

func fixtures() []Case {
	var cases []Case
	addBoth := func(c Case) {
		for _, form := range []string{"rule", "set"} {
			d := c
			d.ID = c.ID + "-" + form
			d.Form = form
			d.Groups = append(append([]string{}, c.Groups...), "form:"+form)
			cases = append(cases, d)
		}
	}
	// Every frequency in every zone, with COUNT, UNTIL and both.
	for _, zone := range zones {
		for si, start := range zoneStarts[zone] {
			for _, f := range freqRules {
				until := untilFor(zone, start, spans[f.freq])
				for _, end := range []struct{ name, text string }{
					{"count", ";COUNT=40"},
					{"until", ";UNTIL=" + until},
					{"count-first", ";COUNT=5;UNTIL=" + until},
					{"until-first", ";COUNT=5000;UNTIL=" + until},
				} {
					addBoth(Case{ID: fmt.Sprintf("z-%s-%d-%s-%s", strings.ReplaceAll(zone, "/", "_"), si, f.freq, end.name),
						Groups: []string{"zone:" + zone, "freq:" + f.freq, "end:" + end.name}, Lenient: true,
						Lines: []string{dtstartLine(zone, start), "RRULE:" + f.rule + end.text}, Loc: "UTC"})
				}
			}
		}
	}
	// DST gaps and folds.
	// Probes are both instants of each folded wall time, and the instant a
	// gap's wall time would have had at the offset before the change.
	dst := []struct {
		id, zone, start, rule string
		probes                []string
	}{
		{"ny-gap-daily", "America/New_York", "20270312T023000", "FREQ=DAILY;COUNT=5", []string{"20270314T073000Z", "20270314T063000Z"}},
		{"ny-fold-hourly", "America/New_York", "20271107T000000", "FREQ=HOURLY;BYMINUTE=0,30;COUNT=8",
			[]string{"20271107T053000Z", "20271107T063000Z", "20271107T050000Z", "20271107T060000Z"}},
		{"ny-fold-daily", "America/New_York", "20271105T013000", "FREQ=DAILY;COUNT=5", []string{"20271107T053000Z", "20271107T063000Z"}},
		{"sp-midnight-gap", "America/Sao_Paulo", "20181102T000000", "FREQ=DAILY;COUNT=5", []string{"20181104T030000Z", "20181104T020000Z"}},
		{"apia-skipped-day", "Pacific/Apia", "20111228T090000", "FREQ=DAILY;COUNT=6", []string{"20111230T190000Z"}},
		{"lh-half-hour-fold", "Australia/Lord_Howe", "20270404T000000", "FREQ=HOURLY;BYMINUTE=15,45;COUNT=8",
			[]string{"20270403T144500Z", "20270403T151500Z"}},
		{"lh-half-hour-gap", "Australia/Lord_Howe", "20271003T000000", "FREQ=MINUTELY;INTERVAL=15;COUNT=16", []string{"20271002T153000Z"}},
	}
	for _, d := range dst {
		addBoth(Case{ID: "dst-" + d.id, Groups: []string{"edge:dst", "zone:" + d.zone},
			Lines: []string{dtstartLine(d.zone, d.start), "RRULE:" + d.rule}, Loc: "UTC", Probes: d.probes})
	}
	// COUNT and UNTIL edges.
	for _, e := range []struct{ id, rule string }{
		{"count-1", "FREQ=DAILY;COUNT=1"},
		{"until-on-occurrence", "FREQ=DAILY;UNTIL=20270108T090000Z"},
		{"until-before-occurrence", "FREQ=DAILY;UNTIL=20270108T085959Z"},
		{"until-before-start", "FREQ=DAILY;UNTIL=20270103T090000Z"},
		{"count-far-until", "FREQ=SECONDLY;COUNT=10;UNTIL=20670104T090000Z"},
		{"empty-rule-count", "FREQ=MINUTELY;BYSECOND=60;COUNT=3"},
		{"empty-rule-until", "FREQ=MINUTELY;BYSECOND=60;UNTIL=20270105T090000Z"},
	} {
		addBoth(Case{ID: "end-" + e.id, Groups: []string{"edge:end"}, Lenient: true,
			Lines: []string{"DTSTART:20270104T090000Z", "RRULE:" + e.rule}, Loc: "UTC"})
	}
	// Set edges.
	// Probes: instants a DATE EXDATE removes (23:00 New York on 2027-01-05
	// is 04:00Z on 2027-01-06), and DATE values at midnight UTC.
	sets := []struct {
		id     string
		lines  []string
		probes []string
	}{
		{"rdate-exdate-same", []string{"DTSTART:20270104T090000Z", "RRULE:FREQ=DAILY;COUNT=5",
			"RDATE:20270110T090000Z", "EXDATE:20270110T090000Z"}, nil},
		{"rdate-on-occurrence", []string{"DTSTART:20270104T090000Z", "RRULE:FREQ=DAILY;COUNT=5",
			"RDATE:20270105T090000Z,20270106T120000Z"}, nil},
		{"exdate-occurrence", []string{"DTSTART;TZID=America/New_York:20270104T090000", "RRULE:FREQ=DAILY;COUNT=5",
			"EXDATE;TZID=America/New_York:20270106T090000"}, []string{"20270106T140000Z"}},
		{"date-exdate", []string{"DTSTART;TZID=America/New_York:20270104T230000", "RRULE:FREQ=DAILY;COUNT=4",
			"EXDATE;VALUE=DATE:20270105"}, []string{"20270106T040000Z"}},
		{"date-exdate-rdate-other-date", []string{"DTSTART;TZID=America/New_York:20270104T230000", "RRULE:FREQ=DAILY;COUNT=4",
			"EXDATE;VALUE=DATE:20270105", "RDATE:20270106T040000Z"}, []string{"20270106T040000Z"}},
		{"date-rdate-date-exdate", []string{"DTSTART;VALUE=DATE:20270104", "RRULE:FREQ=DAILY;COUNT=4",
			"RDATE;VALUE=DATE:20270110,20270111", "EXDATE;VALUE=DATE:20270105,20270111"},
			[]string{"20270105T000000Z", "20270111T000000Z"}},
		{"rdate-only", []string{"RDATE:20270104T090000Z,20270105T090000Z,20270105T090000Z,20270106T090000Z",
			"EXDATE:20270106T090000Z"}, nil},
		{"zero-time-rdate", []string{"RDATE:00010101T000000Z,20270104T090000Z"}, nil},
		{"empty", []string{}, nil},
	}
	for _, s := range sets {
		cases = append(cases, Case{ID: "set-" + s.id, Groups: []string{"edge:set"}, Form: "set",
			Lines: s.lines, Loc: "UTC", Probes: s.probes})
	}
	// Unbounded schedules: Count refuses them by policy.
	for _, u := range []struct{ id, rule string }{
		{"sparse-yearly", "FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=29"},
		{"empty-rule", "FREQ=MINUTELY;BYSECOND=60"},
		{"dense-minutely", "FREQ=MINUTELY"},
		{"daily-zoned", "FREQ=DAILY;BYHOUR=2"},
	} {
		lines := []string{"DTSTART;TZID=America/New_York:20270104T090000", "RRULE:" + u.rule}
		addBoth(Case{ID: "unbounded-" + u.id, Groups: []string{"policy:unbounded"}, Lenient: true, Unbounded: true,
			Lines: append(lines, "RDATE:20270104T100000Z"), Loc: "UTC"})
	}
	return cases
}

// randomCases are rules with BY parts from small domains, always bounded by
// COUNT or UNTIL, in the named zones; half are sets with RDATEs and EXDATEs.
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
	days := []string{"MO", "TU", "WE", "TH", "FR", "SA", "SU"}
	transitions := []string{"20270314", "20271107", "20271231", "20181104", "20190217", "20111230", "20270404", "20271003"}
	var cases []Case
	for i := 0; i < n; i++ {
		fi := rnd.Intn(len(freqs))
		parts := []string{"FREQ=" + freqs[fi]}
		if rnd.Intn(3) == 0 {
			parts = append(parts, "INTERVAL="+strconv.Itoa(1+rnd.Intn(5)))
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
		if rnd.Intn(7) == 0 {
			parts = append(parts, "BYSETPOS="+pick(1+rnd.Intn(2), signed(1, 3)))
		}
		zone := zones[rnd.Intn(len(zones))]
		base, _ := time.Parse("20060102", transitions[rnd.Intn(len(transitions))])
		clock := time.Duration(rnd.Intn(24))*time.Hour + time.Duration([]int{0, 30, rnd.Intn(60)}[rnd.Intn(3)])*time.Minute
		start := base.AddDate(0, 0, rnd.Intn(5)-3).Add(clock).Format(wall)
		switch rnd.Intn(3) {
		case 0:
			parts = append(parts, "COUNT="+strconv.Itoa(1+rnd.Intn(60)))
		case 1:
			parts = append(parts, "UNTIL="+untilFor(zone, start, time.Duration(rnd.Int63n(int64(spans[freqs[fi]])))))
		default:
			parts = append(parts, "COUNT="+strconv.Itoa(1+rnd.Intn(60)),
				"UNTIL="+untilFor(zone, start, time.Duration(rnd.Int63n(int64(spans[freqs[fi]])))))
		}
		c := Case{ID: fmt.Sprintf("r%04d-%s", i, freqs[fi]), Groups: []string{"random", "zone:" + zone}, Lenient: true,
			Lines: []string{dtstartLine(zone, start), "RRULE:" + strings.Join(parts, ";")}, Loc: "UTC", Form: "rule"}
		if rnd.Intn(2) == 0 {
			c.Form = "set"
			// RDATEs on whole days after the start, at its clock time, often on
			// an occurrence; EXDATEs on some of them or on another such day.
			loc, err := time.LoadLocation(zone)
			must(err)
			t0, err := time.ParseInLocation(wall, start, loc)
			must(err)
			var rdates, exdates []string
			for k := 0; k < 1+rnd.Intn(3); k++ {
				rdates = append(rdates, t0.AddDate(0, 0, rnd.Intn(10)).UTC().Format(utcForm))
			}
			for k := 0; k < rnd.Intn(3); k++ {
				if rnd.Intn(2) == 0 {
					exdates = append(exdates, rdates[rnd.Intn(len(rdates))])
				} else {
					exdates = append(exdates, t0.AddDate(0, 0, rnd.Intn(10)).UTC().Format(utcForm))
				}
			}
			c.Lines = append(c.Lines, "RDATE:"+strings.Join(rdates, ","))
			if len(exdates) != 0 {
				c.Lines = append(c.Lines, "EXDATE:"+strings.Join(exdates, ","))
			}
			if rnd.Intn(4) == 0 {
				c.Lines = append(c.Lines, "EXDATE;VALUE=DATE:"+t0.AddDate(0, 0, rnd.Intn(5)).Format("20060102"))
			}
		}
		c.Groups = append(c.Groups, "form:"+c.Form)
		cases = append(cases, c)
	}
	return cases
}

func checkIDs(cases []Case) {
	seen := map[string]bool{}
	for _, c := range cases {
		if seen[c.ID] {
			fatal(fmt.Errorf("duplicate case ID %s", c.ID))
		}
		seen[c.ID] = true
	}
}

// makeMutant copies the candidate package (root Go files and go.mod) and
// applies the mutant's replacement, which must match once.
func makeMutant(candidate, dir string, m mutant) {
	must(os.MkdirAll(dir, 0o755))
	files, err := filepath.Glob(filepath.Join(candidate, "*.go"))
	must(err)
	for _, f := range append(files, filepath.Join(candidate, "go.mod")) {
		data, err := ioutil.ReadFile(f)
		must(err)
		if filepath.Base(f) == m.File {
			if n := bytes.Count(data, []byte(m.Old)); n != 1 {
				fatal(fmt.Errorf("%s: %q occurs %d times in %s, want 1", m.Name, m.Old, n, m.File))
			}
			data = bytes.Replace(data, []byte(m.Old), []byte(m.New), 1)
		}
		must(ioutil.WriteFile(filepath.Join(dir, filepath.Base(f)), data, 0o644))
	}
}

// build compiles the driver files inside tree, so they import that tree's
// package. The files' ignore constraints are dropped in the copy.
func build(tree string, srcs []string, out string) {
	dir := filepath.Join(tree, driverDir)
	must(os.MkdirAll(dir, 0o755))
	defer os.RemoveAll(dir)
	for _, src := range srcs {
		data, err := ioutil.ReadFile(src)
		must(err)
		data = bytes.Replace(data, []byte("//go:build ignore\n// +build ignore\n"), nil, 1)
		must(ioutil.WriteFile(filepath.Join(dir, filepath.Base(src)), data, 0o644))
	}
	cmd := exec.Command("go", "build", "-o", out, "./"+driverDir)
	cmd.Dir = tree
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	cmd.Stderr = os.Stderr
	must(cmd.Run())
}

// runAll runs the driver over n cases in chunks, restarting after each timeout.
func runAll(bin, casesFile string, n int, timeout time.Duration, jobs int, plan bool) map[string]Result {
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
					args := []string{"-cases", casesFile, "-from", strconv.Itoa(from), "-to", strconv.Itoa(c.to), "-timeout", timeout.String()}
					if plan {
						args = append(args, "-plan")
					}
					cmd := exec.Command(bin, args...)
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
	const size = 20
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
	fmt.Fprintln(os.Stderr, "fatal:", err)
	os.Exit(2)
}
