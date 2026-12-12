//go:build ignore
// +build ignore

// Command samples checks success criterion SC-002 on a private directory of
// CalDAV sample files: each sample whose calendar body carries recurrence
// lines must parse without any cleaning by the caller.
//
// For each VTODO or VEVENT in a sample body (lines inside VTIMEZONE, VALARM
// and other nested components are left out), it takes the DTSTART, RRULE,
// RDATE and EXDATE content lines exactly as written, folds and line endings
// included, and parses them with Parser.RRuleSet in the default and the
// lenient mode. A component without RRULE, RDATE or EXDATE has no recurrence
// lines and is not checked.
//
// The STANDARD and DAYLIGHT observances of a VTIMEZONE also carry DTSTART
// with RRULE or RDATE, written by the same clients. They are not SC-002
// samples, but they are counted separately as a further check of client
// content lines.
//
// It prints counts only, and for a failure the class of the error, never
// sample text, so its output can be recorded. The sample files are private
// and are never committed.
//
//	go run ./docs/repro/12-calendar-text-interop/samples/main.go <dir>
package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kentonium3/rrule-go"
)

type sampleFile struct {
	Samples []struct {
		Body string `json:"body"`
	} `json:"samples"`
}

// physicalLines splits text after each line ending, keeping the ending.
func physicalLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\n':
			out = append(out, s[start:i+1])
			start = i + 1
		case '\r':
			if i+1 < len(s) && s[i+1] == '\n' {
				i++
			}
			out = append(out, s[start:i+1])
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

// contentLines groups physical lines into content lines: a line that starts
// with a space or tab continues the one before (RFC 5545 section 3.1). Each
// group is the raw text, folds and endings included.
func contentLines(body string) []string {
	var out []string
	for _, l := range physicalLines(body) {
		if len(out) > 0 && (l[0] == ' ' || l[0] == '\t') {
			out[len(out)-1] += l
			continue
		}
		out = append(out, l)
	}
	return out
}

// name returns a content line's property name, upper-cased, read through
// any folds.
func name(raw string) string {
	var b strings.Builder
	for _, l := range physicalLines(raw) {
		l = strings.TrimRight(l, "\r\n")
		if b.Len() > 0 {
			l = l[1:]
		}
		b.WriteString(l)
	}
	s := b.String()
	if i := strings.IndexAny(s, ";:"); i >= 0 {
		s = s[:i]
	}
	return strings.ToUpper(s)
}

func value(raw string) string {
	s := strings.TrimRight(raw, "\r\n")
	if i := strings.IndexByte(s, ':'); i >= 0 {
		return strings.ToUpper(strings.TrimSpace(s[i+1:]))
	}
	return ""
}

// components returns, for each component of one of the given kinds, its own
// recurrence lines.
func components(body string, kinds ...string) [][]string {
	want := func(v string) bool {
		for _, k := range kinds {
			if v == k {
				return true
			}
		}
		return false
	}
	var out [][]string
	var stack []string
	var cur []string
	for _, raw := range contentLines(body) {
		switch name(raw) {
		case "BEGIN":
			stack = append(stack, value(raw))
			if want(value(raw)) {
				cur = nil
			}
			continue
		case "END":
			if len(stack) > 0 {
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if want(top) {
					out = append(out, cur)
				}
			}
			continue
		}
		if len(stack) == 0 {
			continue
		}
		if !want(stack[len(stack)-1]) {
			continue
		}
		switch name(raw) {
		case "DTSTART", "RRULE", "RDATE", "EXDATE":
			cur = append(cur, raw)
		}
	}
	return out
}

func hasRecurrence(lines []string) bool {
	for _, l := range lines {
		if n := name(l); n == "RRULE" || n == "RDATE" || n == "EXDATE" {
			return true
		}
	}
	return false
}

// classes maps fragments of the library's error texts to fixed labels. An
// error that matches none is "other": error text is never printed, because it
// can quote sample content such as a zone or property name.
var classes = []struct{ fragment, label string }{
	{"unterminated quoted", "unterminated quoted parameter value"},
	{"unsupported VALUE", "unsupported VALUE"},
	{"resolver", "TZID resolver failure"},
	{"unknown time zone", "unknown time zone"},
	{"TZID must not", "TZID on a DATE or UTC value"},
	{"VALUE parameter does not match", "VALUE does not match the value"},
	{"unsupported parameter", "unsupported parameter"},
	{"unknown RRULE property", "unknown rule part"},
	{"undefined frequency", "bad FREQ"},
	{"undefined weekday", "bad weekday"},
	{"does not conform", "rule not conforming to RFC 5545"},
	{"must be between", "value out of range"},
	{"parsing time", "bad date or time"},
	{"bad format", "bad line or value format"},
	{"invalid RRULE", "invalid RRULE"},
}

// class reduces an error to one of the fixed labels.
func class(err error) string {
	text := err.Error()
	prop := "set"
	for _, p := range []string{"DTSTART", "RRULE", "RDATE", "EXDATE"} {
		if strings.HasPrefix(text, p+":") {
			prop = p
			break
		}
	}
	for _, c := range classes {
		if strings.Contains(text, c.fragment) {
			return prop + ": " + c.label
		}
	}
	return prop + ": other"
}

type result struct {
	samples, withRecurrence, components int
	passed                              map[string]int
	failures                            map[string]map[string]int
}

var modes = []struct {
	name string
	p    rrule.Parser
}{{"default", rrule.Parser{}}, {"lenient", rrule.Parser{Lenient: true}}}

func check(bodies []string, kinds ...string) result {
	res := result{passed: map[string]int{}, failures: map[string]map[string]int{"default": {}, "lenient": {}}}
	for _, body := range bodies {
		res.samples++
		var recur [][]string
		for _, c := range components(body, kinds...) {
			if hasRecurrence(c) {
				recur = append(recur, c)
			}
		}
		if len(recur) == 0 {
			continue
		}
		res.withRecurrence++
		res.components += len(recur)
		for _, m := range modes {
			ok := true
			for _, c := range recur {
				if _, err := m.p.RRuleSet(strings.Join(c, "")); err != nil {
					ok = false
					res.failures[m.name][class(err)]++
				}
			}
			if ok {
				res.passed[m.name]++
			}
		}
	}
	return res
}

func report(label string, res result) {
	fmt.Printf("%s: samples %d, with recurrence lines %d (components %d)\n", label, res.samples, res.withRecurrence, res.components)
	for _, m := range modes {
		fmt.Printf("  %s: passed %d, failed %d\n", m.name, res.passed[m.name], res.withRecurrence-res.passed[m.name])
		var classes []string
		for c := range res.failures[m.name] {
			classes = append(classes, c)
		}
		sort.Strings(classes)
		for _, c := range classes {
			fmt.Printf("    %d × %s\n", res.failures[m.name][c], c)
		}
	}
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: samples <dir>")
		os.Exit(2)
	}
	files, err := filepath.Glob(filepath.Join(os.Args[1], "*.json"))
	if err != nil {
		panic(err)
	}
	sort.Strings(files)
	var bodies []string
	for i, f := range files {
		b, err := ioutil.ReadFile(f)
		if err != nil {
			panic(err)
		}
		var sf sampleFile
		if err := json.Unmarshal(b, &sf); err != nil {
			panic(fmt.Errorf("file %d: %v", i, err))
		}
		for _, s := range sf.Samples {
			bodies = append(bodies, s.Body)
		}
	}
	fmt.Printf("files: %d\n", len(files))
	report("SC-002 (VTODO, VEVENT)", check(bodies, "VTODO", "VEVENT"))
	report("VTIMEZONE observances (STANDARD, DAYLIGHT)", check(bodies, "STANDARD", "DAYLIGHT"))
}
