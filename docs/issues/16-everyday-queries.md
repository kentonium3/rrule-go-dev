# 16: Next N, count and membership

**Status: released in v1.13.0 on 2026-12-16.**

Public issues: [kentonium3/rrule-go#42](https://github.com/kentonium3/rrule-go/issues/42) (next N
occurrences after a time), [#43](https://github.com/kentonium3/rrule-go/issues/43) (count the
occurrences of a finite schedule) and [#44](https://github.com/kentonium3/rrule-go/issues/44)
(whether a time is an occurrence). Outcome `rrule-go/v1.13.0`, mission M3, outcome O3 (O5 holds
throughout). Vehicle: full spec-kitty mission. Golden baseline: v1.12.2. Additive: every existing
method and its output stay byte-identical to v1.12.2.

## Need

Three everyday questions about a schedule have no direct answer today, so callers write
enumeration code or pay for extra walks:

- **Next N after a time** (#42). An agenda or reminder view needs the next N occurrences after
  T. Calling `After` N times walks from DTSTART each time (N walks); a hand-written loop over
  `Iterator()` is easy to get wrong at the `inc` boundary. python-dateutil has
  `xafter(dt, count, inc)`.
- **Count** (#43). "Occurrence 3 of 10" and "is this series finished?" need the number of
  occurrences. `len(All())` builds every occurrence, and never returns usefully for a rule with no
  COUNT or UNTIL: such a rule runs to the default horizon, about 290 years after DTSTART.
  python-dateutil has `count()`.
- **Membership** (#44). Validating a chosen date, or checking an exception against a series,
  needs "is T an occurrence?". Today callers write `After(t, true).Equal(t)`. python-dateutil
  supports `dt in rule`.

python-dateutil is prior art for behaviour, not for names.

## Scope

On both `*RRule` and `*Set`:

1. **Next N** returns up to N occurrences after a time, in order, from one walk, with `After`'s
   `inc` meaning (with `inc`, a time that is itself an occurrence is included). It returns fewer
   than N when the schedule ends first, and an empty result for N ≤ 0 without walking.
2. **Count** returns the number of occurrences of a finite schedule without keeping them. A
   `Set` counts the recurrence set of RFC 5545 §3.8.5.3: RDATEs added, EXDATEs removed,
   duplicates once, exactly as `Set.Iterator` yields it. A schedule that is not provably finite
   gets a defined answer instead of a walk to the default horizon. Recommended (the lead,
   2026-12-16): count only when every rule has COUNT or UNTIL, and otherwise return an error. The
   plan decides and justifies it.
3. **Membership** reports whether a time is an occurrence, comparing instants at second
   precision as iteration does (any location; a time with a sub-second part is never an
   occurrence). It stops as soon as the answer is known: at the first occurrence at or after the
   time, or when the schedule ends. EXDATE, including DATE EXDATE matched by civil date, and
   DST-gap interpretation (RFC 5545 §3.3.5, as in v1.10.0) apply exactly as in iteration.

Each answer must equal the obvious composition on v1.12.2 code:

| Question | Composition it must equal |
|----------|---------------------------|
| Next N | N successive values of one iterator, from the first `After(t, inc)` value onward |
| Count | `len(All())` |
| Membership | `After(t, true).Equal(t)` |

Names, signatures and the unbounded-count answer are settled in the plan, and the lead signs off
on the exported surface before tasks. Each exported addition needs a plan justification
(AGENTS.md rule 3) and makes v1.13.0 a minor release.

## Constraints

- **No change to existing behaviour.** Existing methods, iteration and `String()` output stay
  byte-identical to v1.12.2; the golden comparator `docs/repro/12-calendar-text-interop` passes.
- **Local change.** M1 (#38, cancellation) also edits `rrule.go` and `rruleset.go`, and M4
  (#45, copy) follows this mission. The new methods and their helpers are added beside the
  existing ones; shared iteration code (`rIterator`, `Set.Iterator`, the `all`/`between`/
  `before`/`after` helpers) is not refactored.
- **No context variants.** M1 adds `IteratorContext` and `BetweenContext`; nothing more is
  needed here.
- **Go 1.16** remains the minimum. No new dependencies.

## Acceptance

- Red/green tests for each issue: they fail to compile or fail on v1.12.2 code and pass after.
- A differential of each new method against its composition on v1.12.2 code, on `RRule` and
  `Set`, covering DST gaps and folds, EXDATE (DATE and DATE-TIME) and RDATE, duplicates between
  RDATE and the rule, and the UNTIL and COUNT edges.
- Benchmarks showing next N and membership do one walk: next N's cost does not grow with N
  beyond the occurrences it returns, unlike N `After` calls.
- Golden comparator 12 passes. `go test ./...`, `-race`, `vet`, `gofmt` and Go 1.16.15 pass;
  `FuzzIterate` and `FuzzIterateZoned` run 60 s each.
- A CHANGELOG Unreleased "Added" entry with public issue links.
- The Querying rows of `docs/features.json` (and the generated `docs/features.md`) updated where
  the generator supports it.

## Known limits

- Count and membership walk from DTSTART, as `All` and `After` do; neither skips ahead to the
  time. Skipping ahead would change shared iteration code, which this mission leaves alone.
- Count on a finite schedule still takes time proportional to its occurrences; a SECONDLY rule
  with a distant UNTIL is finite but slow to count.
- A rule with COUNT that never reaches it, and no UNTIL, walks to its default horizon; so does
  `Count` on it, as `All` does. A SECONDLY rule with `BYSETPOS=2` is one: each one-second
  period has a single instance. Such a rule is bounded by COUNT in name only, so `Count` does
  not refuse it.
- `Count` returns `int`. On a 32-bit platform, a finite rule with more than 2³¹−1 occurrences
  (SECONDLY for about 68 years) would overflow; walking that many takes hours. Not guarded.

## Release step: feature matrix

`docs/features.json` describes the latest public release, so these rows change when the rrulego
version in it moves to v1.13.0, in the release step (the lead, 2026-12-16). In the Querying
group, for `rrulego`:

| Feature | Change |
|---------|--------|
| Next N occurrences after a time | `"status": "yes"`, `"note": "AfterN(dt, n, inc)"`; remove `"planned": "1.13.0"` |
| Count occurrences | `"status": "yes"`, `"note": "Count() (int, error)"`; remove `"planned": "1.13.0"` |
| Membership test | `"status": "yes"`, `"note": "Contains(dt)"`; remove `"planned": "1.13.0"` |

Then regenerate `docs/features.md` with the features tool and check it.

## Verification

Implemented by Claude Opus 5.5 (claude-opus-5-5) on 2026-12-16; each work package reviewed by
Codex CLI 0.171.0 (gpt-6.1-sol, read-only), a different vendor.

- **Red/green.** `rrule_query_test.go` did not build before the change (`AfterN`, `Count`,
  `ErrUnbounded` and the helpers undefined) and passes after. It covers each issue on `RRule`
  and `Set`, the construction paths that decide whether a rule is bounded, the transitions
  through `Until` and `DTStart`, a COUNT-bounded rule with a distant UNTIL stopping at COUNT, an
  RDATE and EXDATE on one instant, an RRULE occurrence that is also an RDATE, a DATE EXDATE by
  `Set.Iterator`'s representation rule, the zero time, a large n without preallocation, one walk
  by counted iterator steps, and refusal before building a `Set` iterator (checked against a
  mutant that builds it first).
- **Differential** (`docs/repro/16-everyday-queries`): 1,192 cases, 605 fixtures and 587
  random, and 243,321 queries compared with their compositions on v1.12.2. The cases cover every
  frequency in four DST zones and UTC, COUNT and UNTIL and both, DST gaps and folds (both
  instants of each folded time), set edges (each removed instant queried) and unbounded
  schedules. `RESULT: PASS`. Every mutant changed answers in both forms:

  | Mutant | Method | Rule | Set |
  |--------|--------|------|-----|
  | M-a: `inc` inverted in `afterN` | AfterN | 33,944 | 35,162 |
  | M-c: `countOccurrences` one too many | Count | 484 | 574 |
  | M-m: `isOccurrence` true at the next occurrence | Contains | 9,684 | 10,478 |
  | M-u: `bounded` always true | unbounded policy | 4 | 4 |

  Thirteen random cases (of 600, seed 16) were left out by name, because v1.12.2 could not list
  their occurrences in 20 s: rules that never match, without UNTIL or zoned with UNTIL
  (kentonium3/rrule-go#46).
- **Benchmarks** (`BenchmarkQueries`, linux/amd64, 10 runs, medians; DAILY in America/New_York,
  t at the 501st occurrence):

  | Measure | Rule | Set | Bound |
  |---------|------|-----|-------|
  | `AfterN(50)` / one walk collecting 50 | 1.018 | 1.046 | ≤ 1.2 |
  | `AfterN(50)` / 50 `After` calls | 0.021 | 0.022 | ≤ 0.1 |
  | `Contains` / `After(t, true)` | 0.991 | 0.981 | ≤ 1.1 |
  | `Count` allocs/op = drain allocs/op, 100 and 10,000 | 4 = 4, 4 = 4 | 160 = 160, 10,062 = 10,062 | equal |

  For the rule, `Count` allocates the same at 100 and 10,000 occurrences, while `len(All())`
  goes from 12 to 22 allocations and from 8 KB to 977 KB.
- **Gates.** `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty),
  the changelog check, and Go 1.16.15 pass. `FuzzIterate` and `FuzzIterateZoned` ran 60 s each.
  Comparator 12 against v1.11.1 with its overrides: `RESULT: PASS`, no failures, listed changes
  5, 5, 0, 0, 69 and 68 (conformance, year-0 and content-line corpora, default and lenient),
  every sensitivity check detected.
