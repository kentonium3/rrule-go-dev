//go:build ignore
// +build ignore

// Comparator 25: VTIMEZONE definitions and component parsing (public
// milestone 1.15.0, kentonium3/rrule-go#64), compared with v1.14.0. Run it
// from the candidate tree:
//
//	go run ./docs/repro/25-vtimezone/main.go -baseline-tree "$BASE" -work "$WORK"
//
// where $BASE is a writable copy of the v1.14.0 module source (for example
// `git archive v1.14.0 | tar -x -C "$BASE"` in a clone of
// kentonium3/rrule-go) and $WORK a scratch directory.
//
// It copies driver/main.go into a build directory inside each tree, with
// driver/zone_baseline.go for v1.14.0 (which has no ParseVTimezone) or
// driver/zone_candidate.go for the candidate, builds and runs both, and
// compares their rows:
//
//   - a row listed in expected.json must equal its expected result exactly,
//     and must differ from v1.14.0;
//   - every other row must be byte-identical to v1.14.0;
//   - every listed row must be present.
//
// The rows are the compatibility rows of the design brief (wrappers without
// a VTIMEZONE, a VALARM, deep zone-free nesting, zone-free text), the changed
// rows (the brief's misread example, an Outlook event, unbalanced text, two
// events, a duplicate TZID, and the rule path reading a wrapper), the writer
// rows of research R-7 (locations named with ';', ':' or ',', and a location
// named UTC with a non-zero offset, each used in code for DTSTART, RDATE and
// EXDATE, plus PERIOD RDATEs from parsed text), the compiled-UTC limit row,
// and the round trips of research R-8. Sensitivity checks then doctor copies
// of the candidate output, and each must be detected.
//
// It prints every row and exits non-zero if any rule is broken.
// out-v1.14.0.txt is its output.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const here = "docs/repro/25-vtimezone"

type result struct {
	ID          string   `json:"id,omitempty"`
	String      string   `json:"string,omitempty"`
	Error       string   `json:"error,omitempty"`
	Occurrences []string `json:"occurrences,omitempty"`
}

type expectation struct {
	ID       string `json:"id"`
	Reason   string `json:"reason"`
	Expected result `json:"expected"`
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
}

func copyFile(src, dst string) {
	b, err := ioutil.ReadFile(src)
	must(err)
	must(ioutil.WriteFile(dst, b, 0o644))
}

// buildAndRun builds the driver with one zone adapter against the module at
// tree, from a build directory inside it (a leading underscore keeps ./...
// away), runs it and returns its rows.
func buildAndRun(cwd, tree, adapter, bin string) []result {
	dir := filepath.Join(tree, "_vtz25build")
	must(os.MkdirAll(dir, 0o755))
	defer os.RemoveAll(dir)
	for _, f := range []string{"main.go", adapter} {
		copyFile(filepath.Join(cwd, here, "driver", f), filepath.Join(dir, f))
	}
	cmd := exec.Command("go", "build", "-o", bin, filepath.Join(dir, "main.go"), filepath.Join(dir, adapter))
	cmd.Dir = tree
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	cmd.Stderr = os.Stderr
	must(cmd.Run())
	out, err := exec.Command(bin).Output()
	must(err)
	var rows []result
	must(json.Unmarshal(out, &rows))
	return rows
}

func canonical(r result) string {
	r.ID = ""
	b, err := json.Marshal(r)
	must(err)
	return string(b)
}

// compare returns one line per rule broken.
func compare(base, cand []result, exp map[string]expectation) []string {
	var failures []string
	if len(base) == 0 || len(base) != len(cand) {
		return []string{fmt.Sprintf("row count mismatch: v1.14.0=%d candidate=%d", len(base), len(cand))}
	}
	seen := map[string]bool{}
	for i := range base {
		b, c := base[i], cand[i]
		if b.ID != c.ID {
			failures = append(failures, fmt.Sprintf("row %d: ID mismatch: %s and %s", i, b.ID, c.ID))
			continue
		}
		e, listed := exp[b.ID]
		switch {
		case !listed && canonical(b) != canonical(c):
			failures = append(failures, fmt.Sprintf("%s: unlisted difference\n    v1.14.0   = %s\n    candidate = %s", b.ID, canonical(b), canonical(c)))
		case listed:
			seen[b.ID] = true
			if canonical(c) != canonical(e.Expected) {
				failures = append(failures, fmt.Sprintf("%s: differs from its expected result\n    expected  = %s\n    candidate = %s",
					b.ID, canonical(e.Expected), canonical(c)))
			}
			if canonical(b) == canonical(c) {
				failures = append(failures, fmt.Sprintf("%s: identical to v1.14.0, so the listed change did not happen", b.ID))
			}
		}
	}
	for id := range exp {
		if !seen[id] {
			failures = append(failures, fmt.Sprintf("%s: listed in expected.json but not in the output", id))
		}
	}
	return failures
}

func main() {
	baseTree := flag.String("baseline-tree", "", "writable copy of the v1.14.0 module source")
	work := flag.String("work", "", "scratch directory for binaries")
	flag.Parse()
	if *baseTree == "" || *work == "" {
		must(fmt.Errorf("-baseline-tree and -work are required"))
	}
	cwd, err := os.Getwd()
	must(err)
	base := buildAndRun(cwd, *baseTree, "zone_baseline.go", filepath.Join(*work, "vtz25-baseline"))
	cand := buildAndRun(cwd, cwd, "zone_candidate.go", filepath.Join(*work, "vtz25-candidate"))

	var ef struct {
		Expected []expectation `json:"expected"`
	}
	b, err := ioutil.ReadFile(filepath.Join(cwd, here, "expected.json"))
	must(err)
	must(json.Unmarshal(b, &ef))
	exp := map[string]expectation{}
	for _, e := range ef.Expected {
		if _, dup := exp[e.ID]; dup {
			must(fmt.Errorf("expected.json lists %s twice", e.ID))
		}
		if strings.TrimSpace(e.Reason) == "" {
			must(fmt.Errorf("expected.json: %s has no reason", e.ID))
		}
		exp[e.ID] = e
	}

	unchanged, changed := 0, 0
	for i := range base {
		if i >= len(cand) {
			break
		}
		if e, ok := exp[base[i].ID]; ok {
			changed++
			fmt.Printf("changed   %s\n    reason    = %s\n    v1.14.0   = %s\n    candidate = %s\n", base[i].ID, e.Reason, canonical(base[i]), canonical(cand[i]))
		} else {
			unchanged++
			fmt.Printf("unchanged %s = %s\n", base[i].ID, canonical(cand[i]))
		}
	}
	failed := false
	for _, f := range compare(base, cand, exp) {
		fmt.Println("  FAIL", f)
		failed = true
	}
	fmt.Printf("rows=%d unchanged=%d changed=%d (expected.json lists %d)\n", len(base), unchanged, changed, len(exp))

	// Sensitivity: each doctored candidate output must produce a failure.
	find := func(rows []result, id string) int {
		for i, r := range rows {
			if r.ID == id {
				return i
			}
		}
		must(fmt.Errorf("row %s not found", id))
		return -1
	}
	doctorings := []struct {
		name   string
		doctor func([]result)
	}{
		{"unchanged row String()", func(rs []result) { rs[find(rs, "compat-valarm/default")].String += "\nRDATE:20990101T000000Z" }},
		{"unchanged writer row", func(rs []result) {
			i := find(rs, "writer-utc-plus1-rdate")
			rs[i].String = strings.Replace(rs[i].String, "RDATE:", "RDATE;TZID=UTC:", 1)
		}},
		{"changed row as v1.14.0", func(rs []result) { i := find(rs, "changed-brief-example/lenient"); rs[i] = base[i] }},
		{"changed row occurrence", func(rs []result) {
			rs[find(rs, "roundtrip-shadow-with")].Occurrences[1] = "2025-03-02T09:00:00-05:00[America/New_York]"
		}},
		{"error row accepted", func(rs []result) {
			i := find(rs, "changed-two-vevents/default")
			rs[i] = result{ID: rs[i].ID, String: "DTSTART:20250101T000000Z"}
		}},
	}
	for _, d := range doctorings {
		k := make([]result, len(cand))
		for i, r := range cand {
			r.Occurrences = append([]string(nil), r.Occurrences...)
			k[i] = r
		}
		d.doctor(k)
		detected := len(compare(base, k, exp)) > 0
		fmt.Printf("sensitivity %-24s detected=%v\n", d.name, detected)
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
