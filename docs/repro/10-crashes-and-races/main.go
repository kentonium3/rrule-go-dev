//go:build ignore
// +build ignore

// Golden comparison for the crashes-and-races change (public issues
// kentonium3/rrule-go#27 and #28). Run it from the candidate tree:
//
//	go run ./docs/repro/10-crashes-and-races/main.go -baseline-tree "$BASE" -work "$WORK"
//
// where $BASE is a writable copy of the v1.11.0 module source (README.md). It
//
//  1. builds the unchanged 09 driver (driver/main.go with parse_default.go, then
//     with parse_lenient.go) against v1.11.0 and against the candidate;
//  2. runs all four builds over the five corpora and compares v1.11.0 with the
//     candidate, mode by mode, row by row: every row must be identical, except
//     rows listed in overrides.json, which have field-level expectations;
//  3. sensitivity: doctors copies of the candidate output in seven ways and
//     requires each doctoring to be detected.
//
// It exits non-zero if any row breaks a rule, an override is unused, or any
// doctoring goes undetected.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	here   = "docs/repro/10-crashes-and-races"
	driver = "docs/repro/09-parser-conformance/driver"
)

var corpora = []struct{ name, path string }{
	{"corpus-dst", "docs/repro/05-07-backlog/golden/corpus-dst.json"},
	{"corpus-forms", "docs/repro/05-07-backlog/golden/corpus-forms.json"},
	{"corpus-gap", "docs/repro/08-dst-gap/corpus-gap.json"},
	{"corpus-conformance", "docs/repro/09-parser-conformance/corpus-conformance.json"},
	{"corpus-year0", here + "/corpus-year0.json"},
}

var modes = []string{"default", "lenient"}

type row struct {
	ID            string   `json:"id"`
	String        string   `json:"string"`
	Error         string   `json:"error"`
	Occurrences   []string `json:"occurrences"`
	Exhausted     bool     `json:"exhausted"`
	Nonconforming bool     `json:"nonconforming,omitempty"`
	Unanchored    string   `json:"unanchored_string,omitempty"`
}

type override struct {
	ID                  string   `json:"id"`
	Reason              string   `json:"reason"`
	ExpectedOccurrences []string `json:"expected_occurrences"`
	ExpectedExhausted   bool     `json:"expected_exhausted"`
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
}

func build(dir, out string, files ...string) {
	cmd := exec.Command("go", append([]string{"build", "-o", out}, files...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	cmd.Stderr = os.Stderr
	must(cmd.Run())
}

func run(bin, corpus, out string) []row {
	cmd := exec.Command(bin, "-corpus", corpus, "-out", out)
	cmd.Stderr = os.Stderr
	must(cmd.Run())
	b, err := ioutil.ReadFile(out)
	must(err)
	var rows []row
	must(json.Unmarshal(b, &rows))
	return rows
}

func canonical(r row) string {
	b, err := json.Marshal(r)
	must(err)
	return string(b)
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// compare returns one line per rule broken, and the override ids it used.
func compare(mode string, base, cand []row, ovs map[string]override) (failures []string, used map[string]bool) {
	used = map[string]bool{}
	if len(base) == 0 || len(base) != len(cand) {
		return []string{fmt.Sprintf("%s: row count mismatch: v1.11.0=%d candidate=%d", mode, len(base), len(cand))}, used
	}
	for i := range base {
		b, c := base[i], cand[i]
		fail := func(format string, args ...interface{}) {
			failures = append(failures, fmt.Sprintf("%s %s: %s\n    v1.11.0   = %s\n    candidate = %s",
				mode, b.ID, fmt.Sprintf(format, args...), canonical(b), canonical(c)))
		}
		if b.ID != c.ID {
			fail("row ID/order mismatch (candidate %s)", c.ID)
			continue
		}
		ov, listed := ovs[b.ID]
		if !listed {
			if canonical(b) != canonical(c) {
				fail("unlisted difference")
			}
			continue
		}
		used[b.ID] = true
		if b.String != c.String || b.Unanchored != c.Unanchored {
			fail("override row: String() changed")
		}
		if b.Nonconforming != c.Nonconforming {
			fail("override row: nonconforming changed")
		}
		switch {
		case c.Error == b.Error:
		case c.Error == "" && b.Error != "":
			// An error may disappear only where v1.11.0 failed on the row.
		default:
			fail("override row: error changed")
		}
		if !sameStrings(c.Occurrences, ov.ExpectedOccurrences) || c.Exhausted != ov.ExpectedExhausted {
			fail("override row: occurrences differ from the hand-written reference %v (exhausted %v)", ov.ExpectedOccurrences, ov.ExpectedExhausted)
		}
		if canonical(b) == canonical(c) {
			fail("override row: identical to v1.11.0, so the listed change did not happen")
		}
	}
	return failures, used
}

func clone(rows []row) []row {
	out := make([]row, len(rows))
	for i, r := range rows {
		r.Occurrences = append([]string(nil), r.Occurrences...)
		out[i] = r
	}
	return out
}

func find(rows []row, id string) int {
	for i, r := range rows {
		if r.ID == id {
			return i
		}
	}
	must(fmt.Errorf("row %s not found", id))
	return -1
}

func main() {
	baseTree := flag.String("baseline-tree", "", "writable copy of the v1.11.0 module source")
	work := flag.String("work", "", "scratch directory for binaries and outputs")
	flag.Parse()
	if *baseTree == "" || *work == "" {
		must(fmt.Errorf("-baseline-tree and -work are required"))
	}
	cwd, err := os.Getwd()
	must(err)
	d := filepath.Join(cwd, driver)

	bins := map[string]string{}
	for _, mode := range modes {
		files := []string{filepath.Join(d, "main.go"), filepath.Join(d, "parse_"+mode+".go")}
		bins["base-"+mode] = filepath.Join(*work, "v1110-"+mode)
		bins["cand-"+mode] = filepath.Join(*work, "candidate-"+mode)
		build(*baseTree, bins["base-"+mode], files...)
		build(cwd, bins["cand-"+mode], files...)
	}

	var ovf struct {
		Overrides []override `json:"overrides"`
	}
	b, err := ioutil.ReadFile(filepath.Join(here, "overrides.json"))
	must(err)
	must(json.Unmarshal(b, &ovf))
	ovs := map[string]override{}
	for _, o := range ovf.Overrides {
		ovs[o.ID] = o
	}

	type result struct {
		mode, corpus string
		base, cand   []row
	}
	var results []result
	failed := false
	usedAll := map[string]bool{}
	for _, c := range corpora {
		for _, mode := range modes {
			base := run(bins["base-"+mode], filepath.Join(cwd, c.path), filepath.Join(*work, c.name+"-v1110-"+mode+".json"))
			cand := run(bins["cand-"+mode], filepath.Join(cwd, c.path), filepath.Join(*work, c.name+"-candidate-"+mode+".json"))
			results = append(results, result{mode, c.name, base, cand})
			failures, used := compare(mode, base, cand, ovs)
			for id := range used {
				usedAll[mode+" "+id] = true
			}
			changed := len(used)
			fmt.Printf("%-20s %-8s rows=%-4d listed-changes=%d failures=%d\n", c.name, mode, len(base), changed, len(failures))
			for _, f := range failures {
				fmt.Println("  FAIL", f)
				failed = true
			}
		}
	}
	for _, o := range ovf.Overrides {
		for _, mode := range modes {
			if !usedAll[mode+" "+o.ID] {
				fmt.Printf("  FAIL override %s not present in %s output\n", o.ID, mode)
				failed = true
			}
		}
	}

	// Sensitivity: each doctored candidate output must produce a failure.
	var year0 result
	for _, r := range results {
		if r.corpus == "corpus-year0" && r.mode == "default" {
			year0 = r
		}
	}
	var forms result
	for _, r := range results {
		if r.corpus == "corpus-forms" && r.mode == "lenient" {
			forms = r
		}
	}
	firstAccepted := -1
	for i, r := range forms.cand {
		if r.Error == "" && len(r.Occurrences) > 0 {
			firstAccepted = i
			break
		}
	}
	doctorings := []struct {
		name   string
		source result
		doctor func([]row)
	}{
		{"changed occurrence", forms, func(rs []row) { rs[firstAccepted].Occurrences[0] = "1999-01-01T00:00:00Z" }},
		{"changed String()", forms, func(rs []row) { rs[firstAccepted].String += ";X" }},
		{"accepted row now rejected", forms, func(rs []row) { rs[firstAccepted].Error = "doctored" }},
		{"unlisted year-0 row changed", year0, func(rs []row) { rs[find(rs, "y0-daily")].Occurrences[1] = "0000-01-03T00:00:00Z" }},
		{"override row String() changed", year0, func(rs []row) { rs[find(rs, "y0-monthly")].String += ";X" }},
		{"override row nonconforming changed", year0, func(rs []row) { rs[find(rs, "y0-weekly")].Nonconforming = true }},
		{"override row wrong occurrence", year0, func(rs []row) { rs[find(rs, "y0-yearly")].Occurrences[0] = "0001-01-01T00:00:00Z" }},
	}
	if firstAccepted < 0 {
		must(fmt.Errorf("no accepted row in corpus-forms"))
	}
	for _, dr := range doctorings {
		cand := clone(dr.source.cand)
		dr.doctor(cand)
		failures, _ := compare(dr.source.mode, dr.source.base, cand, ovs)
		detected := len(failures) > 0
		fmt.Printf("sensitivity %-36s detected=%v\n", dr.name, detected)
		if !detected {
			failed = true
		}
	}
	if failed {
		fmt.Println("RESULT: FAIL")
		os.Exit(1)
	}
	fmt.Println("RESULT: PASS")
}
