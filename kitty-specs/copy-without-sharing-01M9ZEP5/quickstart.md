# Quickstart: Copy or revise without sharing state

## Change the start of a copy ("this and following")

```go
r, _ := rrule.StrToRRule("DTSTART:20270104T090000\nRRULE:FREQ=WEEKLY;BYDAY=MO;COUNT=10")
following := r.Clone()
following.DTStart(time.Date(2027, 2, 1, 9, 0, 0, 0, time.Local))
// r is unchanged, and still reads back DTSTART:20270104T090000 (floating).
```

## Change the frequency, keeping how DTSTART was written

```go
opt := r.Clone().OrigOptions
opt.Freq = rrule.DAILY
opt.Byweekday = nil
daily, err := rrule.NewRRule(opt)
// daily.String(): DTSTART:20270104T090000 / RRULE:FREQ=DAILY;COUNT=10
```

## Duplicate a set

```go
s, _ := rrule.StrToRRuleSet("DTSTART:20270104T090000\nRRULE:FREQ=WEEKLY;COUNT=5\nEXDATE;VALUE=DATE:20270111")
dup := s.Clone()
dup.RDate(time.Date(2027, 1, 20, 9, 0, 0, 0, time.Local))
// s, its RRULE and anything else holding that RRULE are unchanged.
```

## Do not

```go
r2, _ := rrule.NewRRule(r.OrigOptions) // shares r's option slices
r2.OrigOptions.Byweekday[0] = rrule.TU  // also changes r
```

## Verify

```bash
go test -run 'Clone|NewRRuleShares' ./...
go test -race -run Clone ./...
go run ./docs/repro/18-copy/main.go     # every mutant must FAIL, the tree must PASS
```

**Correction (2026-12-16, post-merge review).** The mutant runner command above omits its required flag; the runner prints usage without it. Run it as
`go run ./docs/repro/18-copy/main.go -work <scratch dir>` (see `docs/repro/18-copy/README.md`).
