//go:build ignore
// +build ignore

// tzscan checks the condition behind the zone-independent UNTIL stop (research
// R-1 of mission until-every-zone): every offset within 24 hours of UTC, and
// offset changes at least 72 hours apart. It reads each zone file under the
// zoneinfo directory given as the argument, samples 1800 to 2100 every 15
// minutes, and prints the extremes and the verdict.
//
//	go run ./docs/repro/15-until-every-zone/tzscan/main.go /usr/share/zoneinfo
package main

import (
	"fmt"
	"io/fs"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type result struct {
	zone           string
	minOff, maxOff int
	minGap, gapAt  int64 // seconds between offset changes, and where
	maxStep        int
	stepAt         int64
}

func scan(name string, loc *time.Location) result {
	r := result{zone: name, minOff: 1 << 30, maxOff: -1 << 30, minGap: 1 << 62}
	start := time.Date(1800, 1, 1, 0, 0, 0, 0, time.UTC).Unix()
	end := time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC).Unix()
	const step = 900
	_, prev := time.Unix(start, 0).In(loc).Zone()
	var last int64
	haveLast := false // a change was seen; last may be before 1970
	for t := start; t <= end; t += step {
		_, off := time.Unix(t, 0).In(loc).Zone()
		if off < r.minOff {
			r.minOff = off
		}
		if off > r.maxOff {
			r.maxOff = off
		}
		if off == prev {
			continue
		}
		d := off - prev
		if d < 0 {
			d = -d
		}
		if d > r.maxStep {
			r.maxStep, r.stepAt = d, t
		}
		if haveLast && t-last < r.minGap {
			r.minGap, r.gapAt = t-last, t
		}
		last, prev, haveLast = t, off, true
	}
	return r
}

func hms(s int) string {
	sign := "+"
	if s < 0 {
		sign, s = "-", -s
	}
	return fmt.Sprintf("%s%02d:%02d:%02d", sign, s/3600, s/60%60, s%60)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: tzscan ZONEINFO_DIR")
		os.Exit(2)
	}
	root := os.Args[1]
	var names []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if strings.HasPrefix(rel, "posix") || strings.HasPrefix(rel, "right") || strings.Contains(rel, ".") ||
			!strings.Contains(rel, "/") && rel != "UTC" {
			return nil
		}
		names = append(names, rel)
		return nil
	})
	out := make(chan result)
	var wg sync.WaitGroup
	sem := make(chan struct{}, 16)
	for _, n := range names {
		data, err := ioutil.ReadFile(filepath.Join(root, n))
		if err != nil {
			continue
		}
		loc, err := time.LoadLocationFromTZData(n, data)
		if err != nil {
			continue
		}
		wg.Add(1)
		go func(n string, loc *time.Location) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out <- scan(n, loc)
		}(n, loc)
	}
	go func() { wg.Wait(); close(out) }()
	var all []result
	for r := range out {
		all = append(all, r)
	}
	if len(all) == 0 {
		fmt.Fprintln(os.Stderr, "no zones read under", root)
		os.Exit(2)
	}
	if v, err := ioutil.ReadFile(filepath.Join(root, "+VERSION")); err == nil {
		fmt.Println("tzdata version:", strings.TrimSpace(string(v)))
	} else if zi, err := ioutil.ReadFile(filepath.Join(root, "tzdata.zi")); err == nil {
		fmt.Println("tzdata version:", strings.TrimPrefix(strings.SplitN(string(zi), "\n", 2)[0], "# version "))
	}
	fmt.Println("zones scanned:", len(all))
	sort.Slice(all, func(i, j int) bool { return all[i].minOff < all[j].minOff })
	minOff := all[0].minOff
	fmt.Println("min offset:", all[0].zone, hms(minOff))
	sort.Slice(all, func(i, j int) bool { return all[i].maxOff > all[j].maxOff })
	maxOff := all[0].maxOff
	fmt.Println("max offset:", all[0].zone, hms(maxOff))
	sort.Slice(all, func(i, j int) bool { return all[i].maxStep > all[j].maxStep })
	fmt.Println("largest step:", all[0].zone, hms(all[0].maxStep), time.Unix(all[0].stepAt, 0).UTC())
	sort.Slice(all, func(i, j int) bool { return all[i].minGap < all[j].minGap })
	for _, r := range all[:5] {
		fmt.Printf("closest offset changes: %s %ds (%.2f days) near %s\n", r.zone, r.minGap, float64(r.minGap)/86400,
			time.Unix(r.gapAt, 0).UTC())
	}
	if minOff > -86400 && maxOff < 86400 && all[0].minGap >= 72*3600 {
		fmt.Println("CONDITION: HOLDS (offsets within 24h, changes at least 72h apart)")
		return
	}
	fmt.Println("CONDITION: BROKEN")
	os.Exit(1)
}
