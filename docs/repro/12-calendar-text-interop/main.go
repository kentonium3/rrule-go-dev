//go:build ignore
// +build ignore

// Golden comparison for the calendar-text interoperability change (public
// milestone v1.12.0). Run it from the candidate tree:
//
//	go run ./docs/repro/12-calendar-text-interop/main.go -baseline-tree "$BASE" -work "$WORK"
//
// where $BASE is a writable copy of the v1.11.1 module source (README.md). It
//
//  1. builds the unchanged 09 driver (driver/main.go with parse_default.go, then
//     with parse_lenient.go) against v1.11.1; for the candidate, it copies
//     driver/main.go and this directory's parse_resolver_*.go into a build
//     directory inside the candidate tree, so candidate rows that name a zone
//     in the fixed test resolver's table parse with that resolver;
//  2. runs all four builds over every earlier corpus and the new one, and
//     compares v1.11.1 with the candidate, mode by mode, row by row: every row
//     must be identical, except rows listed in overrides.json, which must equal
//     their expected result and differ from v1.11.1;
//  3. sensitivity: doctors copies of the candidate output and requires each
//     doctoring to be detected.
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
	"sort"
	"strings"
)

const (
	here   = "docs/repro/12-calendar-text-interop"
	driver = "docs/repro/09-parser-conformance/driver"
)

var corpora = []struct{ name, path string }{
	{"corpus-dst", "docs/repro/05-07-backlog/golden/corpus-dst.json"},
	{"corpus-forms", "docs/repro/05-07-backlog/golden/corpus-forms.json"},
	{"corpus-gap", "docs/repro/08-dst-gap/corpus-gap.json"},
	{"corpus-conformance", "docs/repro/09-parser-conformance/corpus-conformance.json"},
	{"corpus-year0", "docs/repro/10-crashes-and-races/corpus-year0.json"},
	{"corpus-content-lines", here + "/corpus-content-lines.json"},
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

// override is one intended difference. The expected row starts from the
// v1.11.1 row named by same_as (an equivalent control in the same corpus and
// mode) or, without it, from the v1.11.1 row itself; each expected_* field
// then replaces one field. modes limits the override to some modes.
type override struct {
	ID                  string    `json:"id"`
	Reason              string    `json:"reason"`
	Modes               []string  `json:"modes,omitempty"`
	SameAs              string    `json:"same_as,omitempty"`
	ExpectedString      *string   `json:"expected_string,omitempty"`
	ExpectedError       *string   `json:"expected_error,omitempty"`
	ExpectedOccurrences *[]string `json:"expected_occurrences,omitempty"`
	ExpectedExhausted   *bool     `json:"expected_exhausted,omitempty"`
	ExpectedUnanchored  *string   `json:"expected_unanchored_string,omitempty"`
	ExpectedNonconf     *bool     `json:"expected_nonconforming,omitempty"`
}

func (o override) inMode(mode string) bool {
	if len(o.Modes) == 0 {
		return true
	}
	for _, m := range o.Modes {
		if m == mode {
			return true
		}
	}
	return false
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
	if r.Occurrences == nil {
		r.Occurrences = []string{}
	}
	b, err := json.Marshal(r)
	must(err)
	return string(b)
}

func expected(b row, base []row, ov override) (row, error) {
	exp := b
	if ov.SameAs != "" {
		found := false
		for _, r := range base {
			if r.ID == ov.SameAs {
				exp, found = r, true
				break
			}
		}
		if !found {
			return row{}, fmt.Errorf("same_as row %s not found", ov.SameAs)
		}
		exp.ID = b.ID
	}
	if ov.ExpectedString != nil {
		exp.String = *ov.ExpectedString
	}
	if ov.ExpectedError != nil {
		exp.Error = *ov.ExpectedError
	}
	if ov.ExpectedOccurrences != nil {
		exp.Occurrences = *ov.ExpectedOccurrences
	}
	if ov.ExpectedExhausted != nil {
		exp.Exhausted = *ov.ExpectedExhausted
	}
	if ov.ExpectedUnanchored != nil {
		exp.Unanchored = *ov.ExpectedUnanchored
	}
	if ov.ExpectedNonconf != nil {
		exp.Nonconforming = *ov.ExpectedNonconf
	}
	return exp, nil
}

// compare returns one line per rule broken, and the override ids it used.
func compare(mode string, base, cand []row, ovs map[string]override) (failures []string, used map[string]bool) {
	used = map[string]bool{}
	if len(base) == 0 || len(base) != len(cand) {
		return []string{fmt.Sprintf("%s: row count mismatch: v1.11.1=%d candidate=%d", mode, len(base), len(cand))}, used
	}
	for i := range base {
		b, c := base[i], cand[i]
		fail := func(format string, args ...interface{}) {
			failures = append(failures, fmt.Sprintf("%s %s: %s\n    v1.11.1   = %s\n    candidate = %s",
				mode, b.ID, fmt.Sprintf(format, args...), canonical(b), canonical(c)))
		}
		if b.ID != c.ID {
			fail("row ID/order mismatch (candidate %s)", c.ID)
			continue
		}
		ov, listed := ovs[b.ID]
		if !listed || !ov.inMode(mode) {
			if canonical(b) != canonical(c) {
				fail("unlisted difference")
			}
			continue
		}
		used[b.ID] = true
		exp, err := expected(b, base, ov)
		if err != nil {
			fail("%v", err)
			continue
		}
		if canonical(c) != canonical(exp) {
			fail("override row differs from its expected result\n    expected  = %s", canonical(exp))
		}
		if canonical(b) == canonical(c) {
			fail("override row: identical to v1.11.1, so the listed change did not happen")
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

func copyFile(src, dst string) {
	b, err := ioutil.ReadFile(src)
	must(err)
	must(ioutil.WriteFile(dst, b, 0o644))
}

func main() {
	baseTree := flag.String("baseline-tree", "", "writable copy of the v1.11.1 module source")
	work := flag.String("work", "", "scratch directory for binaries and outputs")
	flag.Parse()
	if *baseTree == "" || *work == "" {
		must(fmt.Errorf("-baseline-tree and -work are required"))
	}
	cwd, err := os.Getwd()
	must(err)
	d := filepath.Join(cwd, driver)

	// The candidate build directory sits inside the candidate module so the
	// driver imports the candidate; a leading underscore keeps ./... away.
	candDir := filepath.Join(cwd, here, "_build")
	must(os.MkdirAll(candDir, 0o755))
	defer os.RemoveAll(candDir)
	copyFile(filepath.Join(d, "main.go"), filepath.Join(candDir, "main.go"))

	bins := map[string]string{}
	for _, mode := range modes {
		bins["base-"+mode] = filepath.Join(*work, "v1111-"+mode)
		bins["cand-"+mode] = filepath.Join(*work, "candidate-"+mode)
		build(*baseTree, bins["base-"+mode], filepath.Join(d, "main.go"), filepath.Join(d, "parse_"+mode+".go"))
		resolverFile := filepath.Join(candDir, "parse_resolver_"+mode+".go")
		copyFile(filepath.Join(cwd, here, "parse_resolver_"+mode+".go"), resolverFile)
		build(cwd, bins["cand-"+mode], filepath.Join(candDir, "main.go"), resolverFile)
		must(os.Remove(resolverFile))
	}

	var ovf struct {
		Overrides []override `json:"overrides"`
	}
	b, err := ioutil.ReadFile(filepath.Join(here, "overrides.json"))
	must(err)
	must(json.Unmarshal(b, &ovf))
	ovs := map[string]override{}
	for _, o := range ovf.Overrides {
		if _, dup := ovs[o.ID]; dup {
			must(fmt.Errorf("override %s listed twice", o.ID))
		}
		if strings.TrimSpace(o.Reason) == "" {
			must(fmt.Errorf("override %s has no reason", o.ID))
		}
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
			base := run(bins["base-"+mode], filepath.Join(cwd, c.path), filepath.Join(*work, c.name+"-v1111-"+mode+".json"))
			cand := run(bins["cand-"+mode], filepath.Join(cwd, c.path), filepath.Join(*work, c.name+"-candidate-"+mode+".json"))
			results = append(results, result{mode, c.name, base, cand})
			failures, used := compare(mode, base, cand, ovs)
			for id := range used {
				usedAll[mode+" "+id] = true
			}
			fmt.Printf("%-22s %-8s rows=%-4d listed-changes=%-3d failures=%d\n", c.name, mode, len(base), len(used), len(failures))
			for _, f := range failures {
				fmt.Println("  FAIL", f)
				failed = true
			}
		}
	}
	var unused []string
	for _, o := range ovf.Overrides {
		for _, mode := range modes {
			if o.inMode(mode) && !usedAll[mode+" "+o.ID] {
				unused = append(unused, fmt.Sprintf("override %s not present in %s output", o.ID, mode))
			}
		}
	}
	sort.Strings(unused)
	for _, u := range unused {
		fmt.Println("  FAIL", u)
		failed = true
	}

	// Sensitivity: each doctored candidate output must produce a failure.
	pick := func(corpus, mode string) result {
		for _, r := range results {
			if r.corpus == corpus && r.mode == mode {
				return r
			}
		}
		must(fmt.Errorf("no result for %s %s", corpus, mode))
		return result{}
	}
	forms := pick("corpus-forms", "lenient")
	cl := pick("corpus-content-lines", "default")
	firstAccepted := -1
	for i, r := range forms.cand {
		if r.Error == "" && len(r.Occurrences) > 0 {
			firstAccepted = i
			break
		}
	}
	if firstAccepted < 0 {
		must(fmt.Errorf("no accepted row in corpus-forms"))
	}
	doctorings := []struct {
		name   string
		source result
		doctor func([]row)
	}{
		{"inherited row occurrence", forms, func(rs []row) { rs[firstAccepted].Occurrences[0] = "1999-01-01T00:00:00Z" }},
		{"inherited row String()", forms, func(rs []row) { rs[firstAccepted].String += ";X" }},
		{"inherited row error", forms, func(rs []row) { rs[firstAccepted].Error = "doctored" }},
		{"unlisted new row changed", cl, func(rs []row) { rs[find(rs, "cl-control-set")].Occurrences[0] = "1999-01-01T00:00:00Z" }},
		{"listed row String()", cl, func(rs []row) { rs[find(rs, "cl-crlf-set")].String += "\nRDATE:20990101T000000Z" }},
		{"listed row occurrence", cl, func(rs []row) { rs[find(rs, "cl-exdate-date-timed")].Occurrences[1] = "2026-01-02T09:00:00Z" }},
		{"resolver row rejected", cl, func(rs []row) {
			i := find(rs, "cl-resolver-dtstart")
			rs[i] = row{ID: rs[i].ID, Error: "DTSTART: unknown time zone Eastern Standard Time", Occurrences: []string{}}
		}},
		{"rejected row now accepted", cl, func(rs []row) {
			i := find(rs, "cl-e6-dtstart")
			rs[i].Error, rs[i].Occurrences = "", []string{"2026-01-01T09:00:00Z"}
		}},
	}
	for _, dr := range doctorings {
		cand := clone(dr.source.cand)
		dr.doctor(cand)
		failures, _ := compare(dr.source.mode, dr.source.base, cand, ovs)
		detected := len(failures) > 0
		fmt.Printf("sensitivity %-30s detected=%v\n", dr.name, detected)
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
