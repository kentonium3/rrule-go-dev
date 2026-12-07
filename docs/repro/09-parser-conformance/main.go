//go:build ignore
// +build ignore

// Golden comparison for the parser-conformance change (public issues
// kentonium3/rrule-go#15 and #25). Run it from the candidate tree:
//
//	go run ./docs/repro/09-parser-conformance/main.go -baseline-tree "$BASE" -work "$WORK"
//
// where $BASE is a writable copy of the v1.10.0 module source (README.md). It
//
//  1. builds the unchanged 05-07 driver and the extended driver (driver/main.go
//     with parse_baseline.go) against v1.10.0, and the extended driver with
//     parse_default.go and parse_lenient.go against the candidate;
//  2. self-check: runs both v1.10.0 drivers over the three inherited corpora and
//     requires byte-identical output;
//  3. runs the three extended drivers over the four corpora and applies the
//     rules of research R-8 (README.md) to every row;
//  4. sensitivity: doctors copies of the outputs in seven ways and requires
//     each doctoring to be detected.
//
// It exits non-zero if the self-check fails, any row breaks a rule, or any
// doctoring goes undetected.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const here = "docs/repro/09-parser-conformance"

// corpora, in run order. The first three are inherited and never edited.
var corpora = []struct{ name, path string }{
	{"corpus-dst", "docs/repro/05-07-backlog/golden/corpus-dst.json"},
	{"corpus-forms", "docs/repro/05-07-backlog/golden/corpus-forms.json"},
	{"corpus-gap", "docs/repro/08-dst-gap/corpus-gap.json"},
	{"corpus-conformance", here + "/corpus-conformance.json"},
}

// meta is what the comparator reads from a corpus row or an overlay entry.
type meta struct {
	ID            string `json:"id"`
	Set           bool   `json:"set"`
	ExpectReject  bool   `json:"expect_reject"`
	ExpectedPart  string `json:"expected_part"`
	Check         *int   `json:"check"`
	ExpectedLine  string `json:"expected_line"`
	ExpectedCause string `json:"expected_cause"`
	RFC           string `json:"rfc"`
}

type row struct {
	ID            string   `json:"id"`
	String        string   `json:"string"`
	Error         string   `json:"error"`
	Occurrences   []string `json:"occurrences"`
	Exhausted     bool     `json:"exhausted"`
	Nonconforming bool     `json:"nonconforming,omitempty"`
	Unanchored    string   `json:"unanchored_string,omitempty"`
}

type outputs struct{ base, def, len []row }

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

func run(bin, corpus, out string) []byte {
	cmd := exec.Command(bin, "-corpus", corpus, "-out", out)
	cmd.Stderr = os.Stderr
	must(cmd.Run())
	b, err := ioutil.ReadFile(out)
	must(err)
	return b
}

func decode(b []byte) []row {
	var rows []row
	must(json.Unmarshal(b, &rows))
	return rows
}

func canonical(r row) string {
	b, err := json.Marshal(r)
	must(err)
	return string(b)
}

// compare applies the R-8 rules to one corpus and returns one line per failure.
func compare(ms []meta, o outputs) (failures []string) {
	if len(ms) == 0 || len(o.base) != len(ms) || len(o.def) != len(ms) || len(o.len) != len(ms) {
		return []string{fmt.Sprintf("row count mismatch: corpus=%d base=%d default=%d lenient=%d", len(ms), len(o.base), len(o.def), len(o.len))}
	}
	for i, m := range ms {
		b, d, l := o.base[i], o.def[i], o.len[i]
		if b.ID != m.ID || d.ID != m.ID || l.ID != m.ID {
			failures = append(failures, fmt.Sprintf("%s: row ID/order mismatch (base=%s default=%s lenient=%s)", m.ID, b.ID, d.ID, l.ID))
			continue
		}
		fail := func(format string, args ...interface{}) {
			failures = append(failures, fmt.Sprintf("%s: %s\n    v1.10.0 = %s\n    default = %s\n    lenient = %s",
				m.ID, fmt.Sprintf(format, args...), canonical(b), canonical(d), canonical(l)))
		}
		switch {
		case m.ExpectReject:
			if b.Error != "" {
				fail("expect_reject row rejected by v1.10.0 (an unchanged parser could pass it)")
				continue
			}
			if canonical(l) != canonical(b) {
				fail("expect_reject row: lenient output differs from v1.10.0")
			}
			if d.Error == "" {
				fail("expect_reject row accepted under the default")
				continue
			}
			if !d.Nonconforming {
				fail("expect_reject row: default error does not wrap ErrNonConformingRule")
			}
			if m.ExpectedPart == "" || !strings.Contains(d.Error, m.ExpectedPart) {
				fail("expect_reject row: default error does not name %q", m.ExpectedPart)
			}
			if d.String != "" || len(d.Occurrences) != 0 || d.Exhausted || d.Unanchored != "" {
				fail("expect_reject row: default rejected but produced output")
			}
		case b.Error == "":
			if canonical(d) != canonical(b) {
				fail("accepted row: default differs from v1.10.0")
			}
			if canonical(l) != canonical(b) {
				fail("accepted row: lenient differs from v1.10.0")
			}
		default:
			want := b
			if m.ExpectedCause != "" {
				if !m.Set || m.ExpectedLine == "" {
					fail("expected_cause needs a set row and expected_line")
					continue
				}
				if !strings.HasPrefix(b.Error, "StrToROption failed: ") && !strings.HasPrefix(b.Error, "NewRRule failed: ") {
					fail("expected_cause row is not a v1.10.0 RRULE-line failure")
				}
				want.Error = "invalid RRULE line " + strconv.Quote(m.ExpectedLine) + ": " + m.ExpectedCause
			}
			if d.Error == "" || l.Error == "" {
				fail("row rejected by v1.10.0 is accepted by a candidate mode")
				continue
			}
			if canonical(d) != canonical(want) {
				fail("rejected row: default differs (want error %q)", want.Error)
			}
			if canonical(l) != canonical(want) {
				fail("rejected row: lenient differs (want error %q)", want.Error)
			}
		}
	}
	return failures
}

func loadMeta(path, name string, overlay map[string]map[string]meta) []meta {
	b, err := ioutil.ReadFile(path)
	must(err)
	var c struct {
		Cases []meta `json:"cases"`
	}
	must(json.Unmarshal(b, &c))
	used := map[string]bool{}
	for i, m := range c.Cases {
		if o, ok := overlay[name][m.ID]; ok {
			if m.ExpectReject || m.ExpectedCause != "" {
				must(fmt.Errorf("%s/%s: overlay entry for a row that already carries expectations", name, m.ID))
			}
			o.ID, o.Set = m.ID, m.Set
			c.Cases[i] = o
			used[m.ID] = true
		}
	}
	for id, o := range overlay[name] {
		if !used[id] {
			must(fmt.Errorf("%s/%s: overlay entry names no row", name, id))
		}
		if o.ExpectReject && (o.RFC == "" || o.ExpectedPart == "") {
			must(fmt.Errorf("%s/%s: overlay expect_reject entry needs expected_part and an RFC citation", name, id))
		}
	}
	return c.Cases
}

func copyRows(rows []row) []row {
	out := make([]row, len(rows))
	for i, r := range rows {
		out[i] = r
		out[i].Occurrences = append([]string(nil), r.Occurrences...)
	}
	return out
}

type doctoring struct {
	name   string
	pick   func(m meta, o outputs, i int) bool
	doctor func(o *outputs, i int)
}

var doctorings = []doctoring{
	{"lenient row changed",
		func(m meta, o outputs, i int) bool {
			return !m.ExpectReject && o.base[i].Error == "" && len(o.base[i].Occurrences) > 0
		},
		func(o *outputs, i int) { o.len[i].Occurrences[0] = "1999-01-01T00:00:00Z" }},
	{"expect_reject row accepted",
		func(m meta, o outputs, i int) bool { return m.ExpectReject },
		func(o *outputs, i int) { o.def[i] = o.base[i] }},
	{"unexpected rejection",
		func(m meta, o outputs, i int) bool { return !m.ExpectReject && o.base[i].Error == "" },
		func(o *outputs, i int) {
			o.def[i] = row{ID: o.def[i].ID, Error: "doctored rejection", Occurrences: []string{}, Nonconforming: true}
		}},
	{"String() changed",
		func(m meta, o outputs, i int) bool {
			return !m.ExpectReject && o.base[i].Error == "" && o.base[i].String != ""
		},
		func(o *outputs, i int) { o.def[i].String += ";WKST=SU" }},
	{"wrapped cause changed identically in both candidate outputs",
		func(m meta, o outputs, i int) bool { return m.ExpectedCause != "" },
		func(o *outputs, i int) { o.def[i].Error += " (doctored)"; o.len[i].Error += " (doctored)" }},
	{"nonconforming flag cleared",
		func(m meta, o outputs, i int) bool { return m.ExpectReject },
		func(o *outputs, i int) { o.def[i].Nonconforming = false }},
	{"exhaustion flag changed",
		func(m meta, o outputs, i int) bool { return !m.ExpectReject && o.base[i].Error == "" },
		func(o *outputs, i int) { o.def[i].Exhausted = !o.def[i].Exhausted }},
}

func main() {
	baseTree := flag.String("baseline-tree", "", "writable copy of the v1.10.0 module source")
	work := flag.String("work", "", "empty directory for binaries and outputs")
	flag.Parse()
	if *baseTree == "" || *work == "" {
		fmt.Fprintln(os.Stderr, "usage: go run ./"+here+"/main.go -baseline-tree DIR -work DIR")
		os.Exit(2)
	}
	cand, err := os.Getwd()
	must(err)
	if _, err := os.Stat(filepath.Join(cand, here, "driver", "main.go")); err != nil {
		must(fmt.Errorf("run from the candidate tree root: %v", err))
	}
	if _, err := os.Stat(filepath.Join(*baseTree, "parser.go")); err == nil {
		must(fmt.Errorf("%s has parser.go: not the v1.10.0 source", *baseTree))
	}
	drv := filepath.Join(cand, here, "driver")
	bin := func(n string) string { return filepath.Join(*work, n) }
	build(*baseTree, bin("v110-original"), filepath.Join(cand, "docs/repro/05-07-backlog/golden/main.go"))
	build(*baseTree, bin("v110-extended"), filepath.Join(drv, "main.go"), filepath.Join(drv, "parse_baseline.go"))
	build(cand, bin("candidate-default"), filepath.Join(drv, "main.go"), filepath.Join(drv, "parse_default.go"))
	build(cand, bin("candidate-lenient"), filepath.Join(drv, "main.go"), filepath.Join(drv, "parse_lenient.go"))

	bad := 0
	fmt.Println("## Self-check: 05-07 driver and extended baseline driver on v1.10.0")
	for _, c := range corpora[:3] {
		p := filepath.Join(cand, c.path)
		a := run(bin("v110-original"), p, bin("selfcheck-original-"+c.name+".json"))
		e := run(bin("v110-extended"), p, bin("selfcheck-extended-"+c.name+".json"))
		n := len(decode(a))
		if !bytes.Equal(a, e) || n == 0 {
			bad++
			fmt.Printf("FAIL %s: outputs differ (%d rows)\n", c.name, n)
		} else {
			fmt.Printf("ok   %s: %d rows byte-identical\n", c.name, n)
		}
	}

	var overlay struct {
		Corpora map[string]map[string]meta `json:"corpora"`
	}
	ob, err := ioutil.ReadFile(filepath.Join(cand, here, "overrides.json"))
	must(err)
	must(json.Unmarshal(ob, &overlay))

	fmt.Println("\n## Comparison (research R-8)")
	all := map[string]struct {
		ms []meta
		o  outputs
	}{}
	checks := map[int]int{}
	total := 0
	for _, c := range corpora {
		p := filepath.Join(cand, c.path)
		ms := loadMeta(p, c.name, overlay.Corpora)
		o := outputs{
			base: decode(run(bin("v110-extended"), p, bin("v110-"+c.name+".json"))),
			def:  decode(run(bin("candidate-default"), p, bin("default-"+c.name+".json"))),
			len:  decode(run(bin("candidate-lenient"), p, bin("lenient-"+c.name+".json"))),
		}
		all[c.name] = struct {
			ms []meta
			o  outputs
		}{ms, o}
		var accepted, rejectExp, rejected, causes int
		for i, m := range ms {
			if m.ExpectReject && m.Check != nil {
				checks[*m.Check]++
			}
			switch {
			case m.ExpectReject:
				rejectExp++
			case len(o.base) > i && o.base[i].Error == "":
				accepted++
			default:
				rejected++
				if m.ExpectedCause != "" {
					causes++
				}
			}
		}
		total += len(ms)
		f := compare(ms, o)
		fmt.Printf("%-19s rows=%d accepted=%d expect_reject=%d rejected=%d (set-line causes=%d) failures=%d\n",
			c.name, len(ms), accepted, rejectExp, rejected, causes, len(f))
		for _, line := range f {
			fmt.Println("FAIL", c.name, line)
		}
		bad += len(f)
	}
	var missing []string
	for k := 0; k <= 10; k++ {
		if checks[k] == 0 {
			missing = append(missing, strconv.Itoa(k))
		}
	}
	keys := make([]int, 0, len(checks))
	for k := range checks {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	fmt.Printf("total rows=%d; expect_reject rows per catalogue check:", total)
	for _, k := range keys {
		fmt.Printf(" %d:%d", k, checks[k])
	}
	fmt.Println()
	if len(missing) > 0 {
		bad++
		fmt.Println("FAIL catalogue checks without an expect_reject row:", strings.Join(missing, ","))
	}

	fmt.Println("\n## Sensitivity: each doctoring must be detected")
	undetected := 0
	for _, dc := range doctorings {
		detected, tried := false, false
		for _, c := range corpora {
			x := all[c.name]
			for i, m := range x.ms {
				if i >= len(x.o.base) || !dc.pick(m, x.o, i) {
					continue
				}
				// Doctor a row that passes undoctored, so detection is the doctoring's.
				if f := compare(x.ms[i:i+1], outputs{x.o.base[i : i+1], x.o.def[i : i+1], x.o.len[i : i+1]}); len(f) != 0 {
					continue
				}
				d := outputs{copyRows(x.o.base), copyRows(x.o.def), copyRows(x.o.len)}
				dc.doctor(&d, i)
				before := len(compare(x.ms, x.o))
				after := compare(x.ms, d)
				tried = true
				for _, line := range after {
					if strings.HasPrefix(line, m.ID+":") {
						detected = true
					}
				}
				if len(after) <= before {
					detected = false
				}
				fmt.Printf("%-9s %s (row %s/%s)\n", map[bool]string{true: "detected", false: "MISSED"}[detected], dc.name, c.name, m.ID)
				break
			}
			if tried {
				break
			}
		}
		if !tried {
			fmt.Printf("MISSED    %s (no eligible row)\n", dc.name)
		}
		if !detected {
			undetected++
		}
	}
	fmt.Printf("\nself-check and comparison failures=%d; undetected doctorings=%d\n", bad, undetected)
	if bad != 0 || undetected != 0 {
		os.Exit(1)
	}
}
