//go:build ignore
// +build ignore

// Differential and positive controls for stopping an evaluation in progress
// (kentonium3/rrule-go#38). See README.md.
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

// Case is the driver's case (driver/common.go). Fixed and Instant come from
// repro 15's fixtures and pass through unread.
type Case struct {
	ID      string          `json:"id"`
	Groups  []string        `json:"groups"`
	Lenient bool            `json:"lenient,omitempty"`
	Lines   []string        `json:"lines"`
	Loc     string          `json:"loc,omitempty"`
	Form    string          `json:"form"`
	Fixed   json.RawMessage `json:"fixed,omitempty"`
	Instant json.RawMessage `json:"instant,omitempty"`
	Windows [][2]string     `json:"windows,omitempty"`
}

type Result struct {
	ID      string         `json:"id"`
	String  string         `json:"string"`
	Error   string         `json:"error"`
	Count   int            `json:"count"`
	Occ     string         `json:"occ"`
	Between []string       `json:"between,omitempty"`
	Self    []string       `json:"self,omitempty"`
	Checked map[string]int `json:"checked,omitempty"`
	Status  string         `json:"status"`
	Millis  int64          `json:"ms"`
}

// mutant is one exact replacement in the candidate. Plan D-6 names six. Each
// must be caught by the unit tests or the differential, except one recorded as
// equivalent: no input can tell it apart, because another check already
// enforces the same rule.
type mutant struct {
	Name, File, Old, New string
	Equivalent           string
}

var mutants = []mutant{
	{Name: "M1-set-no-signal", File: "rruleset.go",
		Old: "addGenList(&rlist, set.rrule.nestedIterator(sig))",
		New: "addGenList(&rlist, set.rrule.Iterator())"},
	{Name: "M2-stopped-child-as-end", File: "rruleset.go",
		Old:        "if sig != nil && sig.stopped {\n\t\t\t\t\trlist, exlist = nil, nil // drop every buffered candidate\n\t\t\t\t\treturn time.Time{}, false\n\t\t\t\t}\n\t\t\t\trlist = rlist[1:]",
		New:        "rlist = rlist[1:]",
		Equivalent: "equivalent in what the caller sees (values and errors): a stopped rule iterator's false removes it from the merge, but the next merge charge and the delivery check both see the latched stop before a value is returned; it can keep the EXDATE list referenced until the iterator is dropped"},
	{Name: "M3-no-delivery-check", File: "rrule.go",
		Old: "if !iterator.nested && sig.deliver() {",
		New: "if false && !iterator.nested && sig.deliver() {"},
	{Name: "M4-stop-keeps-remain", File: "rrule.go",
		Old: "\titerator.remain.storage = nil\n\titerator.remain.backup = nil\n",
		New: ""},
	{Name: "M5-error-relabelled", File: "rrule.go",
		Old: "func (s *stopSignal) errValue() error { return s.err }",
		New: "func (s *stopSignal) errValue() error { return s.ctx.Err() }"},
	{Name: "M6-dedupe-drops-value", File: "rrule.go",
		Old: "if values[i] == values[j] {\n\t\t\t\t\treturn uniqueInts(values)",
		New: "if values[i] == values[j] {\n\t\t\t\t\treturn uniqueInts(values[1:])"},
}

// unitTests are the WP01/WP02 tests the mutants are replayed against.
const unitTests = "Context|Between|Duplicate|Byeaster|Distinct|Exhaust|Construction|SizeClass"

const driverDir = "zz_cancellation_driver"

func main() {
	baseline := flag.String("baseline-tree", "", "writable copy of the v1.12.2 module")
	work := flag.String("work", "", "empty work directory")
	seed := flag.Int64("seed", 17, "random-case seed")
	randomCount := flag.Int("random", 1200, "random cases")
	timeout := flag.Duration("timeout", 20*time.Second, "per-case limit for the v1.12.2 driver")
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
	driver := filepath.Join(candidate, "docs/repro/17-cancellation/driver")
	common := filepath.Join(driver, "common.go")

	cases := fixtures()
	for _, src := range []string{"15-until-every-zone", "16-everyday-queries"} {
		cases = append(cases, importFixtures(candidate, src)...)
	}
	fixtureCount := len(cases)
	cases = append(cases, randomCases(*seed, *randomCount)...)
	checkIDs(cases)
	casesFile := filepath.Join(*work, "cases.json")
	writeJSON(casesFile, cases)

	bins := map[string]string{"v1.12.2": filepath.Join(*work, "driver-v1.12.2"), "candidate": filepath.Join(*work, "driver-candidate")}
	build(*baseline, []string{common, filepath.Join(driver, "baseline.go")}, bins["v1.12.2"])
	build(candidate, []string{common, filepath.Join(driver, "candidate.go")}, bins["candidate"])

	// The candidate also iterates and queries under three contexts, about
	// four times the baseline's work; under a full parallel load a case near
	// the baseline's limit measured up to seven times its baseline time, so
	// the candidate's limit is eight times longer.
	candTimeout := 8 * *timeout
	results := map[string]map[string]Result{}
	for _, name := range []string{"v1.12.2", "candidate"} {
		begin := time.Now()
		limit := *timeout
		if name == "candidate" {
			limit = candTimeout
		}
		results[name] = runAll(bins[name], casesFile, len(cases), limit, *jobs)
		fmt.Printf("ran %-9s %d cases in %s\n", name, len(results[name]), time.Since(begin).Round(time.Millisecond))
	}
	base, cand := results["v1.12.2"], results["candidate"]

	var failures, excluded []string
	counts := map[string]int{}
	checked := map[string]int{}
	var kept []Case
	for _, c := range cases {
		b, k := base[c.ID], cand[c.ID]
		if b.Status == "timeout" && c.Groups[0] == "random" {
			excluded = append(excluded, c.ID)
			continue
		}
		if b.Status != "end" || k.Status != "end" {
			failures = append(failures, fmt.Sprintf("%s: v1.12.2 %s, candidate %s (every kept case must finish)", c.ID, b.Status, k.Status))
			continue
		}
		kept = append(kept, c)
		switch {
		case b.Error != "":
			counts["refused"]++
		case b.Count == 0:
			counts["accepted, empty"]++
		default:
			counts["accepted, non-empty"]++
		}
		counts["form:"+c.Form]++
		if b.String != k.String || b.Error != k.Error {
			failures = append(failures, fmt.Sprintf("%s: schedule differs: %q %q / %q %q", c.ID, b.String, b.Error, k.String, k.Error))
			continue
		}
		if b.Occ != k.Occ {
			failures = append(failures, fmt.Sprintf("%s: Iterator differs from v1.12.2: %s / %s", c.ID, b.Occ, k.Occ))
		}
		if strings.Join(b.Between, ",") != strings.Join(k.Between, ",") {
			failures = append(failures, fmt.Sprintf("%s: Between differs from v1.12.2", c.ID))
		}
		for _, d := range k.Self {
			failures = append(failures, fmt.Sprintf("%s: %s", c.ID, d))
		}
		for name, n := range k.Checked {
			checked[name] += n
		}
		counts["windows"] += len(k.Between)
	}
	accepted := counts["accepted, non-empty"]
	if accepted*10 < len(kept)*9 {
		failures = append(failures, fmt.Sprintf("only %d of %d kept cases are accepted and non-empty (need 90%%)", accepted, len(kept)))
	}
	fmt.Printf("random cases left out because v1.12.2 did not finish in %s: %d %v\n", *timeout, len(excluded), excluded)
	fmt.Printf("cases: %d (%d fixtures, %d random); kept: %d\n", len(cases), fixtureCount, len(cases)-fixtureCount, len(kept))
	printCounts("  ", counts)
	fmt.Println("candidate context comparisons (IteratorContext and BetweenContext against Iterator and Between):")
	printCounts("  ", checked)

	// Positive controls, on the kept cases only.
	keptFile := filepath.Join(*work, "kept.json")
	writeJSON(keptFile, kept)
	for _, m := range mutants {
		tree := filepath.Join(*work, m.Name)
		makeMutant(candidate, tree, m)
		unit := runUnitTests(tree)
		bin := filepath.Join(*work, "driver-"+m.Name)
		build(tree, []string{common, filepath.Join(driver, "candidate.go")}, bin)
		mres := runAll(bin, keptFile, len(kept), candTimeout, *jobs)
		diff := 0
		for _, c := range kept {
			k, x := cand[c.ID], mres[c.ID]
			if x.Status != "end" || x.Occ != k.Occ || x.String != k.String || strings.Join(x.Between, ",") != strings.Join(k.Between, ",") || len(x.Self) != 0 {
				diff++
			}
		}
		caught := unit != "" || diff != 0
		fmt.Printf("%-24s unit tests: %-40s differential cases changed: %d\n", m.Name, orNone(unit), diff)
		switch {
		case m.Equivalent != "" && caught:
			failures = append(failures, fmt.Sprintf("%s is recorded as equivalent but was caught; update the record", m.Name))
		case m.Equivalent != "":
			fmt.Printf("  equivalent: %s\n", m.Equivalent)
		case !caught:
			failures = append(failures, fmt.Sprintf("%s not detected", m.Name))
		}
	}
	report(failures)
}

func orNone(s string) string {
	if s == "" {
		return "pass (not caught)"
	}
	return s
}

// runUnitTests runs the mission's unit tests in tree and returns the failing
// test names, or "" if they pass.
func runUnitTests(tree string) string {
	cmd := exec.Command("go", "test", "-count=1", "-run", unitTests, ".")
	cmd.Dir = tree
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	out, err := cmd.CombinedOutput()
	if err == nil {
		return ""
	}
	var names []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "--- FAIL: ") {
			names = append(names, strings.Fields(line)[2])
		}
	}
	if len(names) == 0 {
		return "build or run failure"
	}
	return "FAIL " + strings.Join(names, " ")
}

func printCounts(indent string, m map[string]int) {
	var names []string
	for k := range m {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		fmt.Printf("%s%-28s %7d\n", indent, k, m[k])
	}
}

func report(failures []string) {
	if len(failures) == 0 {
		fmt.Println("RESULT: PASS")
		return
	}
	for i, f := range failures {
		if i == 40 {
			fmt.Printf("... and %d more\n", len(failures)-40)
			break
		}
		fmt.Println("FAIL", f)
	}
	fmt.Println("RESULT: FAIL")
	os.Exit(1)
}

var zones = []string{"UTC", "America/New_York", "Europe/London", "Pacific/Apia", "Australia/Lord_Howe", "America/Sao_Paulo"}

// zoneStarts are local DTSTARTs just before an offset change, plus one plain.
var zoneStarts = map[string][]string{
	"UTC":                 {"20260101T090000", "20251231T230000"},
	"America/New_York":    {"20260307T013000", "20261031T013000", "20260101T090000"},
	"Europe/London":       {"20260328T003000", "20261024T013000"},
	"Pacific/Apia":        {"20111229T090000", "20110924T020000"},
	"Australia/Lord_Howe": {"20261003T013000", "20260404T013000"},
	"America/Sao_Paulo":   {"20181103T230000", "20190216T230000"},
}

func dtstartLine(zone, start string) string {
	if zone == "UTC" {
		return "DTSTART:" + start + "Z"
	}
	return "DTSTART;TZID=" + zone + ":" + start
}

func startTime(zone, start string) time.Time {
	loc, err := time.LoadLocation(zone)
	must(err)
	t, err := time.ParseInLocation("20060102T150405", start, loc)
	must(err)
	return t
}

func windowsFrom(t time.Time) [][2]string {
	f := func(d time.Duration) string { return t.Add(d).UTC().Format(time.RFC3339) }
	day := 24 * time.Hour
	return [][2]string{{f(-5 * day), f(2 * day)}, {f(day), f(30 * day)}, {f(100 * day), f(400 * day)}}
}

func fixtures() []Case {
	var cases []Case
	add := func(id, group, zone, start string, lines ...string) {
		t := startTime(zone, start)
		all := append([]string{dtstartLine(zone, start)}, lines...)
		form := "set"
		if len(lines) == 1 {
			form = "rule"
		}
		cases = append(cases, Case{ID: id, Groups: []string{"fixture", group}, Lines: all, Form: form, Windows: windowsFrom(t)})
	}
	list := func(lo, hi int) string {
		var v []string
		for i := lo; i <= hi; i++ {
			v = append(v, strconv.Itoa(i))
		}
		return strings.Join(v, ",")
	}
	repeat := func(v string, n int) string { return strings.TrimSuffix(strings.Repeat(v+",", n), ",") }
	// Benchmark and brief rules.
	add("submitter-secondly", "brief", "UTC", "20260101T090000", "RRULE:FREQ=SECONDLY;INTERVAL=2;BYSECOND=1")
	add("submitter-feb30", "brief", "UTC", "20260101T090000", "RRULE:FREQ=DAILY;BYMONTH=2;BYMONTHDAY=30")
	add("advisory-daily-dense", "brief", "UTC", "20260101T000000", "RRULE:FREQ=DAILY;BYHOUR="+list(0, 23)+";BYMINUTE="+list(0, 59)+";BYSECOND="+list(0, 59)+";COUNT=1500")
	add("ny-daily-bysetpos", "brief", "America/New_York", "20260301T000000", "RRULE:FREQ=DAILY;BYHOUR=1,2,3;BYMINUTE=0,30;BYSETPOS=-1,2;COUNT=200")
	add("sparse-minutely", "brief", "America/New_York", "20260101T000000", "RRULE:FREQ=MINUTELY;INTERVAL=7;BYHOUR=3;BYMINUTE=5;COUNT=100")
	// Duplicates and BYEASTER (D-3).
	add("dup-byyearday", "dedupe", "UTC", "20260101T000000", "RRULE:FREQ=YEARLY;BYYEARDAY="+repeat("366", 500)+",1,1;COUNT=8")
	add("dup-bymonthday", "dedupe", "America/New_York", "20260101T090000", "RRULE:FREQ=MONTHLY;BYMONTHDAY=1,-1,1,-1,15,15;BYMONTH=2,2,3,3,11;COUNT=20")
	add("dup-byday-setpos", "dedupe", "America/New_York", "20260101T090000", "RRULE:FREQ=MONTHLY;BYDAY=MO,MO,-1FR,-1FR;BYSETPOS=1,1,-1,-1,2;COUNT=20")
	add("dup-byweekno", "dedupe", "Europe/London", "20260101T090000", "RRULE:FREQ=YEARLY;BYWEEKNO=20,20,-1,-1,1;BYDAY=TU,TU,SA;COUNT=12")
	add("dup-plain-byday", "dedupe", "UTC", "20260101T090000", "RRULE:FREQ=WEEKLY;BYDAY="+repeat("MO", 20)+",FR,FR;COUNT=12")
	add("dup-byeaster", "dedupe", "UTC", "20260101T090000", "RRULE:FREQ=YEARLY;BYEASTER=0,0,-2,-2,1;COUNT=12")
	add("easter-out-of-reach", "dedupe", "UTC", "20260101T090000", "RRULE:FREQ=YEARLY;BYEASTER=1000000,-400,373,374,0;COUNT=5")
	add("easter-only-out-of-reach", "dedupe", "UTC", "20260101T090000", "RRULE:FREQ=YEARLY;BYEASTER=1000000,-1000000;UNTIL=20400101T000000Z")
	add("easter-edges", "dedupe", "UTC", "20260101T090000", "RRULE:FREQ=YEARLY;BYEASTER=-115,-80,292,250;COUNT=12")
	add("dup-sub-daily", "dedupe", "Pacific/Apia", "20111229T000000", "RRULE:FREQ=HOURLY;BYMINUTE=0,0,30,30;BYYEARDAY=363,363,364,365;COUNT=60")
	// Gaps, folds and pending drains.
	add("apia-gap-yearly", "gap", "Pacific/Apia", "20111229T000000", "RRULE:FREQ=YEARLY;BYMONTH=12;BYMONTHDAY=29,30;BYHOUR=1,2,3,4;UNTIL=20121231T000000Z")
	add("apia-gap-weekly", "gap", "Pacific/Apia", "20111229T000000", "RRULE:FREQ=WEEKLY;BYDAY=TH,FR;BYHOUR=1,2,3;UNTIL=20111230T230000Z")
	add("ny-fold-hourly", "gap", "America/New_York", "20261031T230000", "RRULE:FREQ=HOURLY;COUNT=10")
	add("ny-gap-minutely", "gap", "America/New_York", "20260308T013000", "RRULE:FREQ=MINUTELY;INTERVAL=15;COUNT=20")
	add("lord-howe-halfhour", "gap", "Australia/Lord_Howe", "20261003T013000", "RRULE:FREQ=MINUTELY;INTERVAL=10;COUNT=30")
	// Sets.
	add("set-rdate-exdate", "set", "America/New_York", "20260301T090000",
		"RRULE:FREQ=DAILY;COUNT=10", "RDATE;TZID=America/New_York:20260302T120000,20260303T090000", "EXDATE;TZID=America/New_York:20260304T090000", "EXDATE;VALUE=DATE:20260306")
	add("set-count1-then-rdate", "set", "UTC", "20260101T090000", "RRULE:FREQ=DAILY;COUNT=1", "RDATE:20260102T090000Z")
	add("set-rdate-only", "set", "UTC", "20260101T090000", "RDATE:20260103T000000Z,20260101T000000Z,20260102T000000Z,20260102T000000Z")
	add("set-many-exdates", "set", "UTC", "20260101T000000", "RRULE:FREQ=HOURLY;COUNT=300", "EXDATE:"+hours("20260101T", 0, 200, 3))
	return cases
}

func hours(day string, from, to, step int) string {
	var v []string
	base, _ := time.Parse("20060102T", day)
	for h := from; h < to; h += step {
		v = append(v, base.Add(time.Duration(h)*time.Hour).Format("20060102T150405Z"))
	}
	return strings.Join(v, ",")
}

func randomCases(seed int64, n int) []Case {
	rng := rand.New(rand.NewSource(seed))
	freqs := []string{"YEARLY", "MONTHLY", "WEEKLY", "DAILY", "HOURLY", "MINUTELY", "SECONDLY"}
	days := []string{"MO", "TU", "WE", "TH", "FR", "SA", "SU"}
	pick := func(lo, hi, k int, dup bool) string {
		var v []string
		for i := 0; i < k; i++ {
			x := lo + rng.Intn(hi-lo+1)
			v = append(v, strconv.Itoa(x))
			if dup && rng.Intn(2) == 0 {
				v = append(v, strconv.Itoa(x))
			}
		}
		return strings.Join(v, ",")
	}
	signed := func(max, k int, dup bool) string {
		var v []string
		for i := 0; i < k; i++ {
			x := 1 + rng.Intn(max)
			if rng.Intn(3) == 0 {
				x = -x
			}
			v = append(v, strconv.Itoa(x))
			if dup && rng.Intn(2) == 0 {
				v = append(v, strconv.Itoa(x))
			}
		}
		return strings.Join(v, ",")
	}
	var cases []Case
	for i := 0; i < n; i++ {
		zone := zones[rng.Intn(len(zones))]
		starts := zoneStarts[zone]
		start := starts[rng.Intn(len(starts))]
		freq := freqs[rng.Intn(len(freqs))]
		dup := rng.Intn(3) == 0
		parts := []string{"FREQ=" + freq}
		if rng.Intn(3) == 0 {
			parts = append(parts, "INTERVAL="+strconv.Itoa(2+rng.Intn(3)))
		}
		coarse := freq == "YEARLY" || freq == "MONTHLY" || freq == "WEEKLY" || freq == "DAILY"
		if rng.Intn(4) == 0 {
			parts = append(parts, "BYMONTH="+pick(1, 12, 1+rng.Intn(4), dup))
		}
		if freq != "WEEKLY" && rng.Intn(4) == 0 {
			parts = append(parts, "BYMONTHDAY="+signed(31, 1+rng.Intn(3), dup))
		}
		if (freq == "YEARLY" || !coarse) && rng.Intn(6) == 0 {
			parts = append(parts, "BYYEARDAY="+signed(366, 1+rng.Intn(3), dup))
		}
		if freq == "YEARLY" && rng.Intn(6) == 0 {
			parts = append(parts, "BYWEEKNO="+signed(53, 1+rng.Intn(2), dup))
		}
		if freq == "YEARLY" && rng.Intn(8) == 0 {
			parts = append(parts, "BYEASTER="+pick(-3, 3, 1+rng.Intn(2), dup))
		}
		if rng.Intn(3) == 0 {
			var v []string
			ordinal := (freq == "MONTHLY" || freq == "YEARLY") && rng.Intn(2) == 0
			for k := 0; k < 1+rng.Intn(3); k++ {
				d := days[rng.Intn(7)]
				if ordinal {
					d = strconv.Itoa(1+rng.Intn(3)) + d
					if rng.Intn(3) == 0 {
						d = "-" + d
					}
				}
				v = append(v, d)
				if dup && rng.Intn(2) == 0 {
					v = append(v, d)
				}
			}
			parts = append(parts, "BYDAY="+strings.Join(v, ","))
		}
		if coarse || rng.Intn(2) == 0 {
			if rng.Intn(3) == 0 {
				parts = append(parts, "BYHOUR="+pick(0, 23, 1+rng.Intn(3), dup))
			}
			if rng.Intn(3) == 0 {
				parts = append(parts, "BYMINUTE="+pick(0, 59, 1+rng.Intn(3), dup))
			}
		}
		if len(parts) > 1 && rng.Intn(5) == 0 {
			parts = append(parts, "BYSETPOS="+signed(4, 1+rng.Intn(2), dup))
		}
		t := startTime(zone, start)
		// COUNT and UNTIL together are refused by default (RFC 5545), and
		// repro 16's fixtures cover that refusal; a quarter have neither and
		// are drained to the 2,000-value cap.
		switch rng.Intn(4) {
		case 0, 1:
			parts = append(parts, "COUNT="+strconv.Itoa(1+rng.Intn(60)))
		case 2:
			parts = append(parts, "UNTIL="+t.Add(time.Duration(1+rng.Intn(800))*24*time.Hour).UTC().Format("20060102T150405Z"))
		}
		lines := []string{dtstartLine(zone, start), "RRULE:" + strings.Join(parts, ";")}
		form := "rule"
		if rng.Intn(2) == 0 {
			form = "set"
			stamp := func(d time.Duration) string { return t.Add(d).UTC().Format("20060102T150405Z") }
			unit := map[bool]time.Duration{true: 24 * time.Hour, false: time.Hour}[coarse]
			var rd, ex []string
			for k := 0; k < rng.Intn(4); k++ {
				rd = append(rd, stamp(time.Duration(rng.Intn(40))*unit+time.Duration(rng.Intn(2))*30*time.Minute))
			}
			for k := 0; k < rng.Intn(4); k++ {
				ex = append(ex, stamp(time.Duration(rng.Intn(40))*unit))
			}
			if len(rd) != 0 {
				lines = append(lines, "RDATE:"+strings.Join(rd, ","))
			}
			if len(ex) != 0 {
				lines = append(lines, "EXDATE:"+strings.Join(ex, ","))
			}
			if rng.Intn(4) == 0 {
				lines = append(lines, "EXDATE;VALUE=DATE:"+t.Add(time.Duration(rng.Intn(20))*24*time.Hour).Format("20060102"))
			}
		}
		cases = append(cases, Case{ID: fmt.Sprintf("random-%04d", i), Groups: []string{"random", "freq:" + freq}, Lines: lines, Form: form, Windows: windowsFrom(t)})
	}
	return cases
}

// importFixtures takes the fixture list of another repro program: it copies
// docs/repro/<name>/main.go into a temporary package of the candidate tree,
// renames its main, adds one that prints fixtures() as JSON, and runs it.
func importFixtures(candidate, name string) []Case {
	src, err := ioutil.ReadFile(filepath.Join(candidate, "docs/repro", name, "main.go"))
	must(err)
	if bytes.Count(src, []byte("\nfunc main() {")) != 1 || bytes.Count(src, []byte("\nfunc fixtures() []Case {")) != 1 {
		fatal(fmt.Errorf("%s: main or fixtures not found", name))
	}
	src = bytes.Replace(src, []byte("//go:build ignore\n// +build ignore\n"), nil, 1)
	src = bytes.Replace(src, []byte("\nfunc main() {"), []byte("\nfunc originalMain() {"), 1)
	dir := filepath.Join(candidate, "zz_cancellation_fixtures")
	must(os.MkdirAll(dir, 0o755))
	defer os.RemoveAll(dir)
	must(ioutil.WriteFile(filepath.Join(dir, "main.go"), src, 0o644))
	dump := "package main\n\nimport (\n\t\"encoding/json\"\n\t\"os\"\n)\n\nvar _ = originalMain\n\nfunc main() { json.NewEncoder(os.Stdout).Encode(fixtures()) }\n"
	must(ioutil.WriteFile(filepath.Join(dir, "zz_dump.go"), []byte(dump), 0o644))
	cmd := exec.Command("go", "run", "./zz_cancellation_fixtures")
	cmd.Dir = candidate
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	must(err)
	var cases []Case
	must(json.Unmarshal(out, &cases))
	prefix := "r" + name[:2] + "-"
	for i := range cases {
		cases[i].ID = prefix + cases[i].ID
		if cases[i].Form == "" {
			// Repro 15 has no Form field. It evaluates every case given as
			// lines as a Set (its "form:set" cases add RDATEs and EXDATEs),
			// and builds its Fixed and Instant cases as a rule.
			cases[i].Form = "set"
			if len(cases[i].Fixed) != 0 || len(cases[i].Instant) != 0 {
				cases[i].Form = "rule"
			}
		}
		cases[i].Groups = []string{"fixture", "repro" + name[:2]}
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

// makeMutant copies the candidate package (root Go files, test files and
// go.mod) and applies the mutant's replacement, which must match once.
func makeMutant(candidate, dir string, m mutant) {
	must(os.MkdirAll(dir, 0o755))
	files, err := filepath.Glob(filepath.Join(candidate, "*.go"))
	must(err)
	for _, f := range append(files, filepath.Join(candidate, "go.mod"), filepath.Join(candidate, "go.sum")) {
		data, err := ioutil.ReadFile(f)
		if os.IsNotExist(err) {
			continue
		}
		must(err)
		if filepath.Base(f) == m.File {
			if n := bytes.Count(data, []byte(m.Old)); n != 1 {
				fatal(fmt.Errorf("%s: replacement occurs %d times in %s, want 1", m.Name, n, m.File))
			}
			data = bytes.Replace(data, []byte(m.Old), []byte(m.New), 1)
		}
		must(ioutil.WriteFile(filepath.Join(dir, filepath.Base(f)), data, 0o644))
	}
	// Test fixtures read from testdata, if any.
	if _, err := os.Stat(filepath.Join(candidate, "testdata")); err == nil {
		cmd := exec.Command("cp", "-R", filepath.Join(candidate, "testdata"), dir)
		must(cmd.Run())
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
					cmd := exec.Command(bin, "-cases", casesFile, "-from", strconv.Itoa(from), "-to", strconv.Itoa(c.to), "-timeout", timeout.String())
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
