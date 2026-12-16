# 17: Stop an evaluation in progress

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
