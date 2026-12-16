# API contract: Copy or revise without sharing state

Two exported methods, added in v1.13.0. No other exported identifier changes. Signed off by the
rrule-library lead on 2026-12-16, with the structural guard and the mechanical diff check
approved; the guard's failure message names the unclassified field and the file to update. Doc comments revised 2026-12-16 after the post-plan review
(findings 1, 4 and 9), before sign-off.

```go
// Clone returns an independent copy of r. The copy has the same occurrences and String()
// output as r, including how DTSTART and UNTIL were written when r was parsed (floating,
// DATE or TZID); a setter that replaces a value drops its written form, as on r.
//
// Clone shares no mutable state with r. Setters on either, writes into the slices of
// either's OrigOptions or Options, and adding either to a Set leave the other unchanged.
// Clone reads r like an iterator does, so it may run while r is being iterated, but not
// while r is being changed (a setter, or a write into its option slices).
//
// Clone is the safe way to derive a rule from r. A rule built with NewRRule(r.OrigOptions)
// shares r's option slices, so writing into one changes the other. To revise options other
// than DTSTART and UNTIL, edit a clone's OrigOptions and pass them to NewRRule:
//
//	opt := r.Clone().OrigOptions
//	opt.Freq = rrule.WEEKLY
//	weekly, err := rrule.NewRRule(opt)
//
// NewRRule keeps the written form of DTSTART and UNTIL while their values and locations
// are unchanged. If r was built without a DTSTART, set opt.Dtstart = r.GetDTStart() first,
// or NewRRule starts the new rule at the current time.
//
// Clone of a nil *RRule returns nil.
func (r *RRule) Clone() *RRule

// Clone returns an independent copy of set: its DTSTART, a clone of its RRULE (see
// RRule.Clone), and copies of its RDATE and EXDATE lists, keeping how each value was
// written when the set was parsed. The copy has the same occurrences and String() output
// as set. Changing the copy never changes set, set's RRULE or other sets holding that
// RRULE, and changing set never changes the copy or the copy's RRULE. Like RRule.Clone,
// it may run while set is being iterated, but not while set is being changed.
// Clone of a nil *Set returns nil.
func (set *Set) Clone() *Set
```

## doc.go paragraph (added after the setter paragraph)

```
// A rule built with NewRRule from another rule's OrigOptions shares that rule's option
// slices: writing into an element of one changes the other's options and String(), and can
// change its occurrences. Use RRule.Clone or Set.Clone to derive an independent value.
```

## Guarantees

| Guarantee | Requirement |
|-----------|-------------|
| `c.All()` (bounded) and `c.String()` equal the original's at the moment of cloning | FR-001, FR-002 |
| No setter, slice-element write or `append` on one side changes the other's occurrences, `String()`, `OrigOptions`, `Options`, `GetRDate`, `GetExDate` | FR-003 |
| Parsed forms kept until the value is replaced | FR-004 |
| `NewRRule(c.OrigOptions)` after editing keeps parsed forms of unchanged DTSTART/UNTIL | FR-005 |
| Existing behaviour, including `NewRRule(r.OrigOptions)` sharing, unchanged | FR-006 |
| Never iterates; safe alongside iterators of the original | NFR-001, NFR-002 |
