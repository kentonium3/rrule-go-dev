# Research: start queries near their window

Mission `between-near-window-01MA5EM3`, kentonium3/rrule-go#41. Written 2026-12-18 by the lead
(Claude Opus 5.5) from two research rounds. A Claude Opus 5.5 research agent measured and
prototyped. Codex reviewed the first round adversarially: NO-GO on a fixed 3-day margin, GO for a
mission with corrected eligibility. The second round fixed that counterexample, found and fixed a
second one in Sets, and closed the coverage gaps Codex listed. The prototypes and harnesses were
research code kept outside the repository. The mission re-implements and re-tests them.

## Decisions

### R-1 Positioning rule
- **Decision:** position the iterator at the last INTERVAL-aligned period whose civil start is at
  or before `x − max(0, −minOffset(W))`, under conditions E1 to E6 below. Otherwise use the full
  walk.
- **Rationale:** the margin is exact for any location whose zone segments Go can list, and uses no
  tzdata assumption. It closes Codex's −120 h counterexample by construction.
- **Alternatives considered:**
  - A fixed 3-day margin: wrong for large fixed offsets.
  - Assuming the library's 24 h zone contract: false for `FixedZone` and custom TZif data.
  - Sampling offsets: can miss short segments.

### R-2 Sets: condition S1
- **Decision (current, from R-8):** a Set positions its rule only when no RDATE at or after x has a
  `Location()` other than the rule's (pointer comparison). Otherwise the Set uses the full walk.
  This is a scan of the RDATE list, with no probes. The earlier probe-based form of S1 (this
  section's first draft, R-6 and R-7) is superseded.
- **Rationale:** a tie between an RDATE and a rule occurrence in different locations returns
  whichever came last, and that depends on history before x. Parsed `RDATE;TZID=` values have their
  own `*Location`, so this case is realistic, not exotic.

### R-3 Go versions
- **Decision:** from Go 1.19, `Time.ZoneBounds` lists a zone's segments. Before Go 1.19, only
  `time.UTC` rules are positioned (a build-tag split of one function). The module minimum stays at
  Go 1.16.
- **Rationale:** there is no public way to list zone transitions before 1.19. Results are identical
  on every version; old toolchains just get no speedup for zoned rules.

### R-4 Out of scope
- EXRULE stays parsed and not evaluated.
- `Iterator`, `IteratorContext`, `All`, `Count` and `Before` are unchanged.
- Separate issue: BYEASTER panics for DTSTART years −4 and earlier (#61), unrelated to this change.
  The research corpus left BYEASTER out for years below 1.

### R-6 Post-plan review round 1 dispositions (Codex, 2026-12-18)
- **Zero segment end (major), accepted.** `Time.ZoneBounds` reports a segment with no end as a zero
  `Time`. A finite transition at 0001-01-01T00:00:00Z also has a zero end. Rule for E4: a zero end
  means "no end" only when the scan position is at or after Go's zero instant. Before that instant,
  it is ambiguous and the query falls back to the full walk. Deterministic regression: a custom TZif
  location with offset 0 before 0001-01-01Z and −120 h after, DAILY from 0000-01-01, UNTIL
  0001-02-01Z, x = 0001-01-20Z.
- **S1 cost (major), accepted; its probe design is superseded by R-8.** A Set first establishes the rule's eligibility at x. S1 then probes
  only through the positioned path: an RDATE that would need a full-walk probe (not eligible at that
  RDATE) makes the Set fall back without probing. So the tie check never walks from DTSTART, and a
  fallback costs what v1.13.0 costs plus O(number of RDATEs) checks. Deterministic regression and a
  fallback-cost benchmark: DAILY UTC COUNT=10000 with 8 later RDATEs in another location,
  `Set.After` before DTSTART.
- **FR-001 and FR-004 wording (minor), accepted.** Generation cost and offset-discovery cost are
  stated separately. FR-004 now refers to E1 to E6 instead of an elapsed-time condition.
- **Evidence fixtures (minor), accepted.** Deterministic coverage is extended to:
  - a finite transition at Go's zero instant, transitions exactly at W's endpoints, a first-zone or
    LMT lookup, and the segment-cap fallback;
  - large sub-daily INTERVALs near MAXYEAR, with off-list clocks and exhaustion before a matching
    clock;
  - both `inc` modes with a fractional-second x, for all eight public methods;
  - S1 fallback cost, DATE EXDATE ties, and pre-x duplicate history.

  The differential test compares all eight public methods, `Set.After` and `Set.Contains`
  included. CI uses a fixed case count, sequential and reproducible. Timed exploration stays a
  separate, recorded run.
- **Prototype baseline (minor), accepted.** The prototype was built before #60 and lacks the
  fold-writer change in `rruleset.go`. WP01 re-implements the seam on current source, copying no
  prototype file whole, and comparator 12 is rerun.
- **Confirmed sound by the review:** W covers every candidate source; pending instants keep their
  offset bound; first-zone and LMT lookup; S1 for DATE EXDATE, EXDATE pointer state and pre-x
  de-duplication; no MAXYEAR or `attempts` counterexample; fractional-second x.

### R-7 Post-plan review round 2 (Codex, 2026-12-18): S1 probes are work-bounded (superseded by R-8)
- **Finding (major), accepted.** An eligible positioned `Contains` probe can still scan far past
  its RDATE on a sparse or never-matching rule. Codex's example is DAILY `BYMONTH=2;BYMONTHDAY=30`
  with UNTIL 9999-12-31, where each probe scans about 7,998 years.
- **Decision.** Each S1 probe runs a positioned iterator over a private copy of the rule whose UNTIL
  is clamped to the RDATE's instant (min of the rule's UNTIL and the RDATE), with `untilKey`
  recomputed as `buildRRule` does.
  - UNTIL is inclusive, so an occurrence at the RDATE is still emitted.
  - `prepare` checks `pastUntil` at the start of every period, so the probe ends within the period
    after the RDATE, whatever the rule's density.
  - Each probe's generation work is therefore bounded by the margin plus about one period, as in
    FR-001.
- **Bounds.** At most 8 probes, and an RDATE not eligible for a positioned probe means fallback
  without probing. So S1 costs at most 8 bounded probes, and a fallback costs v1.13.0's full walk
  plus at most those 8 bounded probes.
- **Guard.** If WP01's sparse-rule regression shows the clamped probe is not bounded, WP01 switches
  to the conservative rule instead: any RDATE at or after x in a location other than the rule's
  means fallback, with no probes. This is recorded as a lead ruling in the WP review.
- **Evidence.** A deterministic regression and a cost benchmark with Codex's sparse rule, x
  2001-01-01 and eight 2002 RDATEs in another location: results equal the full walk's, and the time
  is at most v1.13.0's plus 10%.

### R-8 Post-plan review round 3 (Codex, 2026-12-18): S1 without probes
- **Findings (two majors), accepted.**
  - **A missed tie.** The UNTIL-clamped probe can suppress a real occurrence. `pastUntil` relies on
    the library's tzdata frontier assumption, which is narrower than E4. Codex's case is a custom
    zone jumping to +120 h, where `frontier` exhausts the clamped copy early.
  - **Unbounded work.** Sub-daily `attempts` loops search far ahead without consulting UNTIL. For
    SECONDLY with INTERVAL=86401, that is 86,034 attempts, reaching 2236.
- **Decision (supersedes R-7's probe).** S1 is decided without probing. A Set positions its rule
  only when no RDATE at or after x has a `Location()` different from the rule's (pointer
  comparison). Otherwise the query uses the full walk.
  - The check is a linear scan of the sorted RDATE list from x, with no iterator, so a fallback costs
    v1.13.0's full walk plus O(number of RDATEs) comparisons.
  - With S1, every tie at or after x is between values in the same location, so the merge order
    can't change any returned value or DATE EXDATE outcome (the Sets argument above).
- **Cost of the conservative rule.** The parser loads each TZID separately, so a parsed set with a
  future `RDATE;TZID=` in the rule's own zone also falls back. Such sets keep v1.13.0 speed. This
  is a known limit for `docs/limitations.md`. Sharing one `*Location` per TZID within a parse
  would lift it, but would change returned `Location()` pointers, so it is a separate, follow-up
  question, not this mission.
- **Evidence.**
  - Deterministic regressions: the Set tie case, Codex's sparse-rule case, and a parsed set with a
    future `RDATE;TZID=` in the rule's zone (falls back, with results equal to the full walk).
  - The fallback-cost benchmark: at most v1.13.0 plus 10%.

### R-5 NFR-002 toolchain (lead ruling 2026-12-18)
- **Decision:** NFR-002 is measured with the current stable Go toolchain, which the module's CI
  uses as `stable` (Go 1.27.3 on 2026-12-18).
- **Rationale:** on Go 1.25 one benchmark, `Iterator/simple_yearly`, whose code path is unchanged,
  shows +15%. A build that only adds the new functions as unused code already shows +8.5%, and on Go
  1.27.3 the result equals base. That is binary layout, not work, as with the PERIOD mission's
  layout noise. The Go 1.25 placement effect is recorded in the WP review.

## Definitions

- **Civil seconds.** For a civil date-time `c` (year, month, day, clock), `⟦c⟧` is the Unix second of
  the same digits read as UTC.
- **Period grid.** This is what `advance()` does for each FREQ, starting from DTSTART's civil fields `A`
  (`r.anchor`). Period k ≥ 1 starts at:
  - YEARLY: year `A.year + k·I`
  - MONTHLY: month `A.month + k·I`
  - WEEKLY: `weekStart(A, WKST) + 7·I·k`
  - DAILY: date `A.date + k·I`
  - HOURLY, MINUTELY, SECONDLY: `⟦A⟧ + k·I·unit`, keeping DTSTART's lower clock fields

  `S_k` is the period's unfiltered civil start in civil seconds, as `periodStart()` computes it.
  Period 0 is DTSTART's period.
- **Candidate.** A value a period passes to `offer`: either `civilCandidate(p, clock)`, or a released
  pending instant.
- **Query instant x.** `after` for `Between`. `dt` for `After`, `AfterN` and `Contains`. These four read
  only values at or after x.
- **Offset range W.** `W = [⟦Jan 1 of A.year⟧ − 2 days, x + 2 days]`, in Unix seconds.
  `minOffset(W)` is the smallest UTC offset (east-positive, as `Time.Zone` returns it) that the
  location has at any instant in W.

## Eligibility and margin rule

`RRule` `Between`, `After`, `AfterN` and `Contains` position the iterator when **all** of these hold.
Otherwise they walk from DTSTART, as today.

| # | Condition | How the code checks it | Cost |
|---|---|---|---|
| E1 | No COUNT (`r.count == 0`) | field read | O(1) |
| E2 | The rule is not empty (BYSECOND=60 only) | `r.empty` is handled before positioning: `emptyNext` in both paths | O(1) |
| E3 | `dtstart.Before(x)` | compare | O(1) |
| E4 | `minOffset(W)` is known | `offsetFloor(loc, W)`: `time.UTC` gives 0. Otherwise, from Go 1.19, walk the zone segments with `Time.ZoneBounds()`, starting at `W.lo`, taking `Zone()` of each segment, until a segment ends after `W.hi` or never ends. Before Go 1.19 (build tag), only `time.UTC` qualifies. It gives up after 16,384 segments, or when a segment does not end after it starts. | one call for UTC and fixed zones; about 2 calls per year of distance for zones with DST |
| E5 | target `T = x − max(0, −minOffset(W))` is in year ≤ 9999 | `time.Unix(T).UTC().Year()` | O(1) |
| E6 | The grid has a period k ≥ 1 with `S_k ≤ T` | closed-form k per FREQ, rounded down to a multiple of INTERVAL, with overflow-safe int64 arithmetic (WEEKLY checks `I ≤ days/7` before multiplying) | O(1) |

When all six hold, the iterator's cursor (year, month, day, clock, weekday) is set to period k, the
largest grid period with `S_k ≤ T`. Only then are the year tables built (`rebuild`) and the sub-daily
timeset filled. A timeset clock outside BYHOUR, BYMINUTE or BYSECOND gives an empty timeset, as
`initIterator` already does for DTSTART.

So the **margin is `max(0, −minOffset(W))`**. It is 0 for UTC and for zones east of UTC, 5 h for New
York, and 120 h for the counterexample. Because W is anchored at `x`, the minimum covers the offsets
around x as well as those near DTSTART. **No tzdata assumption is used.** The proof below does not rely
on the 24 h and 72 h bounds that `frontier()` and `pastUntil()` assume, so it holds for any location,
custom TZif data included, whose segments `ZoneBounds` reports.

`Set` `Between`, `After`, `AfterN` and `Contains` use the positioned rule iterator when the rule is
eligible **and** condition S1 (R-2) holds.

## Proof

### Lemma 1. Every candidate's instant is its civil time minus a sampled offset

Each candidate of a period whose civil days are D has one of these instants:

1. `r.dtstart`. This happens only when the candidate's civil fields equal `A`, so only in period 0.
2. `nominal − o`, where `nominal = ⟦date⟧ + clock` and `o ∈ {p.before, p.after}`. Here `p` is that
   day's `newCivilDay` profile, which reads offsets with `Time.Zone` at instants in
   `[⟦midnight⟧ − 1 day, ⟦midnight⟧ + 2 days]`. This covers nominal, folded (`first` or `second`) and
   gap-shifted (`first`, shifted) results of `resolve`.

Shifted instants go through `pending` and are emitted unchanged. In BYSETPOS rank segments the
`next` profile is the following civil day of the same period, so the same holds.

**Bound.** Take a candidate of a period j < k other than `dtstart`. Its civil time `c` is less than
`S_k`, because periods occupy disjoint, increasing civil ranges and a sub-daily period of I units ends
at or before the next grid point. Its sampled offsets come from instants in W. The lower end holds
because a period-0 day set starts on Jan 1 of A.year at the earliest. The upper end holds because
`S_k ≤ T ≤ x`. So its instant is at most `S_k − 1 − minOffset(W)`.

### Lemma 2. Everything else an iterator carries depends only on its cursor

The fields of `rIterator` fall into these groups:

- **Derived from the cursor:** `ii`, since `rebuild(year, month)` is a pure function of year and month
  (`wnomask` reads year − 1 directly; `eastermask` and `nwdaymask` are rebuilt), and the sub-daily
  timeset.
- **Rebuilt each period:** `filtered`, written by `prepare` before `advance` reads it, and
  `expanding`, `dayPos`, `clockPos`.
- **Caches keyed by date:** `profile`, `boundDay`, `boundAt`.
- **Scratch:** `window`, `later`, `segments`.
- **Carried across periods:** `count`, `pending`, `last`/`haveLast` and `finished`.
- **Unused here:** `total` is only written, and `ended`, `nested`, `sig` are context-only. The
  positioned path uses none of them.

The UNTIL bound (`pastUntil`) and the exhaust checks (MAXYEAR, INTERVAL overflow, the
24/1,440/86,400 `attempts` limits) are functions of the cursor.

### Lemma 3. From period k, both iterators visit the same periods

The full walk visits grid points, skipping only:

- grid points on a day the BY filters exclude (the `filtered` jump moves to the last grid point of the
  same day, in multiples of I);
- sub-daily grid points whose clock is not in the BY lists (the `attempts` loop).

Such skipped grid points produce no candidates. The positioned iterator starts at grid point k:

- If the full walk visits k, both iterators are in the same state, apart from the carried fields.
- If the full walk skips k, the positioned iterator's period k is empty: either its day is filtered,
  or its timeset is empty because the clock is not in the BY lists.

From k, the positioned iterator's next `advance` reaches the same grid point the full walk reaches
next. A filtered jump goes to the same last grid point of that day. The `attempts` search runs over
the same INTERVAL residue orbit, so it exhausts in one iterator exactly when it exhausts in the
other.

The full walk can also stop before reaching k. With E1, E5 and E6 the stops are:

- **MAXYEAR or overflow exhaust:** impossible, because grid point k is at or before year 9999 and the
  checks only test reachability of the next grid point.
- **`finished` at UNTIL:** see the theorem, case (d).
- **`pastUntil` at a period j < k:** this means `frontier_j > UNTIL`, that is
  `S_j − O_j > UNTIL` with `O_j` an offset sampled in W, so `O_j ≥ minOffset(W)`. Then
  `UNTIL < S_k − minOffset(W) ≤ x`, so neither iterator yields a value at or after x.

### Theorem (RRule)

Under E1–E6, the positioned iterator and `r.Iterator()` yield the same values at or after x, in the
same order. They are the same `time.Time` values with the same `Location()`. Each ends with no further
values at or after x exactly when the other does.

**Proof.** By Lemmas 2 and 3, from period k both iterators make the same sequence of `offer` calls
and the same `advance` and `frontier` releases. The only difference is the carried state the full
walk brings into period k. Call it Δ: extra `pending` items, a `last`, and possibly `finished`. By
Lemma 1 every item of Δ is an instant before x: each is a candidate of a period j < k. Here is how
`emit(v)` decides, for v ≥ x:

- **(a) DTSTART filter:** the same test in both iterators.
- **(b) `last`:** in both iterators `last` is the largest value emitted so far, because `emit`
  requires `v > last`. If either iterator has already emitted a value at or after x, then by
  induction both have, and `last` is the same. Otherwise both `last` values are before x, so neither
  drops v.
- **(c) `pending`:**
  - `release(limit)` emits pending items in increasing order. The extra items of Δ are before x, so
    they are emitted ahead of any pending item at or after x, and they don't change which
    at-or-after-x items a given `limit` releases.
  - Absorbing an equal nominal value: when the nominal value is at or after x, `pending[0]` is at or
    after it after the `release`, so it is never a Δ item.
  - Inserting a duplicate shifted item: a Δ item can only equal an instant before x.
- **(d) UNTIL `finish`:**
  - If the full walk finished in period j < k at some c > UNTIL, then c < x, so UNTIL < x and
    neither iterator emits a value at or after x.
  - If one iterator finishes on a v > UNTIL that the other dropped as `v ≤ last`, the other can later
    emit only values above its `last`, which is at least v and so above UNTIL. Those calls end its
    iteration too.
- **(e) `exhaust`:** it drains `pending` through `emit`, so (b)–(d) apply.

Since the offer and release sequence is the same and each at-or-after-x decision is the same, the
emitted values at or after x are the same. Pauses (`expanding`) and the reads from `remain` don't
change the order of calls (see the `expand` comment). Values come from the same function calls, so
their `Location()` and internal representation are the same. ∎

**Corollary.** `Between(x, b, inc)`, `After(x, inc)`, `AfterN(x, n, inc)` and `Contains(x)` read only
values at or after x, plus the end of the iterator. So they return the full walk's results.

### Sets: the tie hazard and condition S1

`Set.iterator` merges the RDATE list and the rule iterator. It sorts `rlist` after each step with
`sort.Sort` (an insertion sort for two items, which keeps the existing order when values are equal),
removes repeats with `last.dt.Equal`, and applies EXDATE (by instant) and DATE EXDATE (by civil date in
the value's own location).

- **Values at or after x.** The positioned rule stream equals the full stream there. Both streams are
  increasing, so the merge handles every value at or after x in the same order. The EXDATE pointer
  `exlist` only moves forward to the current value, so its position at a value v ≥ x doesn't depend on
  values before x.
- **The hazard.** When an RDATE and a rule occurrence are the same instant v, the merge returns the
  source it took a value from last, flipping at each earlier tie. That can be a rule value before x,
  which the positioned stream lacks.
  - It matters only when the two values differ in `Location()` (pointer comparison). Then the returned
    value differs, and with DATE EXDATEs whether it is excluded can differ too.
  - Counterexample (`TestNearSetTieAcrossLocations`): MONTHLY BYMONTHDAY=15 in New York from 2020,
    RDATE 2026-06-15T13:00Z, x = 2026-06-14. The full walk returns 09:00 EDT. The first prototype
    returned 13:00 UTC.
- **S1 (as decided in R-8).** No RDATE ≥ x has a `Location()` different from the rule's. The code
  checks this with a scan of the sorted RDATE list from x, and falls back to the full walk when one
  differs. (An earlier draft probed each such RDATE with a positioned `Contains`; R-8 replaced
  that.)
  - With S1, every tie at or after x is between values in the same location, so either order gives
    the same value and the same DATE EXDATE outcome.
  - S1 is needed in practice, not just in principle: the parser loads each TZID separately. An
    `RDATE;TZID=America/New_York` in a New York set therefore has a different `*Location` from the
    rule, and tying with it would change the returned pointer.
- RDATE PERIOD metadata and DATE forms affect only output text and DATE matching, never generation,
  so they need no condition. Repeated RDATE values come from the same sorted copy in both paths.

### How each case is detected cheaply (summary)

- **COUNT:** field read.
- **Query before DTSTART:** compare.
- **Location bound:** pointer check for UTC; one `ZoneBounds` call for a fixed zone, which reports a
  segment with no end; about 2 calls per year for tzdata zones; capped.
- **Pre-1.19 Go:** build tag, UTC only.
- **Year 9999:** compare.
- **INTERVAL overflow:** division before multiplication.
- **Set tie:** a linear scan of RDATEs from x, comparing `Location()` pointers (R-8).

### Why only UTC rules are positioned before Go 1.19

`offsetFloor` needs every offset a location has over W. Before Go 1.19 the `time` package has no
public way to list a location's transitions: `Time.ZoneBounds` arrived in 1.19, and the zone table
is unexported. The alternatives are all worse:

- Sampling `Zone()` at intervals can miss a short segment (Apia skipped a whole day; some tzdata
  segments last hours), and a missed lower offset breaks Lemma 1's bound. That is exactly the class
  of bug Codex found.
- Assuming the tzdata contract (within 24 h of UTC) is false for `FixedZone` and custom TZif data,
  which is the counterexample.
- Parsing TZif ourselves means new machinery and a second source of truth.

So before 1.19 the code positions only when the location is `time.UTC` (minOffset 0, exact). Every
other rule walks from DTSTART as in v1.13.0: same results, no speed-up. Go 1.16 to 1.18 users keep
correct behaviour, and the module's minimum stays at Go 1.16. This is a build-tag split of one
function, with no change to results on either side.


## Tests

### Deterministic regressions 

| Test | First prototype | Second prototype |
|---|---|---|
| `TestNearFixedZoneMinus120h` (Codex's counterexample) | FAIL | PASS |
| `TestNearSetTieAcrossLocations` | FAIL | PASS |

### Differential generator 

Each case builds a random rule (all FREQs, INTERVAL 1 to large, all BY* parts, WKST, and UNTIL, COUNT or neither;
COUNT rules are included to check that they fall back to the full walk),
then compares `Between`, `After`, `AfterN` and `Contains` on the positioned iterator with the same
helpers run over `r.Iterator()`. Values must match by instant, by `Location()` pointer and by
zone name and offset. Sets are compared through `iteratorAt(nil, &x)` against `iterator(nil)`.

Coverage added for this round:

- Fixed zones with a random offset up to ±200 h (one case in five), so |offset| > 24 h is common.
- DTSTART years −4713, −400, −101, −4, −1, 0, 1, 1600, 1899, 1970, 1993, 1999, 2000, 2004, 2011,
  2019 to 2030, 2096, 2100, 2104 and 9980. BYEASTER is left out for years below 1 (#61).
- Apia (2011-12-30 skipped) and Kwajalein (1993-08-21 skipped), with spans starting before the
  event and query instants within 2 days of it, sub-daily FREQs included.
- Rules and sets parsed from text (`Parser{Lenient: true}`), including a DTSTART in a DST gap,
  `RDATE;TZID=`, `RDATE` in UTC equal to an occurrence (a tie), `RDATE;VALUE=DATE`,
  `RDATE;VALUE=PERIOD`, `EXDATE;VALUE=DATE`, `EXDATE` in UTC and in the TZID.
- Code-built sets with RDATEs equal to rule occurrences in other locations, and query instants
  placed up to 3 days before such a tie.
- Query instants within 2 days of a transition and within 4 days of UNTIL.

**10-minute run** (seed 2027, Go 1.25, 602 s):

| Measure | Count |
|---|---|
| Rules | 134,628 (0 rejected) |
| Of which parsed from text | 26,207 (0 parse errors) |
| Sets | 45,156 |
| Queries | 1,077,024 |
| Values compared | 42,560,178 |
| **Mismatches** | **0** |
| Positioned: fixed zone with \|offset\| > 24 h | 138,038 |
| Positioned: negative DTSTART year | 125,004 |
| Positioned: parsed text | 140,338 |
| Positioned: parsed gap DTSTART | 18,764 |
| Positioned: x within 2 days of the Apia or Kwajalein skip | 75,111 |
| Set positioned | 212,892 |
| Set fallback (an RDATE at or after x in another location ties with the rule) | 42,520 |
| Tie RDATEs generated (code / text) | 23,677 / 5,877 |
| x within 2 days of a transition / within 4 days of UNTIL | 126,721 / 302,612 |

The watchdog flagged 48 cases over 10 s. All were reference walks (`r.Iterator()` from DTSTART)
of sub-daily rules whose BY lists match rarely, across long spans; the positioned side of those
cases was fast. That is the cost #41 removes, not a defect.

Short runs also passed: 10 s (22,080 queries, 869,717 values). The full package suite, including a 20 s differential, passes under `-race` (238 s). `gofmt` and `go vet` are clean. Go 1.16.15 builds and vets the package; its test suite has not been run (awaiting approval).

### Mutations (15 s each, latest prototype)

| # | Mutation | Mismatches | Regression test |
|---|---|---|---|
| M1 | Old fixed 3-day margin | 174 | `FixedZoneMinus120h` fails |
| M2 | Margin 0 | 909 | `FixedZoneMinus120h` fails |
| M3 | Offset read only at x | 15 | |
| M4 | DAILY k not rounded to INTERVAL | 1,252 | |
| M5 | COUNT rules positioned | 1,856 | |
| M6 | WEEKLY cursor weekday not set to WKST | 1,500 | |
| M7 | `dtstart.Before(x)` check dropped | 0 | expected: E6 (k ≥ 1) already implies it |
| M8 | Set tie check removed | 286 | `SetTieAcrossLocations` fails |
| M9 | Set tie check by location only (no occurrence test) | 0 | expected: stricter, only gives up speed |
| M10 | Set tie check by occurrence only (ignores location) | 0 | expected: stricter, only gives up speed |

M7, M9 and M10 are equivalent or stricter variants, so zero mismatches is the correct result. Every
weakening mutation is caught. In WP01, keep E3 as a cheap early exit and document that it is
implied.


## Benchmarks (the second prototype against base, Go 1.25.14, interleaved runs)

### NFR-001 (n=6, 20-year distance)

| Shape | UTC | New York | Target | Met |
|---|---|---|---|---|
| DAILY Between | 179x | 86x | ≥ 50x | yes |
| HOURLY Between | 203x | 125x | ≥ 50x | yes |
| DAILY Set Between | 173x | 89x | ≥ 20x | yes |
| HOURLY Set Between | 212x | 133x | ≥ 20x | yes |
| DAILY After | 2,510x | 488x | ≥ 100x | yes |

MINUTELY After at 20 years goes from 1.16 s to 0.4 µs. Every 20-year shape speeds up. MONTHLY and
YEARLY AfterN10 at 1 year also speed up (about 2x), except YEARLY (below).

### NFR-002 (every existing benchmark, n=10)

- Allocations: **no increase anywhere.** Five benchmarks allocate less (`Queries/rule/After`,
  `Contains`, `AfterN50`, `AfterChain50` halve; `Cancellation/far-between-dense/between` goes from
  21,206 to 36 allocs and from 6.6 ms to 10 µs).
- Time: geomean −6.0%. Nineteen benchmarks are slower by 1.4% to 7.5% (largest:
  `UntilZoned/minutely/far` +7.5%, `AllLen10000` +4.3%), all under the 10% limit.
- **One benchmark is over 10%: `Iterator/simple_yearly`, +15%.** It calls `r.Iterator()`, whose code
  path the prototype does not change. Checks:
  - A build with `initIterator` restored byte-for-byte to base: still +13%.
  - A build that is **base plus the new functions as unused code**: +8.5%.
  - The same three builds on Go 1.27.3: the second prototype equals base (172.7 µs and 172.5 µs, p=0.53).

  So this is code placement in the Go 1.25 binary, not work the change adds.

### YEARLY AfterN10 at 1 year

The first prototype rebuilt the year tables twice (+13–17%). The second prototype builds them once.

- Go 1.25: +13% UTC, +10% New York. the unused-code build shows +4–5% on
  the same build.
- Go 1.27.3: the second prototype equals base (−1.8% geomean, p=0.19 and p=0.48).

The remaining Go 1.25 delta is placement, like `Iterator/simple_yearly`. The mission should measure
NFR-002 on the toolchain the module's CI uses and record the placement effect where it shows.
