# 18: Copy or revise a rule or set without sharing state

Public issue: [kentonium3/rrule-go#45](https://github.com/kentonium3/rrule-go/issues/45). Outcome
`rrule-go/v1.13.0`, mission M4, outcome O4 (O5 holds throughout). Vehicle: full spec-kitty mission.
Golden baseline: v1.12.2. Additive: every existing method and its output stay byte-identical to
v1.12.2.

## Need

Editing a series ("this and following", a new UNTIL, a moved start) means deriving a rule or set
from an existing one. Every tool available today shares state with the original:

- `RRule.DTStart` and `RRule.Until` change the rule in place.
- `Set.DTStart` and `Set.RRule` can change the DTSTART of an `RRule` that other code, or another
  set, still holds.
- `NewRRule(r.OrigOptions)` builds a new rule whose option slices share storage with `r`.
  `buildRRule` keeps the `ROption` it is given as `OrigOptions` and uses its BY slices directly
  for iteration (`r.bymonth = arg.Bymonth`, and so on). Writing into one of the new rule's slices
  changes the old rule's `String()` and occurrences, and races with an iterator on it. Checked on
  v1.12.2 code on 2026-12-16: setting `BYMONTH[0] = 7` on the copy changed the original from
  `BYMONTH=1,2` to `BYMONTH=7,2`, and its occurrences with it.
- A hand-made copy (copy `OrigOptions` and each slice, then `NewRRule`) works for a rule, but a
  set's RDATE and EXDATE parse forms (floating, DATE, TZID) are private, so a set cannot be copied
  without losing how they read back.

Since v1.12.2, `doc.go` also warns that a setter called while an iterator is in use gives that
iterator unspecified results. python-dateutil provides `rrule.replace(**kwargs)` and copies
`rruleset`s; it is prior art for behaviour, not for names.

## Scope

1. **Copy.** A caller derives an independent copy of an `RRule` and of a `Set`. A set's copy holds
   a copy of its RRULE, not the same rule.
2. **Independence.** Changing the copy (any setter, writing into any exported option slice, or
   adding the copy to a set) never alters the original, another set holding the original, or an
   iterator already running on the original; and the reverse.
3. **Read-back.** The parsed forms of DTSTART, UNTIL, RDATE and EXDATE (floating, DATE, TZID, and
   a resolver-supplied TZID) are kept, so a copy's `String()` reads back as the original's, until
   a value is replaced.
4. **Revision.** A caller can change options on a copy: DTSTART and UNTIL through the existing
   setters, and other options (FREQ, a BY list) by editing the copy's options and building a rule
   from them, keeping DTSTART's and UNTIL's parse forms. The plan decides whether that needs an
   exported option editor or only documentation. The lead's starting preference (2026-12-16) is
   the smallest surface: `Clone` on `RRule` and `Set`, and an editor only if the plan shows a need
   that `Clone` and the setters cannot meet.

Names and signatures are settled in the plan, and the lead signs off on the exported surface
before tasks. Each exported addition needs a plan justification (AGENTS.md rule 3) and makes
v1.13.0 a minor release.

## Constraints

- **No change to existing behaviour.** Existing methods, setters, iteration and `String()` output
  stay byte-identical to v1.12.2; the golden comparator `docs/repro/12-calendar-text-interop`
  passes.
- **Local change.** M1 (#38, cancellation) edits `rrule.go` and `rruleset.go`: it adds an
  `rIterator` field and a private `set.iterator(...)` helper behind `Set.Iterator()`. M3 (#42 to
  #44) is merging first. M4 adds new methods and private helpers only, and does not refactor
  `Set.Iterator` or the setters. Once M3's PR lands, main is merged into this mission's target
  branch before implementation.
- **Go 1.16** remains the minimum. No new dependencies.

## Acceptance

- Red/green tests:
  - writing into every exported option slice of the copy, and calling every setter on it, leaves
    the original's occurrences and `String()` unchanged; and the reverse;
  - a set copy with RDATE and DATE EXDATE stays independent;
  - a copy's `String()` equals the original's for floating, DATE and TZID DTSTART and UNTIL;
  - a copy taken while an iterator runs on the original does not disturb it, under `-race`.
- A differential over random rules and sets: the copy's occurrences and `String()` equal the
  original's, and stay equal to the original's recorded values after the copy is changed. Mutants
  that the differential or the tests must catch include a shallow slice copy and dropped parse
  metadata.
- Golden comparator 12 passes. `go test ./...`, `-race`, `vet`, `gofmt` and Go 1.16.15 pass;
  `FuzzIterate` and `FuzzIterateZoned` run 60 s each.
- A CHANGELOG Unreleased "Added" entry with the public issue link.
- The `docs/features.json` row for copying a rule is updated in the release step; the exact edit
  is recorded in this brief.

## Known limits

- A copy is a snapshot: it does not follow later changes to the original, which is the point.
