# Research: Next N, count and membership

## R-1 What "one walk" means

- **Decision**: each method runs the type's existing `Iterator()` once from DTSTART and stops as
  soon as it has its answer: `AfterN` after its n-th result, `Contains` at the first occurrence
  at or after the time, `Count` at the end.
- **Rationale**: `After` already walks from DTSTART. Skipping ahead to the period that holds the
  time would need a seek in `rIterator`, which M1 also edits (C-001); the gain is for queries far
  from DTSTART, which #42 and #44 do not ask about.
- **Alternatives considered**: a seek on the rule iterator (deferred: shared code, a separate
  design); caching (milestone 2.0.0, "Result caching").

## R-2 When a schedule is provably finite

- **Decision**: a rule is finite when the state its iterator reads is bounded:
  `r.count > 0 || r.until != r.dtstart.Add(time.Duration(1<<63-1))`. A set is finite when it has no
  RRULE or its RRULE is finite. Both are checked before any iterator is built.
- **Rationale**: `buildRRule` clamps a negative COUNT to 0 and, with no UNTIL, sets `until` to
  DTSTART + `1<<63-1` ns (about 292 years). DTSTART is truncated to whole seconds, so that default
  carries a 0.854775807 s fraction, while an explicit UNTIL is truncated to whole seconds: the two
  never coincide. Every setter (`Until`, `DTStart`) rebuilds the rule, so the private fields are
  always the iterator's authority. COUNT bounds the occurrences directly; UNTIL bounds them because,
  since M2, iteration ends once no later period can reach UNTIL, in every time zone.
- **Post-plan review (2026-12-16)**: the first draft read `OrigOptions.Count` and
  `OrigOptions.Until`. Those are exported and can be assigned without rebuilding, which changes
  nothing the iterator does, so `Count` could have walked an unbounded rule after
  `r.OrigOptions.Count = 1`. Reading the private fields removes that case without adding a field.
- **Alternatives considered**: counting to the default horizon (the walk #43 avoids); a new
  "bounded" field set by `buildRRule` (adds state to a struct M1 also edits; the derivation above
  needs none); treating the leap-second-only `empty` rule as finite regardless (depends on a parse
  detail; with neither bound it is refused like any other unbounded rule).

## R-3 The zero-time pitfall of `After(t, true).Equal(t)`

- **Finding**: `After` returns `time.Time{}` both for "no occurrence" and for a real occurrence at
  0001-01-01T00:00:00Z. So for t = the zero time and a schedule with nothing at or after it, the
  composition says "member". `buildRRule` replaces a zero DTSTART with now, so a rule cannot start
  at the zero time, but a `Set` can hold it as an RDATE (`Set.Iterator` tracks `haveLast` for this
  reason).
- **Decision**: `contains` returns false when the iterator ends; it never uses the zero time as a
  sentinel. The differential compares with the iterator composition and tests the zero-time case
  directly.

## R-4 Set semantics come from `Set.Iterator`

- **Decision**: `Set.AfterN`, `Count` and `Contains` consume `Set.Iterator()`, unchanged. A DATE
  EXDATE matches each occurrence by its civil date in the location it is given in: a rule
  occurrence in DTSTART's location, an RDATE in its own. So the same instant can be removed as a
  rule occurrence and kept as an RDATE written on another date; the methods inherit exactly that.
- **Rationale**: it already merges RDATEs with the rule, yields each instant once, removes
  DATE-TIME EXDATEs by instant (an EXDATE beats an RDATE on the same instant) and DATE EXDATEs by
  civil date (decision D25 (b), v1.12.0), and applies the DST-gap interpretation through the rule
  iterator (v1.10.0). Reusing it makes each answer equal `All()`'s by construction.

## R-5 `Count`'s range

- **Finding**: `Count` returns `int`. On a 32-bit platform a finite rule with more than 2³¹−1
  occurrences (SECONDLY for about 68 years) would overflow; walking that many takes hours.
- **Decision**: a known limit, stated in the brief, not guarded (guardrail 5). On 64-bit
  platforms no reachable schedule overflows.

## R-6 The feature matrix

- **Finding**: `docs/features.json` describes released rrule-go (`"rrulego": "rrule-go v1.12.2"`),
  its status values are `yes`, `partial`, `no` and `na`, and a row that is not a gap must not
  name a milestone. `docs/runbooks/changelog-flow.md` updates rows "before tagging", with the
  version and check date.
- **Decision**: the generator has no "added, unreleased" state, so the rows stay as they are in
  this mission; changing them now would claim v1.12.2 has the methods. The brief records the
  exact row changes for the release step (status `yes`, notes `AfterN(dt, n, inc)`,
  `Count() (int, error)`, `Contains(dt)`, planned removed).

## R-7 Allocation of `Count`

- **Finding**: the rule iterator itself allocates per period for some frequencies (M2's
  benchmarks: MINUTELY 65 allocations for 60 occurrences, DAILY 4). `Count` cannot do better than
  the iterator it drains.
- **Decision**: NFR-002 is measured against draining `Iterator()`: `Count` adds nothing per
  occurrence, and for a DAILY rule its allocations are the same at 100 and 10,000 occurrences.
  Spec NFR-002 is corrected accordingly (2026-12-16, plan phase).

## R-8 Iterator construction is not free

- **Finding** (post-plan review): `Set.Iterator()` pulls the rule's first occurrence while it is
  built (`addGenList`), and a sparse rule can scan long for it.
- **Decision**: `AfterN` with n ≤ 0 and `Count` on an unbounded schedule return before building
  an iterator; tests call the exported methods, not only the helpers.
