# 17: Stop an evaluation in progress

**Status: released in v1.13.0 on 2026-12-16.**

Public issue: [kentonium3/rrule-go#38](https://github.com/kentonium3/rrule-go/issues/38).
Outcome `rrule-go/v1.13.0`, mission M1, outcome O1 (O5 holds throughout). Vehicle: full
spec-kitty mission. Golden baseline: v1.12.2. Additive: every existing method and its output
stay byte-identical to v1.12.2.

## Problem

A calendar dashboard expands recurring events into a visible range. When the user changes the
range or closes the view, the refresh is superseded and should stop. Today a caller can stop only
between occurrences. One `Next` call, or one `Between`, `Before` or `After` call, can spend seconds
searching a sparse sub-daily rule, or a window far from DTSTART on a dense rule, before it returns.
`Between`, `Before` and `After` walk from DTSTART inside a single call, so they offer no stop point
at all. The submitter carries a downstream patch that checks a shared budget during generation.

**Chain and likelihood.** A service evaluates a rule from an untrusted or careless source (an
imported ICS feed), and the rule matches rarely: a sparse sub-daily rule, or one with BYEASTER,
BYYEARDAY or a narrow BYSETPOS. The caller has a deadline, or a newer request supersedes this one.
Without a stop point, the CPU is spent anyway: seconds per call, and occasionally longer for rules the
early-stop fixes don't bound (rules without UNTIL or COUNT run to the default horizon). This is likely
for any server that expands user calendars. It is not a crash.

## Agreed design (issue #38, defaults accepted by the submitter 2026-12-15)

- `IteratorContext(ctx context.Context) (Next, func() error)` on `*RRule` and `*Set`.
  - `Next` works as today until the context is done. From then on it returns false for good and
    drops anything buffered.
  - The error function returns the context's error if iteration stopped because of it, and nil if
    the schedule ran out.
  - The outcome is latched when it happens, so a later cancellation can't relabel an iteration that
    had already finished.
- `BetweenContext(ctx, after, before time.Time, inc bool) ([]time.Time, error)` on both types. On
  cancellation it returns the context's error, and the partial list is not a valid answer.
- The context is checked at a bounded amount of work, not only between occurrences or periods, so a
  stop takes effect while a sparse rule is still searching. The unit of work stays internal: there is
  no public work-unit budget.
- No context variants of `After`, `Before` or `All`: the submitter uses only `*Set.IteratorContext`
  and `BetweenContext`.
- Sets: the context is also checked in the loop that skips EXDATE matches, since the submitter
  evaluates every event as a `*Set` with RDATE and several EXDATEs.
- `Iterator()` and every existing method keep their behaviour, output and cost. No new types are
  needed, and Go 1.16 stays the minimum (`context` is in the standard library).

## Known constraints from the assessment

- An earlier adversarial review (Codex, 2026-12-15) found that a check once per period is not
  enough. One period of a sparse sub-daily rule, or one `expand` step, can be long. The check has to
  sit inside the bounded-work loops: the period loop in `generate`, the expansion cursor (`expand`,
  since v1.12.2) and the Set merge and EXDATE loops.
- After a stop, the iterator must not emit buffered occurrences (`remain`, `pending`), and COUNT
  accounting must not be left half-advanced in a way a later call could observe. A stopped iterator
  is terminal.
- Iterating one `RRule` or `Set` from several goroutines is race-free since v1.11.1, and the new
  methods must keep that.
- The per-call cost of the check must not slow uncancelled iteration measurably. Use a cheap poll
  (for example `ctx.Done()` read once, then a non-blocking select every K steps), and benchmark it.

## Acceptance

- Tests that fail on v1.12.2 (the methods don't exist there, so red means a stub that ignores the
  context) and pass on the fix:
  - cancel during a long sparse search inside one `Next`, which stops within a bounded latency;
  - a deadline on `BetweenContext` far from DTSTART;
  - a Set with RDATE and several EXDATEs, cancelled inside the EXDATE loop;
  - natural exhaustion followed by a later cancellation, where the error stays nil;
  - a cancellation after an occurrence is buffered, where nothing more is emitted;
  - an already-cancelled context, which yields nothing.
- Without cancellation, `IteratorContext` and `BetweenContext` produce exactly what `Iterator` and
  `Between` produce. Shown by a differential over random rules and sets, including DST gaps, folds,
  COUNT, UNTIL and BYSETPOS.
- Golden comparator 12 passes against v1.12.2, so existing methods are unchanged.
- Benchmarks:
  - sparse sub-daily rules, a far `Between` window, the New York DAILY BYSETPOS rule, the advisory's
    dense rule (GHSA-3v97-p5xq-873w), and the submitter's two rules (SECONDLY;INTERVAL=2;BYSECOND=1
    and DAILY;BYMONTH=2;BYMONTHDAY=30, as regression cases);
  - measured: the stop latency, and `Iterator()` within noise of v1.12.2;
  - `IteratorContext` with a context that is never cancelled, within a stated small overhead.
- test, race (concurrent `IteratorContext` on one value), vet, gofmt, Go 1.16.15, and FuzzIterate and
  FuzzIterateZoned for 60 s each.
- A CHANGELOG Unreleased "Added" entry, with the issue link.
- The feature matrix "stop an evaluation" row is updated.

## Verification (2026-12-16)

Machine: linux/amd64, AMD Ryzen AI MAX+ 395 (32 threads), Go 1.27. Benchmarks use `-count=10` with
interleaved builds.

**Differential** (`docs/repro/17-cancellation`, seed 17):
- **Cases:** 5,878 in all: 4,678 fixtures (its own 24 plus repros 15 and 16) and 1,200 random.
  - 34 random cases are left out because v1.12.2 itself can't finish them in 20 s. They are named in
    the README.
  - 5,844 cases are kept (2,301 rules and 3,543 sets), and 5,681 of them (97%) are accepted and
    non-empty; 21 are refused by both versions.
- **Against v1.12.2:** `String()`, `Iterator` (first 2,000 values) and `Between` over 34,938 windows
  are all equal.
- **New against existing:** under `Background`, an uncancelled `WithCancel` and a `WithDeadline` an
  hour away, `IteratorContext` and `BetweenContext` equal `Iterator` and `Between`, with nil
  errors. That is 40,761 comparisons per context. `RESULT: PASS`.

**Mutants** (each one exact replacement; the runner replays the unit tests and the differential):

| Mutant | Caught by |
| --- | --- |
| M1: Set doesn't pass its signal to the rule | `TestSetIteratorContextOutcome` (rule stopped mid-search), `TestSetIteratorContextStopsAtEachSite` |
| M2: stopped child taken as exhaustion | **equivalent in values and errors**: the next merge charge and the delivery check see the latched stop first. It can only keep the EXDATE list referenced longer. The runner fails if it is ever caught, so the record has to be updated. |
| M3: no delivery check | `TestIteratorContextOutcome` (value buffered), `TestBetweenContextPrefix`, `TestBetweenContextPublicPrefix` |
| M4: stop keeps `remain` | `TestExhaustStops` |
| M5: error relabelled after a natural end | `TestIteratorContextOutcome` (three cases), `TestIteratorContextBudgetOneKeepsValues`, `TestSetIteratorContextOutcome` |
| M6: dedupe drops a value | `TestDistinctIntsKeepsListsWithoutRepeats`; also 47 changed differential cases |

**Work between polls** (WP01, `TestMeasureWorkBounds` with `RRULE_MEASURE=1`):
- **Cost per unit:** 1.0 ns (sparse YEARLY), 8.6 ns (HOURLY over a 3,600-entry timeset), 14.5 ns
  (MINUTELY INTERVAL=7), 136 ns (dense YEARLY in New York) and 5.2 ns (BYSETPOS in New York).
- **Budget:** one 4,096-unit budget is therefore 6–557 µs.
- **Uncharged ranking (R-8):** BYSETPOS ranking with 732 positions takes about 0.5 ms and stays
  uncharged.
- **Normalization:** month normalization is charged per month (site `normalize`), after a DAILY
  INTERVAL=2900000 step measured 1.0–1.08 ms.

**Stop latency** (`TestContextStopLatency`, `RRULE_LATENCY=1`). Each workload needs 20 runs that
are cancelled while still evaluating, each at a random 1–50 ms. Timing starts when the evaluation
starts, so construction is included.

| Workload | p95 | max |
| --- | --- | --- |
| SECONDLY drain | 4 µs | 4 µs |
| rare SECONDLY New York (Feb 29 only) | 65 µs | 68 µs |
| sparse MINUTELY New York | 18 µs | 23 µs |
| timeset rebuilding (HOURLY, every minute and second, BYMONTH=12) | 21 µs | 33 µs |
| Apia 2011 gap, pending drain | 2 µs | 2 µs |
| advisory dense YEARLY | 4 µs | 5 µs |
| dense YEARLY New York | 2 µs | 2 µs |
| New York DAILY BYSETPOS | 4 µs | 32 µs |
| BYSETPOS, 732 positions | 1.57 ms | 1.61 ms |
| far `BetweenContext` (year 2400) | 2 µs | 2 µs |
| Set priming (sparse rule's first occurrence) | 62 µs | 68 µs |
| Set, 2M RDATEs, merge | 6 µs | 7 µs |
| Set, 2M EXDATEs | 85 µs | 240 µs |

All within the 10 ms bound.
- **Normalization (DAILY INTERVAL=2900000):** it never ran long enough to be cancelled. An
  uncancelled evaluation takes at most 1.1 ms (timed from when it starts), which also bounds its stop latency.
- **The two 2M-entry Sets:** timed from when the iterator exists. Before that, building it sorts
  the RDATE and EXDATE lists, which is a documented exclusion: up to 45 ms for 2 million entries.

**Benchmarks:**
- **NFR-002, existing methods.** NFR-002 is **not met as written**. Two exceptions are recorded in
  plan D-6:
  - **M1's own cost:** +0.6% geomean over the mission base, with equal bytes and allocations; a
    `Set` iterator makes one allocation fewer.
    - **Exception: far `Between` on dense HOURLY, +2.4%** (n=20). That is about 1.8 ns per value
      walked, the nil checks at the charge sites FR-005 needs. The lead accepted it as an exception.
  - **Against v1.12.2:** −0.3% geomean.
    - **Exception: New York DAILY BYSETPOS, +9 to 11%.** It is not M1's (M1 adds nothing, n=20). It
      comes from the mission base (#46). It is a v1.13.0 release-gate item, tracked as #50, and
      Kent decides at release.
- **NFR-003, `IteratorContext` against `Iterator`:**
  - **Sparse searches:** +1 to 2%.
  - **Each call:** about 150–570 ns for construction, plus the per-value delivery check (about 3–10
    ns per value).
  - **The bound:** plan D-6's second decision record restates NFR-003 in these terms (about 300 ns
    per call, plus 10 ns per value, plus 5% on searches that deliver nothing). Every workload meets
    it.
  - **Charge path:** to get sparse MINUTELY from +8.9% to +1.0%, WP03 writes the per-unit count
    inline at every site inside iteration.

**Gates:** all pass.
- `gofmt`, `go vet ./...`, `go test ./...`, `go test -race ./...` and Go 1.16.15;
- FuzzIterate and FuzzIterateZoned, 60 s each;
- `go run ./tools/changelog check`;
- golden comparator 12, which compares against v1.11.1 with its overrides listing the intended
  changes since then, so passing shows every other row unchanged from v1.12.x.

## Known limits

- Building a `Set`'s iterator copies and sorts its RDATE and EXDATE lists, and classifies DATE
  EXDATEs, before the first check (R-7). The cost is proportional to the lists the caller supplied.
- `BetweenContext` keeps appending the values the caller asked for. On a stop it returns the values
  found so far, which are an incomplete answer.
- BYSETPOS ranking within one period is not charged (R-8): about 0.5 ms for 732 positions, so it
  stays well inside the latency bound.

## Release step

- Feature matrix (`docs/features.json`): set the "stop an evaluation" row's `rrulego` to yes with
  `IteratorContext` / `BetweenContext`, remove its `planned` value, and regenerate `docs/features.md`
  when v1.13.0 is tagged.
