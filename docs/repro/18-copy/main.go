//go:build ignore
// +build ignore

// Mutant runner for mission copy-without-sharing (kentonium3/rrule-go#45):
// each mutant undoes one part of RRule.Clone or Set.Clone, and the clone tests
// (TestClone*, ExampleRRule_Clone, TestNewRRuleSharesOrigOptions) must fail
// for it. The unmutated tree must pass. Run from the module root:
//
//	go run ./docs/repro/18-copy/main.go -work <scratch dir>
//
// See README.md.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type mutant struct {
	name     string
	old, new string // one textual edit to clone.go
}

func mutants() []mutant {
	var ms []mutant
	optCopy := []struct{ field, helper string }{
		{"Bysetpos", "copyInts"}, {"Bymonth", "copyInts"}, {"Bymonthday", "copyInts"},
		{"Byyearday", "copyInts"}, {"Byweekno", "copyInts"}, {"Byweekday", "copyWeekdays"},
		{"Byhour", "copyInts"}, {"Byminute", "copyInts"}, {"Bysecond", "copyInts"},
		{"Byeaster", "copyInts"},
	}
	for _, f := range optCopy {
		ms = append(ms, mutant{
			name: "opt-" + f.field,
			old:  fmt.Sprintf("\tc.%s = %s(o.%s)\n", f.field, f.helper, f.field),
			new:  "",
		})
	}
	ms = append(ms,
		mutant{"orig-shallow", "c.OrigOptions = cloneOptions(r.OrigOptions)", "c.OrigOptions = r.OrigOptions"},
		mutant{"opts-shallow", "c.Options = cloneOptions(r.Options)", "c.Options = r.Options"},
	)
	privCopy := []struct{ field, helper string }{
		{"bysetpos", "copyInts"}, {"bymonth", "copyInts"}, {"bymonthday", "copyInts"},
		{"bynmonthday", "copyInts"}, {"byyearday", "copyInts"}, {"byweekno", "copyInts"},
		{"byweekday", "copyInts"}, {"bynweekday", "copyWeekdays"}, {"byhour", "copyInts"},
		{"byminute", "copyInts"}, {"bysecond", "copyInts"}, {"byeaster", "copyInts"},
		{"timeset", "copyTimes"},
	}
	for _, f := range privCopy {
		ms = append(ms, mutant{
			name: "priv-" + f.field,
			old:  fmt.Sprintf("\tc.%s = %s(r.%s)\n", f.field, f.helper, f.field),
			new:  "",
		})
	}
	ms = append(ms,
		mutant{"parse-dropped",
			"\tc.Options = cloneOptions(r.Options)\n",
			"\tc.Options = cloneOptions(r.Options)\n\tc.OrigOptions.parse = nil\n\tc.Options.parse = nil\n"},
		mutant{"set-rule-shared", "rrule:        set.rrule.Clone(),", "rrule:        set.rrule,"},
		mutant{"set-rdate-shared", "rdate:        copyTimes(set.rdate),", "rdate:        set.rdate,"},
		mutant{"set-exdate-shared", "exdate:       copyTimes(set.exdate),", "exdate:       set.exdate,"},
		mutant{"set-rdateParsed-shared", "rdateParsed:  copyParsed(set.rdateParsed),", "rdateParsed:  set.rdateParsed,"},
		mutant{"set-exdateParsed-shared", "exdateParsed: copyParsed(set.exdateParsed),", "exdateParsed: set.exdateParsed,"},
		mutant{"set-parsed-dropped",
			"\t\trdateParsed:  copyParsed(set.rdateParsed),\n\t\texdateParsed: copyParsed(set.exdateParsed),\n",
			"\t\trdateParsed:  nil,\n\t\texdateParsed: nil,\n"},
		mutant{"set-parsedStart-dropped", "parsedStart:  set.parsedStart,", "parsedStart:  nil,"},
	)
	return ms
}

type outcome struct {
	name    string
	verdict string // PASS (control), CAUGHT, MISSED, ERROR
	guard   bool   // caught only by TestCloneStructuralGuard
	failing []string
	detail  string
	elapsed time.Duration
}

func main() {
	work := flag.String("work", "", "scratch directory for the mutated trees (required)")
	timeout := flag.Duration("timeout", 5*time.Minute, "go test timeout per tree")
	parallel := flag.Int("parallel", 4, "trees tested at once")
	flag.Parse()
	if *work == "" {
		fmt.Fprintln(os.Stderr, "usage: go run ./docs/repro/18-copy/main.go -work <dir>")
		os.Exit(2)
	}
	src, err := os.ReadFile("clone.go")
	if err != nil {
		fmt.Fprintln(os.Stderr, "run from the module root:", err)
		os.Exit(2)
	}
	if err := os.MkdirAll(*work, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	jobs := append([]mutant{{name: "control"}}, mutants()...)
	results := make([]outcome, len(jobs))
	sem := make(chan struct{}, *parallel)
	var wg sync.WaitGroup
	for i, m := range jobs {
		wg.Add(1)
		go func(i int, m mutant) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = run(*work, m, src, *timeout)
		}(i, m)
	}
	wg.Wait()

	ok := true
	fmt.Printf("%-26s %-7s %s\n", "mutant", "verdict", "failing tests (top level)")
	for _, r := range results {
		v := r.verdict
		if r.guard {
			v += " (guard-only)"
		}
		fmt.Printf("%-26s %-20s %s\n", r.name, v, strings.Join(topLevel(r.failing), " "))
		if r.detail != "" {
			fmt.Printf("    %s\n", r.detail)
		}
		want := "CAUGHT"
		if r.name == "control" {
			want = "PASS"
		}
		if r.verdict != want {
			ok = false
		}
	}
	caught, guardOnly := 0, []string{}
	for _, r := range results[1:] {
		if r.verdict == "CAUGHT" {
			caught++
			if r.guard {
				guardOnly = append(guardOnly, r.name)
			}
		}
	}
	fmt.Printf("\ncontrol %s; %d of %d mutants caught; guard-only: %s\n",
		results[0].verdict, caught, len(results)-1, strings.Join(guardOnly, ", "))
	if ok {
		fmt.Println("RESULT: PASS")
		return
	}
	fmt.Println("RESULT: FAIL")
	os.Exit(1)
}

func run(work string, m mutant, src []byte, timeout time.Duration) outcome {
	began := time.Now()
	out := outcome{name: m.name}
	defer func() { out.elapsed = time.Since(began) }()
	tree := filepath.Join(work, "tree-"+m.name)
	if err := os.RemoveAll(tree); err != nil {
		out.verdict, out.detail = "ERROR", err.Error()
		return out
	}
	if err := copyTree(".", tree); err != nil {
		out.verdict, out.detail = "ERROR", "copy: "+err.Error()
		return out
	}
	text := string(src)
	if m.name != "control" {
		if n := strings.Count(text, m.old); n != 1 {
			out.verdict, out.detail = "ERROR", fmt.Sprintf("edit text occurs %d times in clone.go, want 1", n)
			return out
		}
		text = strings.Replace(text, m.old, m.new, 1)
	}
	if err := ioutil.WriteFile(filepath.Join(tree, "clone.go"), []byte(text), 0o644); err != nil {
		out.verdict, out.detail = "ERROR", err.Error()
		return out
	}

	cmd := exec.Command("go", "test", "-count=1", "-timeout", timeout.String(),
		"-run", "Clone|NewRRuleShares", "-json", ".")
	cmd.Dir = tree
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	runErr := cmd.Run()

	failing, built := parseJSON(&stdout)
	sort.Strings(failing)
	out.failing = failing
	switch {
	case !built:
		out.verdict = "ERROR"
		out.detail = "did not build: " + firstLine(stderr.String()+stdout.String())
	case runErr == nil && m.name == "control":
		out.verdict = "PASS"
	case runErr == nil:
		out.verdict = "MISSED"
	case m.name == "control":
		out.verdict, out.detail = "FAIL", "control failed: "+strings.Join(failing, " ")
	default:
		out.verdict = "CAUGHT"
		top := topLevel(failing)
		out.guard = len(top) == 1 && top[0] == "TestCloneStructuralGuard"
	}
	return out
}

// parseJSON returns the failing tests, and whether any test ran (the package built).
func parseJSON(r io.Reader) ([]string, bool) {
	var failing []string
	ran := false
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var ev struct{ Action, Test string }
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		if ev.Test != "" && ev.Action == "run" {
			ran = true
		}
		if ev.Test != "" && ev.Action == "fail" {
			failing = append(failing, ev.Test)
		}
	}
	return failing, ran
}

func topLevel(tests []string) []string {
	seen := map[string]bool{}
	var top []string
	for _, t := range tests {
		t = strings.SplitN(t, "/", 2)[0]
		if !seen[t] {
			seen[t] = true
			top = append(top, t)
		}
	}
	sort.Strings(top)
	return top
}

func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			return l
		}
	}
	return ""
}

// copyTree copies the module root's Go files, go.mod, go.sum and testdata.
func copyTree(from, to string) error {
	if err := os.MkdirAll(to, 0o755); err != nil {
		return err
	}
	entries, err := ioutil.ReadDir(from)
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := e.Name()
		switch {
		case e.IsDir() && name == "testdata":
			if err := copyDir(filepath.Join(from, name), filepath.Join(to, name)); err != nil {
				return err
			}
		case !e.IsDir() && (strings.HasSuffix(name, ".go") || name == "go.mod" || name == "go.sum"):
			if err := copyFile(filepath.Join(from, name), filepath.Join(to, name)); err != nil {
				return err
			}
		}
	}
	return nil
}

func copyDir(from, to string) error {
	return filepath.Walk(from, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}

func copyFile(from, to string) error {
	b, err := ioutil.ReadFile(from)
	if err != nil {
		return err
	}
	return ioutil.WriteFile(to, b, 0o644)
}
