//go:build ignore
// +build ignore

// Golden comparison for RFC 5545 Erratum 4271 (public kentonium3/rrule-go#14).
//
// It runs the unchanged inherited driver docs/repro/05-07-backlog/golden/main.go
// in a baseline tree (v1.9.0) and in the current tree, on the inherited DST and
// forms corpora and on corpus-gap.json, then compares the outputs field by field:
//
//   - String(), error and exhaustion must be byte-equal in every row;
//   - each differing occurrence must be explained individually as
//     (a) a gap instance now included: the instant lies within a spring-forward
//     transition's first gap-length seconds, which is where a nonexistent
//     clock resolves with the pre-gap offset;
//     (b) a COUNT, sample-window or BYSETPOS consequence of (a) in the same row;
//     (c) an ordering repair;
//   - corpus-gap rows marked expect_change must differ, and the others must not.
//
// Finally it doctors three copies of the current output and requires each to
// fail: a non-gap occurrence altered, a String() altered, and a changing gap row
// reverted to its baseline value.
//
//	git archive 21cc96e | tar -x -C "$BASE"
//	go run ./docs/repro/08-dst-gap/main.go -baseline-tree "$BASE" -work "$WORK" > report.md
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type fixture struct {
	ID           string `json:"id"`
	Rule         string `json:"rule"`
	Location     string `json:"location,omitempty"`
	LocationKind string `json:"location_kind,omitempty"`
	ExpectChange *bool  `json:"expect_change,omitempty"`
	Start        string `json:"start,omitempty"`
	Action       string `json:"action,omitempty"`
}
type corpus struct {
	Cases []fixture `json:"cases"`
}
type row struct {
	ID          string   `json:"id"`
	String      string   `json:"string"`
	Error       string   `json:"error"`
	Occurrences []string `json:"occurrences"`
	Exhausted   bool     `json:"exhausted"`
}

var corpora = []string{
	"docs/repro/05-07-backlog/golden/corpus-dst.json",
	"docs/repro/05-07-backlog/golden/corpus-forms.json",
	"docs/repro/08-dst-gap/corpus-gap.json",
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func readJSON(path string, v interface{}) {
	b, err := os.ReadFile(path)
	must(err)
	must(json.Unmarshal(b, v))
}

// collect runs the driver from tree's cwd, so it imports tree's library.
func collect(tree, corpusPath, out string) []row {
	cmd := exec.Command("go", "run", "./docs/repro/05-07-backlog/golden/main.go", "-corpus", corpusPath, "-out", out)
	cmd.Dir = tree
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	cmd.Stderr = os.Stderr
	must(cmd.Run())
	var rows []row
	readJSON(out, &rows)
	return rows
}

var tzid = regexp.MustCompile(`DTSTART;TZID=([^:;]+)[:;]`)

func location(f fixture) *time.Location {
	name := ""
	if f.LocationKind == "" && f.Location != "" {
		name = f.Location
	} else if m := tzid.FindStringSubmatch(f.Rule); m != nil && f.LocationKind == "" {
		name = m[1]
	}
	if name == "" {
		return time.UTC
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}
	return loc
}

// gapInstant reports whether t is in [T, T+gap) for a spring-forward
// transition T, and returns the nonexistent wall clock it resolves from.
func gapInstant(t time.Time, loc *time.Location) (bool, string) {
	start, _ := t.In(loc).ZoneBounds()
	if start.IsZero() {
		return false, ""
	}
	_, after := start.In(loc).Zone()
	_, before := start.Add(-time.Second).In(loc).Zone()
	gap := time.Duration(after-before) * time.Second
	if gap <= 0 || t.Sub(start) >= gap {
		return false, ""
	}
	pre := time.FixedZone("pre-gap", before)
	return true, fmt.Sprintf("nonexistent local %s; gap %s to %s", t.In(pre).Format("2006-01-02 15:04:05"),
		start.In(pre).Format("2006-01-02 15:04"), start.Add(gap).In(pre).Format("2006-01-02 15:04"))
}

// gapLength is the length of the spring-forward gap whose resolved instants
// contain t (gapInstant(t) must be true).
func gapLength(t time.Time, loc *time.Location) time.Duration {
	start, _ := t.In(loc).ZoneBounds()
	_, after := start.In(loc).Zone()
	_, before := start.Add(-time.Second).In(loc).Zone()
	return time.Duration(after-before) * time.Second
}

var freqRe = regexp.MustCompile(`FREQ=([A-Z]+)`)

var wkstRe = regexp.MustCompile(`WKST=([A-Z]{2})`)

// periodKey names the FREQ period that contains a local wall time w.
func periodKey(rule string, w time.Time) string {
	freq := "DAILY"
	if f := freqRe.FindStringSubmatch(rule); f != nil {
		freq = f[1]
	}
	switch freq {
	case "YEARLY":
		return w.Format("2006")
	case "MONTHLY":
		return w.Format("2006-01")
	case "WEEKLY":
		wkst := map[string]time.Weekday{"SU": 0, "MO": 1, "TU": 2, "WE": 3, "TH": 4, "FR": 5, "SA": 6}
		start := time.Monday
		if m := wkstRe.FindStringSubmatch(rule); m != nil {
			start = wkst[m[1]]
		}
		back := (int(w.Weekday()) - int(start) + 7) % 7
		return w.AddDate(0, 0, -back).Format("2006-01-02")
	case "HOURLY":
		return w.Format("2006-01-02T15")
	case "MINUTELY":
		return w.Format("2006-01-02T15:04")
	case "SECONDLY":
		return w.Format("2006-01-02T15:04:05")
	}
	return w.Format("2006-01-02")
}

var exdateRe = regexp.MustCompile(`(?m)^EXDATE(?:;TZID=([^:;]+))?:([0-9TZ,]+)\s*$`)

// gapExdates counts EXDATE values that are gap instants: each removes a gap
// instance that still took a COUNT position.
func gapExdates(rule string, loc *time.Location) int {
	n := 0
	for _, m := range exdateRe.FindAllStringSubmatch(rule, -1) {
		l := loc // a value without a zone uses the set's location (str.go)
		if m[1] != "" {
			if z, err := time.LoadLocation(m[1]); err == nil {
				l = z
			}
		}
		for _, v := range strings.Split(m[2], ",") {
			var t time.Time
			var err error
			if strings.HasSuffix(v, "Z") {
				t, err = time.Parse("20060102T150405Z", v)
			} else {
				t, err = time.ParseInLocation("20060102T150405", v, l)
			}
			if err == nil {
				if ok, _ := gapInstant(t, loc); ok {
					n++
				}
			}
		}
	}
	return n
}

func parse(v string) time.Time {
	t, err := time.Parse(time.RFC3339, v)
	must(err)
	return t
}
func ascending(v []string) bool {
	for i := 1; i < len(v); i++ {
		if !parse(v[i]).After(parse(v[i-1])) {
			return false
		}
	}
	return true
}

// compareRow returns explanation lines and failure lines for one row.
func compareRow(f fixture, b, c row) (notes, fails []string) {
	fail := func(format string, a ...interface{}) { fails = append(fails, fmt.Sprintf(format, a...)) }
	if b.ID != f.ID || c.ID != f.ID {
		fail("row ID mismatch")
		return
	}
	if b.String != c.String {
		fail("String() differs: %q vs %q", b.String, c.String)
	}
	if b.Error != c.Error {
		fail("error differs: %q vs %q", b.Error, c.Error)
	}
	if b.Exhausted != c.Exhausted {
		fail("exhaustion differs: %v vs %v", b.Exhausted, c.Exhausted)
	}
	same := strings.Join(b.Occurrences, ",") == strings.Join(c.Occurrences, ",")
	if f.ExpectChange != nil && *f.ExpectChange == same {
		fail("expect_change=%v but occurrences changed=%v", *f.ExpectChange, !same)
	}
	if same {
		return
	}
	if !ascending(c.Occurrences) {
		fail("current occurrences are not strictly ascending")
	}
	loc := location(f)
	// Multiset difference.
	count := map[string]int{}
	for _, v := range b.Occurrences {
		count[v]++
	}
	var extras, missing []string
	for _, v := range c.Occurrences {
		if count[v] > 0 {
			count[v]--
		} else {
			extras = append(extras, v)
		}
	}
	for _, v := range b.Occurrences {
		if count[v] > 0 {
			count[v]--
			missing = append(missing, v)
		}
	}
	if len(extras) == 0 && len(missing) == 0 {
		if ascending(b.Occurrences) {
			fail("same values, different order, and the baseline was already ascending")
		} else {
			notes = append(notes, "(c) ordering repair: same instants, now strictly ascending")
		}
		return
	}
	// (a) first: each gap instance, keyed by the FREQ period of its nominal
	// (pre-gap) wall time. A BYSETPOS consequence must share such a period.
	gapExtras := 0
	gapPeriods := map[string]bool{}
	var others []string
	for _, v := range extras {
		t := parse(v)
		if ok, why := gapInstant(t, loc); ok {
			gapExtras++
			_, before := t.Add(-gapLength(t, loc)).In(loc).Zone()
			gapPeriods[periodKey(c.String, t.In(time.FixedZone("", before)))] = true
			notes = append(notes, fmt.Sprintf("+ %s (a) gap instance now included: %s", v, why))
		} else {
			others = append(others, v)
		}
	}
	bysetpos := func(t time.Time) bool {
		return strings.Contains(c.String, "BYSETPOS") && gapPeriods[periodKey(c.String, t.In(loc))]
	}
	for _, v := range others {
		if bysetpos(parse(v)) {
			notes = append(notes, fmt.Sprintf("+ %s (b) BYSETPOS consequence: a gap instance in its period now takes a position", v))
		} else {
			fail("unexplained added occurrence %s", v)
		}
	}
	latest := time.Time{}
	for _, v := range c.Occurrences {
		if t := parse(v); t.After(latest) {
			latest = t
		}
	}
	var suffix []string
	for _, v := range missing {
		t := parse(v)
		if bysetpos(t) {
			notes = append(notes, fmt.Sprintf("- %s (b) BYSETPOS consequence: a gap instance in its period now takes a position", v))
		} else if t.After(latest) {
			suffix = append(suffix, v)
		} else {
			fail("unexplained removed occurrence %s", v)
		}
	}
	if len(suffix) != 0 {
		// Each trailing loss needs its own cause: a gap instance added earlier
		// in the row, or a gap instance that EXDATE removed after it was counted.
		excluded := gapExdates(f.Rule, loc)
		if len(suffix) <= gapExtras+excluded {
			for _, v := range suffix {
				reason := "sample window (first 16)"
				if c.Exhausted {
					reason = "COUNT"
				}
				notes = append(notes, fmt.Sprintf("- %s (b) %s consequence: a gap instance earlier in the row took a position (%d added, %d removed by EXDATE)", v, reason, gapExtras, excluded))
			}
		} else {
			for _, v := range suffix {
				fail("unexplained removed trailing occurrence %s", v)
			}
		}
	}
	return
}

type result struct {
	rows, identical, changed, failed int
	report                           []string
	verdicts                         map[string]string
}

// oracleRow is the input of TestGoldenChangedRowsMatchOracle.
type oracleRow struct {
	ID          string   `json:"id"`
	Rule        string   `json:"rule"`
	Location    string   `json:"location"`
	Start       string   `json:"start"`
	Action      string   `json:"action"`
	Occurrences []string `json:"occurrences"`
	Exhausted   bool     `json:"exhausted"`
}

var oracleRuns int

// oracleVerdicts runs the package's reference oracle on every row whose
// occurrences differ from the baseline. A changed row is accepted only when
// it is exactly the oracle's expansion (RFC 5545 section 3.3.5, Erratum 4271).
func oracleVerdicts(cases [][]fixture, base, cur [][]row) map[string]string {
	var rows []oracleRow
	for k := range cases {
		for i, f := range cases[k] {
			if i >= len(base[k]) || i >= len(cur[k]) {
				continue
			}
			if strings.Join(base[k][i].Occurrences, ",") == strings.Join(cur[k][i].Occurrences, ",") {
				continue
			}
			loc := f.Location
			if f.LocationKind != "" {
				loc = "unmodelled-" + f.LocationKind
			}
			rows = append(rows, oracleRow{f.ID, f.Rule, loc, f.Start, f.Action, cur[k][i].Occurrences, cur[k][i].Exhausted})
		}
	}
	oracleRuns++
	in := filepath.Join(workDir, fmt.Sprintf("oracle-rows-%d.json", oracleRuns))
	out := filepath.Join(workDir, fmt.Sprintf("oracle-verdicts-%d.json", oracleRuns))
	b, err := json.Marshal(rows)
	must(err)
	must(os.WriteFile(in, b, 0o644))
	// A stale verdict file from an earlier run must never be read: remove it,
	// and require the oracle test to succeed and write a fresh one.
	if err := os.Remove(out); err != nil && !os.IsNotExist(err) {
		panic(err)
	}
	cmd := exec.Command("go", "test", "-count=1", "-run", "^TestGoldenChangedRowsMatchOracle$", ".")
	cmd.Env = append(os.Environ(), "GOWORK=off", "RRULE_GOLDEN_ROWS="+in, "RRULE_GOLDEN_VERDICTS="+out)
	if b, err := cmd.CombinedOutput(); err != nil {
		panic(fmt.Sprintf("oracle test failed: %v\n%s", err, b))
	}
	verdicts := map[string]string{}
	readJSON(out, &verdicts)
	if len(verdicts) != len(rows) {
		panic("oracle verdict count mismatch")
	}
	return verdicts
}

var workDir string

func compareAll(cases [][]fixture, base, cur [][]row) result {
	var r result
	verdicts := oracleVerdicts(cases, base, cur)
	r.verdicts = verdicts
	for k := range cases {
		if len(base[k]) != len(cases[k]) || len(cur[k]) != len(cases[k]) {
			r.failed++
			r.report = append(r.report, fmt.Sprintf("FAIL %s: corpus/output size mismatch", corpora[k]))
			continue
		}
		for i, f := range cases[k] {
			r.rows++
			notes, fails := compareRow(f, base[k][i], cur[k][i])
			if v, ok := verdicts[f.ID]; ok {
				if v == "ok" {
					notes = append(notes, "oracle: the row is exactly the RFC 5545 expansion")
				} else {
					fails = append(fails, v)
				}
			}
			switch {
			case len(fails) != 0:
				r.failed++
				r.report = append(r.report, fmt.Sprintf("FAIL %s", f.ID))
				for _, s := range append(fails, notes...) {
					r.report = append(r.report, "    "+s)
				}
			case len(notes) != 0:
				r.changed++
				r.report = append(r.report, fmt.Sprintf("CHANGED %s  `%s`", f.ID, strings.ReplaceAll(cur[k][i].String, "\n", " ")))
				for _, s := range notes {
					r.report = append(r.report, "    "+s)
				}
			default:
				r.identical++
			}
		}
	}
	return r
}

func clone(v [][]row) [][]row {
	b, err := json.Marshal(v)
	must(err)
	var out [][]row
	must(json.Unmarshal(b, &out))
	return out
}

func main() {
	baseTree := flag.String("baseline-tree", "", "exported v1.9.0 tree")
	work := flag.String("work", "", "directory for driver outputs")
	flag.Parse()
	if *baseTree == "" || *work == "" {
		fmt.Fprintln(os.Stderr, "need -baseline-tree and -work")
		os.Exit(2)
	}
	cwd, err := os.Getwd()
	must(err)
	must(os.MkdirAll(*work, 0o755))
	workDir = *work
	cases := make([][]fixture, len(corpora))
	base := make([][]row, len(corpora))
	cur := make([][]row, len(corpora))
	fmt.Println("# Golden comparison: Erratum 4271 against v1.9.0")
	fmt.Println()
	for k, p := range corpora {
		abs := filepath.Join(cwd, p)
		var c corpus
		readJSON(abs, &c)
		cases[k] = c.Cases
		name := strings.TrimSuffix(filepath.Base(p), ".json")
		base[k] = collect(*baseTree, abs, filepath.Join(*work, name+"-baseline.json"))
		cur[k] = collect(cwd, abs, filepath.Join(*work, name+"-current.json"))
		fmt.Printf("- `%s`: %d fixtures\n", p, len(c.Cases))
	}
	r := compareAll(cases, base, cur)
	fmt.Printf("\nrows=%d identical=%d changed-and-explained=%d failed=%d\n\n```text\n", r.rows, r.identical, r.changed, r.failed)
	for _, s := range r.report {
		fmt.Println(s)
	}
	fmt.Println("```")

	// Sensitivity checks: each doctored copy must fail.
	fmt.Println("\n## Sensitivity checks")
	sensitive := true
	// oracleID, when set, names the doctored row the oracle itself must reject,
	// so the check shows the oracle protection, not only another guard.
	oracleID := ""
	check := func(name string, doctor func(v [][]row) bool) {
		d := clone(cur)
		if !doctor(d) {
			fmt.Printf("- %s: NO SUITABLE ROW (check not run)\n", name)
			sensitive = false
			return
		}
		got := compareAll(cases, base, d)
		ok := got.failed > r.failed
		if oracleID != "" {
			v, seen := got.verdicts[oracleID]
			ok = ok && seen && v != "ok"
			name += fmt.Sprintf(" [oracle rejects %s: %v]", oracleID, seen && v != "ok")
		}
		fmt.Printf("- %s: failed rows %d → %d: %s\n", name, r.failed, got.failed, map[bool]string{true: "detected", false: "NOT DETECTED"}[ok])
		sensitive = sensitive && ok
	}
	check("non-gap occurrence altered by one minute", func(v [][]row) bool {
		for k := range v {
			for i, x := range v[k] {
				if len(x.Occurrences) > 1 && strings.Join(x.Occurrences, ",") == strings.Join(base[k][i].Occurrences, ",") {
					t := parse(x.Occurrences[1]).Add(time.Minute)
					if ok, _ := gapInstant(t, location(cases[k][i])); !ok {
						v[k][i].Occurrences[1] = t.UTC().Format(time.RFC3339)
						return true
					}
				}
			}
		}
		return false
	})
	check("String() altered", func(v [][]row) bool {
		for k := range v {
			for i := range v[k] {
				if v[k][i].String != "" {
					v[k][i].String += ";WKST=MO"
					return true
				}
			}
		}
		return false
	})
	check("changing gap row reverted to its baseline value", func(v [][]row) bool {
		k := len(corpora) - 1
		for i, f := range cases[k] {
			if f.ExpectChange != nil && *f.ExpectChange {
				v[k][i] = base[k][i]
				return true
			}
		}
		return false
	})
	byID := func(v [][]row, id string) *row {
		for k := range cases {
			for i, f := range cases[k] {
				if f.ID == id {
					return &v[k][i]
				}
			}
		}
		return nil
	}
	check("COUNT row truncated to its first occurrence (review finding 2)", func(v [][]row) bool {
		x := byID(v, "gap-ny-daily-0230-count")
		if x == nil || len(x.Occurrences) < 2 {
			return false
		}
		x.Occurrences = x.Occurrences[:1]
		return true
	})
	check("BYSETPOS row: ordinary occurrence moved one minute (review finding 3)", func(v [][]row) bool {
		x := byID(v, "gap-ny-yearly-bysetpos")
		if x == nil || len(x.Occurrences) == 0 {
			return false
		}
		last := len(x.Occurrences) - 1
		x.Occurrences[last] = parse(x.Occurrences[last]).Add(time.Minute).UTC().Format(time.RFC3339)
		return true
	})
	oracleID = "gap-ny-daily-0230-count"
	check("gap instance moved one minute (review cycle 2, finding 1)", func(v [][]row) bool {
		x := byID(v, "gap-ny-daily-0230-count")
		for i, o := range x.Occurrences {
			if o == "2027-03-14T07:30:00Z" {
				x.Occurrences[i] = "2027-03-14T07:31:00Z"
				return true
			}
		}
		return false
	})
	oracleID = "gap-ny-yearly-bysetpos"
	check("wrong-minute value inserted in a BYSETPOS gap year (review cycle 2, finding 2)", func(v [][]row) bool {
		x := byID(v, "gap-ny-yearly-bysetpos")
		const bad = "2027-03-13T07:31:00Z"
		for i, o := range x.Occurrences {
			if o > bad {
				x.Occurrences = append(x.Occurrences[:i], append([]string{bad}, x.Occurrences[i:]...)...)
				return true
			}
		}
		return false
	})
	oracleID = "gap-ny-yearly-bysetpos"
	check("BYSETPOS row loses its final occurrence (review cycle 2, finding 3)", func(v [][]row) bool {
		x := byID(v, "gap-ny-yearly-bysetpos")
		x.Occurrences = x.Occurrences[:len(x.Occurrences)-1]
		return true
	})
	oracleID = "gap-ny-daily-0230-count"
	check("COUNT row regains the baseline's final occurrence (review cycle 2, finding 3)", func(v [][]row) bool {
		x := byID(v, "gap-ny-daily-0230-count")
		b := byID(base, "gap-ny-daily-0230-count")
		x.Occurrences = append(x.Occurrences, b.Occurrences[len(b.Occurrences)-1])
		return true
	})
	oracleID = "gap-ny-exdate-not-generated"
	check("EXDATE of a time the rule never generates credits a lost occurrence (review cycle 2, finding 4)", func(v [][]row) bool {
		x := byID(v, "gap-ny-exdate-not-generated")
		if x == nil {
			return false
		}
		x.Occurrences = x.Occurrences[:len(x.Occurrences)-1]
		return true
	})
	oracleID = "gap-set-ny-exdate-unqualified"
	check("unqualified EXDATE: doctored row keeps the excluded gap instant (review cycle 4)", func(v [][]row) bool {
		x := byID(v, "gap-set-ny-exdate-unqualified")
		if x == nil {
			return false
		}
		const kept = "2027-03-14T07:30:00Z"
		for i, o := range x.Occurrences {
			if o > kept {
				x.Occurrences = append(x.Occurrences[:i], append([]string{kept}, x.Occurrences[i:]...)...)
				return true
			}
		}
		return false
	})
	oracleID = ""
	if r.failed != 0 || !sensitive {
		os.Exit(1)
	}
}
