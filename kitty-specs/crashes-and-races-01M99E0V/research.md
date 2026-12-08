# Research: Crashes and races

Each entry gives the decision, its rationale and the alternatives considered. The sources are
v1.11.0 (`38c1d9a`, the same library code as dev `main`) and RFC 5545 §3.3.10.

## R-1 Year-0 cause and fix (FR-001, FR-002)

**Finding (confirmed by reading the code, and measured on v1.11.0):**
- `iterInfo.rebuild` runs its year branch (`yearlen`, `firstyday`, the month, day and weekday
  masks, BYWEEKNO and BYEASTER) only when `year != info.lastyear`.
- `newIterator` creates `iterInfo{rrule: r}`, so `lastyear` is 0.
- For year 0 the branch is skipped and every mask stays nil.
  - MONTHLY and WEEKLY index the nil month and weekday masks: `index out of range … with length 0`.
  - YEARLY finds no candidate days in year 0, moves to year 1 and builds the tables there, so it
    skips year 0.
  - DAILY returns 0000-01-01 to 0000-01-03 (measured). Its path happens not to index the empty
    masks for these rows. The tests cover DAILY with BY parts as well, rather than relying on this.
- The month branch compares `month != info.lastmonth`. `lastmonth` starts at 0, which no
  `time.Month` equals, so it always runs on the first call. Only the year branch is affected.
- Years other than 0 cannot hit this: the first call always differs from 0. Years from `NewRRule`
  can be negative or very large, and they are unaffected.

**Decision:** add an unexported `built bool` to `iterInfo`. The year branch runs when
`!info.built || year != info.lastyear`, and `built` is set at the end of `rebuild`.

**Alternatives:**
- Initialise `lastyear` to a sentinel such as `math.MinInt`. Rejected: any int is a legal year for
  `NewRRule`, so a sentinel is only "probably unused".
- Rebuild unconditionally on the first call by restructuring `newIterator`. Rejected: a larger
  change for the same effect.
- teambition/rrule-go#74 (prior art) was checked. Its approach of forcing the first rebuild is
  equivalent. It was not adopted verbatim and is cited only.

**Likelihood:** low in real calendars. But any accepted rule from any user can crash a service, so
it is in scope at P1.

## R-2 The year-0 reference comparison (FR-002)

**Decision:** compare each year-0 rule with the same rule started in a reference year that is a
multiple of 400, then shift the reference results back by that many years.

**Rationale:**
- The proleptic Gregorian calendar repeats exactly every 400 years: 146097 days, which is a whole
  number of weeks. So dates, weekdays, leap years and ISO week numbers in year N are identical to
  those in year N+400k.
- BYEASTER is the one exception. The Easter computus does not repeat on a 400-year cycle, so
  BYEASTER rows are checked against hand-computed expected dates instead.
- The comparison uses UTC, where no zone rules intervene.

**Reference year: 2000.** It is a multiple of 400 and a familiar date, and running from 2000 is
already well covered by the existing tests. (The spec's FR-002 originally said year 400. Kent raised
the 400-year framing on 2026-12-07, so the choice went to him as D6 on the decisions page. He chose year 2000 on 2026-12-07, and the spec records it. The
comparison is a test technique only; the library computes nothing far in the future.)

**Alternatives:** hand-written expected dates for every row. They are kept for the brief's four
rows, but they are error-prone at scale, so they are rejected as the only check.

## R-3 The `RRule.len` write (FR-003)

**Finding:** `RRule.len` is unexported. Its only write is `iterator.ii.rrule.len = iterator.total`
in `rIterator.finish`, and it has no read anywhere in the package (`grep` on v1.11.0). It is a
leftover from the Python original's cached count.

**Decision:** delete the field and the write.

**Alternative:** keep it and guard it with a mutex or an atomic. Rejected: that guards state that
nothing uses.

## R-4 Set iteration sorts copies (FR-004, FR-005)

**Finding:** `Set.Iterator` calls `sort.Sort(timeSlice(set.rdate))` and the same on `set.exdate`.
Those are the set's own backing arrays, so concurrent iterations race, and the getters and
`String()` return the sorted order after any iteration.

**Decision:** copy each slice before sorting, using `append([]time.Time(nil), set.rdate...)`. The
occurrences are unchanged, because the same values are sorted the same way.

**Cost:** one allocation per non-empty list per call to `Iterator`. NFR-002 measures it.

**Alternatives:**
- Keep the lists sorted on insertion. Rejected: that also changes getter order, and it changes it
  before any iteration, contradicting the approved #28 text.
- Sort once and cache, under a mutex. Rejected: new machinery, and the getters would still change.

## R-5 Golden comparison reuses the 09 driver (NFR-001)

**Decision:** the 09 driver is reused unchanged. Its `pcdefault` and `pclenient` builds already use
only the v1.11.0 API, so they build against both v1.11.0 and the candidate. A new comparator in
`docs/repro/10-crashes-and-races/` diffs the two trees row by row across the existing four corpora
and `corpus-year0.json`.

**Set order after iteration:** the driver records `String()` before iterating, so this intended
change cannot appear in its output. The set-order unit tests cover it. The driver is not modified
to show it, because its output must stay comparable with earlier missions' records.

## R-6 Audit of writes during iteration (FR-003, FR-004)

Every function reachable from `RRule.Iterator` and `Set.Iterator` was read on v1.11.0. Writes to
the `RRule` or `Set`, or to slices they own, occur only at the two sites above.
- `r.timeset` is sorted once at construction (`buildRRule`) and is only read during iteration.
- `iterator.timeset` aliases it read-only for frequencies below HOURLY.
- The race detector's four reports on v1.11.0 point only at these two sites.

The concurrency tests confirm the audit by running every iteration method.

## R-7 Go's zero instant as UNTIL or DTSTART: a known limit (post-plan review 1, finding 1)

**Finding (measured on v1.11.0):** in the options, `Until.IsZero()` and `Dtstart.IsZero()` mean
"not set" (`rrule.go` `buildRRule`; `str.go` serialisation; `Set.Recurrence` and `Set.RRule`). The
zero `time.Time` is 0001-01-01T00:00:00Z UTC. So `UNTIL=00010101T000000Z` is ignored, and
`DTSTART:00001231T000000Z` with `FREQ=DAILY;UNTIL=00010101T000000Z` runs on past it.

**Decision:** out of scope, documented in `docs/limitations.md`. This is the documented meaning of
a zero option and affects one instant only. That instant is not a year-0 DTSTART, so it is not
#27. The failure is a missing bound, not a panic or hang. Changing it would alter option semantics,
or thread presence through parse metadata, which the design guardrails rule out for so exotic a
case. The reference comparison excludes UNTIL and DTSTART values at that instant.

**Alternative:** use the parse metadata that records whether UNTIL was present. Rejected for this
patch release: it changes `buildRRule` and `String()` for a single instant.

## R-8 Iterator-local "no previous occurrence" flags (post-plan review 1, finding 2)

**Finding (measured on v1.11.0):** `Set.Iterator` deduplicates with
`if lastdt.IsZero() || !lastdt.Equal(dt)`. `lastdt` starts at the zero time, so an occurrence
exactly at 0001-01-01T00:00:00Z passes even after an equal one. The result: `DTSTART:00001231T000000Z`,
`FREQ=DAILY;COUNT=3` with `RDATE:00010101T000000Z` gives 0001-01-01 twice. `rIterator` guards order
the same way (`!iterator.last.IsZero() && !res.After(iterator.last)`).

**Decision:** replace both sentinels with a `haveLast` boolean local to the iterator. The behaviour
is unchanged for every occurrence that is not at the zero instant, so the golden comparison stays
byte-identical apart from listed rows.
