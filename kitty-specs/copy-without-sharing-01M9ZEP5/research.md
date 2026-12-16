# Research: Copy or revise without sharing state

All findings checked on 2026-12-16 against `main` at 328f5b3 (library code identical to v1.12.2
plus M2), build Go 1.27.

## R-1 Parse records are immutable after creation

- Decision: a clone shares `ROption.parse` (`*parseMetadata`), `Set.parsedStart` and the
  `*parsedTime` entries of `rdateParsed`/`exdateParsed`.
- Evidence: the only writes to `parsedTime` fields are in `str.go` while building a record
  (`form.tzid = tzid` at line 594, on a local before its address is taken). `ROption.parse` is
  only ever replaced (`civil_time.go` lines 65-76, `setParsedStart`/`setParsedUntil` assign a new
  `&parseMetadata{...}` or nil); its fields are never assigned. `*time.Location` is immutable by
  Go's contract.
- Alternatives: deep-copying the records costs allocations for no independence gain.

## R-2 Where sharing comes from today

- `NewRRule(arg)` → `buildRRule(arg)` sets `r.OrigOptions = arg` and `r.Options = arg` (then edited),
  and uses `arg.Bysetpos`, `Bymonth`, `Byyearday`, `Byeaster`, `Byweekno`, `Byhour`, `Byminute`,
  `Bysecond` (via `uniqueInts`, which returns a new slice only for length ≥ 2) as iteration state.
  So `NewRRule(r.OrigOptions)` shares backing arrays with `r.OrigOptions` and possibly with `r`'s
  iteration state. Probe: `r4, _ := NewRRule(r3.OrigOptions); r4.OrigOptions.Bymonth[0] = 7`
  turned `r3`'s `String()` from `BYMONTH=1,2` into `BYMONTH=7,2` and changed its occurrences.
- No library code writes into a rule's slices in place (grep for indexed assignments and `sort.`
  on rule fields: none). Setters rebuild with `*r = buildRRule(r.OrigOptions)`, which replaces
  slices. So the hazard is a caller's write into an exported slice, or an `append` into shared
  spare capacity.
- `Set.GetRDate`/`GetExDate` return the set's own slices; `Set.RDate`/`ExDate` append to them and
  to the parsed lists. A shallow set copy therefore shares backing arrays, and an `append` on
  either side can overwrite the other's element when capacity is spare (parsed lists are built by
  `append`, so they often have spare capacity).
- M1 (#38) deduplicates the BY lists in `buildRRule` into new slices; whether iteration state
  aliases `OrigOptions` will change. Tests therefore judge independence by public behaviour, and
  the structural guard compares clone with original, never `buildRRule` with its argument.

## R-3 Revision through `NewRRule` keeps parsed forms

- Decision: no option editor (plan D-3).
- Evidence (probe 2026-12-16): for DATE, TZID and floating DTSTART with UNTIL, copying
  `OrigOptions`, setting `Freq = WEEKLY` and `Byweekday = {MO, WE}`, then `NewRRule` gives
  `DTSTART;VALUE=DATE:20270104 / FREQ=WEEKLY;UNTIL=20270201;BYDAY=MO,WE`,
  `DTSTART;TZID=America/New_York:20270104T090000 / ...;UNTIL=20270201T140000Z;...` and
  `DTSTART:20270104T090000 / ...;UNTIL=20270201T090000;...`: each form kept.
- Why: `opt.parse` travels with the `ROption` value; `parsedStart()`/`parsedUntil()` return a
  record only while its location and instant match `Dtstart`/`Until` (`valid`), so changing
  DTSTART or UNTIL drops that record, the same rule the setters apply.
  *Corrected 2026-12-16 (post-plan review, finding 4): the setters drop the written form even
  for an identical value; assigning the same instant and location in the options keeps it. A
  rule built without DTSTART gets the current time from NewRRule, so the recipe sets
  `opt.Dtstart = r.GetDTStart()` first (finding 1).*
- Alternatives: `func (r *RRule) With(func(*ROption)) (*RRule, error)` (dateutil `replace`).
  Rejected: one more export for a three-line idiom; no capability Clone lacks.

## R-4 Clone by struct copy, not by rebuild

- Decision: `c := *r`, then copy each slice.
- Why: `OrigOptions` is exported and assignable without a rebuild, so it can disagree with `r`'s
  iteration state; a rebuild would make the clone iterate differently from `r`. A struct copy is
  also cheaper than `buildRRule`.
- Consequence: a new field added to `RRule` is copied by value automatically; a new reference
  field must be classified. The structural guard enforces that.

## R-5 Concurrency

- Iteration does not modify a rule or set (`doc.go`, v1.12.2), and `Clone` only reads, so cloning
  concurrently with iterators is race-free. Cloning concurrently with a setter on the same value is
  a data race, as any read is; `Clone`'s doc comment says so.
- A running iterator of the original reads only the original, so changes to a clone cannot
  disturb it.

## R-6 Prior art

- python-dateutil `rrule.replace(**kwargs)` builds a new rule from the old constructor arguments
  with some replaced; `rruleset` has no copy method and is copied with `copy.deepcopy`. Our
  `Clone` + `NewRRule(opt)` covers `replace`; `Set.Clone` covers the deep copy.
