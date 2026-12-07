//go:build ignore
// +build ignore

// Extended golden driver for the parser-conformance comparison. It is the
// 05-07 driver (docs/repro/05-07-backlog/golden/main.go) with three additions:
//
//   - a per-row occurrence limit ("limit", default 16, as before);
//   - sets with an "anchor": parsed as written, the unanchored String() is
//     recorded, then evaluation is anchored with Set.DTStart (never time.Now);
//   - the parse calls go through one small file chosen at build time:
//     parse_baseline.go (the v1.10.0 functions), parse_default.go
//     (rrule.Parser{}) or parse_lenient.go (rrule.Parser{Lenient: true}),
//     which also says whether an error wraps ErrNonConformingRule.
//
// New output fields are omitempty, so rows of the existing corpora have the
// 05-07 schema byte for byte. This file carries an ignore constraint and each
// parse_*.go file its own tag (pcbaseline, pcdefault, pclenient), so go build,
// go vet and go test over ./... skip the driver. Build a variant by naming its
// files explicitly from the tree to measure, e.g.
//
//	go build -o driver-default docs/repro/09-parser-conformance/driver/main.go docs/repro/09-parser-conformance/driver/parse_default.go
package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	rrule "github.com/kentonium3/rrule-go"
)

type fixture struct {
	ID              string `json:"id"`
	Source          string `json:"source"`
	Rule            string `json:"rule"`
	Location        string `json:"location,omitempty"`
	Set             bool   `json:"set,omitempty"`
	LocationKind    string `json:"location_kind,omitempty"`
	Offset          int    `json:"offset,omitempty"`
	Action          string `json:"action,omitempty"`
	Start           string `json:"start,omitempty"`
	Rationale       string `json:"rationale,omitempty"`
	ApprovedCurrent string `json:"approved_current_sha256,omitempty"`
	Limit           int    `json:"limit,omitempty"`
	Anchor          string `json:"anchor,omitempty"`
}
type corpus struct {
	Baseline       string          `json:"baseline"`
	BaselineSHA256 string          `json:"baseline_sha256"`
	Provenance     json.RawMessage `json:"provenance"`
	Cases          []fixture       `json:"cases"`
}
type row struct {
	ID          string   `json:"id"`
	String      string   `json:"string"`
	Error       string   `json:"error"`
	Occurrences []string `json:"occurrences"`
	Exhausted   bool     `json:"exhausted"`
	// Added for the parser-conformance comparison; empty for existing corpora.
	Nonconforming bool   `json:"nonconforming,omitempty"`
	Unanchored    string `json:"unanchored_string,omitempty"`
}

func limitOf(c fixture) int {
	if c.Limit > 0 {
		return c.Limit
	}
	return 16
}

func fail(out *row, e error) {
	out.Error = e.Error()
	out.Nonconforming = nonconforming(e)
}

func evaluate(c fixture) (out row) {
	out.ID = c.ID
	out.Occurrences = []string{}
	defer func() {
		if v := recover(); v != nil {
			out.Error = fmt.Sprintf("panic: %v", v)
		}
	}()
	loc := time.UTC
	if c.LocationKind == "fixed" {
		loc = time.FixedZone(c.Location, c.Offset)
	} else if c.LocationKind == "tzif" {
		data := make([]byte, 54)
		copy(data, "TZif")
		binary.BigEndian.PutUint32(data[36:40], 1)
		binary.BigEndian.PutUint32(data[40:44], 4)
		binary.BigEndian.PutUint32(data[44:48], uint32(c.Offset))
		copy(data[50:], "XTZ\x00")
		var e error
		loc, e = time.LoadLocationFromTZData(c.Location, data)
		if e != nil {
			out.Error = e.Error()
			return
		}
	} else if c.Location != "" {
		var e error
		loc, e = time.LoadLocation(c.Location)
		if e != nil {
			out.Error = e.Error()
			return
		}
	}
	if c.Set {
		set, e := parseSet(strings.Split(c.Rule, "\n"), loc)
		if e != nil {
			fail(&out, e)
			return
		}
		if c.Anchor != "" {
			out.Unanchored = set.String()
			// A trailing Z anchors at a UTC instant; otherwise the anchor is
			// a local time in the row's location.
			anchorLoc := loc
			if strings.HasSuffix(c.Anchor, "Z") {
				anchorLoc = time.UTC
			}
			anchor, e := time.ParseInLocation(rrule.LocalDateTimeFormat, strings.TrimSuffix(c.Anchor, "Z"), anchorLoc)
			if e != nil {
				out.Error = e.Error()
				return
			}
			set.DTStart(anchor)
		}
		if c.Action == "set-replace-rule" {
			replacement, e := parseRRule("FREQ=DAILY;COUNT=3")
			if e != nil {
				out.Error = e.Error()
				return
			}
			set.RRule(replacement)
		}
		out.String = set.String()
		next := set.Iterator()
		for i := 0; i < limitOf(c); i++ {
			v, ok := next()
			if !ok {
				out.Exhausted = true
				break
			}
			out.Occurrences = append(out.Occurrences, v.UTC().Format(time.RFC3339))
		}
		return
	}
	o, e := parseOption(c.Rule, loc)
	if e != nil {
		fail(&out, e)
		return
	}
	if c.Action == "options-only" {
		// Records the options parser's result alone, without NewRRule.
		out.String = o.RRuleString()
		return
	}
	if o.Dtstart.IsZero() {
		start := c.Start
		if start == "" {
			start = "20260105T100000"
		}
		o.Dtstart, e = time.ParseInLocation(rrule.LocalDateTimeFormat, start, loc)
		if e != nil {
			out.Error = e.Error()
			return
		}
	}
	if c.Action == "programmatic" {
		o = &rrule.ROption{Freq: o.Freq, Dtstart: o.Dtstart, Until: o.Until, Count: o.Count}
	}
	if c.Action == "copy" || c.Action == "set-after-copy" {
		copied := *o
		o = &copied
	}
	r, e := rrule.NewRRule(*o)
	if e != nil {
		out.Error = e.Error()
		return
	}
	if c.Action == "start-setter" {
		r.DTStart(o.Dtstart)
	}
	if c.Action == "until-setter" {
		r.Until(o.Until)
	}
	out.String = r.String()
	next := r.Iterator()
	if c.Action == "set-after-copy" {
		set := rrule.Set{}
		set.RRule(r)
		out.String, next = set.String(), set.Iterator()
	}
	for i := 0; i < limitOf(c); i++ {
		v, ok := next()
		if !ok {
			out.Exhausted = true
			break
		}
		out.Occurrences = append(out.Occurrences, v.UTC().Format(time.RFC3339))
	}
	return
}
func read(path string, out interface{}) {
	b, e := os.ReadFile(path)
	if e != nil {
		panic(e)
	}
	if e = json.Unmarshal(b, out); e != nil {
		panic(e)
	}
}
func canonical(v interface{}) []byte {
	b, e := json.Marshal(v)
	if e != nil {
		panic(e)
	}
	return b
}
func digest(v interface{}) string { h := sha256.Sum256(canonical(v)); return hex.EncodeToString(h[:]) }
func main() {
	corpusPath := flag.String("corpus", "docs/repro/05-07-backlog/golden/corpus-dst.json", "corpus path")
	outPath := flag.String("out", "", "output JSON path")
	one := flag.Int("one", -1, "internal fixture index")
	basePath := flag.String("baseline", "", "compare baseline JSON")
	currentPath := flag.String("current", "", "compare current JSON")
	flag.Parse()
	var c corpus
	read(*corpusPath, &c)
	if *one >= 0 {
		if e := json.NewEncoder(os.Stdout).Encode(evaluate(c.Cases[*one])); e != nil {
			panic(e)
		}
		return
	}
	if *basePath != "" {
		var base, current []row
		read(*basePath, &base)
		raw, e := os.ReadFile(*basePath)
		if e != nil {
			panic(e)
		}
		hash := sha256.Sum256(raw)
		if hex.EncodeToString(hash[:]) != c.BaselineSHA256 {
			panic("baseline artifact SHA256 mismatch")
		}
		read(*currentPath, &current)
		if len(c.Cases) == 0 || len(base) != len(c.Cases) || len(current) != len(c.Cases) {
			panic("corpus/output size mismatch")
		}
		changes, unexplained := 0, 0
		for i, f := range c.Cases {
			if base[i].ID != f.ID || current[i].ID != f.ID {
				panic("row ID/order mismatch")
			}
			if string(canonical(base[i])) == string(canonical(current[i])) {
				continue
			}
			changes++
			if f.Rationale == "" || f.ApprovedCurrent != digest(current[i]) {
				unexplained++
				fmt.Printf("UNEXPLAINED %s baseline=%s current=%s\n", f.ID, canonical(base[i]), canonical(current[i]))
				continue
			}
			fmt.Printf("CLASSIFIED %s: %s\n  baseline=%s\n  current=%s\n", f.ID, f.Rationale, canonical(base[i]), canonical(current[i]))
		}
		fmt.Printf("rows=%d changed=%d unexplained=%d\n", len(base), changes, unexplained)
		if changes == 0 || unexplained != 0 {
			os.Exit(1)
		}
		return
	}
	executable, e := os.Executable()
	if e != nil {
		panic(e)
	}
	results := make([]row, 0, len(c.Cases))
	for i, f := range c.Cases {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		cmd := exec.CommandContext(ctx, executable, "-corpus", *corpusPath, "-one", fmt.Sprint(i))
		b, err := cmd.Output()
		timeout := ctx.Err() != nil
		cancel()
		var r row
		if timeout {
			r = row{ID: f.ID, Error: "timeout after 2s (bounded pathological fixture)", Occurrences: []string{}}
		} else if err != nil {
			panic(fmt.Sprintf("%s: %s: %s", f.ID, err, b))
		} else if e = json.Unmarshal(b, &r); e != nil {
			panic(e)
		}
		results = append(results, r)
	}
	b, e := json.MarshalIndent(results, "", "  ")
	if e != nil {
		panic(e)
	}
	if *outPath == "" {
		fmt.Println(string(b))
	} else if e = os.WriteFile(*outPath, append(b, '\n'), 0644); e != nil {
		panic(e)
	}
}
