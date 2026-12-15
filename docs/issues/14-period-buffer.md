# 14: One Next call buffers a whole period of a dense rule

Found 2026-12-15 while assessing public kentonium3/rrule-go#38. Reported privately as GitHub
security advisory GHSA-3v97-p5xq-873w (medium); no public issue until the fix is released.
Patch release v1.12.2, approved by Kent 2026-12-15; released 2026-12-15, and advisory
GHSA-3v97-p5xq-873w published the same day. Vehicle: kitty-light, as Kent's explicit
exception to the security rung (the resumable-cursor design is new). Developed on a local,
unpushed branch; landed through the advisory's temporary private fork (see Landing).
Golden baseline: v1.12.1, through the comparator in `docs/repro/12-calendar-text-interop`,
plus a differential run against v1.12.1 (see Verification).

**Property under review: resource exhaustion.** What one iterator retains must not grow with
the number of occurrences in a period. The occurrences it holds (`remain` plus `pending`) are
at most one, plus the shifted instants of one DST gap (at most 86,400, about 2 MB, for a whole
skipped civil day), plus one per BYSETPOS value (at most 732 distinct values); `remain`'s
reused buffer grows geometrically, so its capacity is at most twice that. The gap figure holds
for every IANA zone, whose offset changes by at most one day at a time; a caller-built
location that jumps further is outside it (pre-merge round 2, R2-2), as an exotic case under
AGENTS.md guardrail 5. Narrowed on
2026-12-15 after the post-plan review (C1) and corrected after pre-merge round 1 (R2, R3):
the gap and BYSETPOS paths already had these bounds in v1.12.1, and both are constants, not
functions of the period.

## Defect

`rIterator.generate()` without BYSETPOS loops over every selected day of the period and every
entry of the timeset, and calls `offer` for each candidate. `emit` appends each accepted
occurrence to `remain`. The loop only stops when the period is done (or COUNT/UNTIL ends the
rule), so `next()` pops the first occurrence after the whole period is buffered.

Measured on v1.12.1 (teambition v1.8.2 is the same), first `Next` only, DTSTART
2026-01-01T00:00:00Z, each rule with full BYHOUR, BYMINUTE and BYSECOND lists:

| Rule | Time | Allocated | Max RSS |
|---|---|---|---|
| DAILY | 7 ms | 12 MiB | 14 MB |
| MONTHLY;BYMONTHDAY=1..31 | 169 ms | 377 MiB | 243 MB |
| YEARLY;BYMONTH=1..12;BYMONTHDAY=1..31 | 1.8 s | 4.3 GiB | 2.5 GB |

**Chain and likelihood.** The service evaluates RRULE text it did not write, and the rule has
no BYSETPOS and selects many days and clock times per period. Accidental input like this is
unlikely; deliberate input is about 600 bytes. Impact: one request can push a process past
its memory limit. BYSETPOS rules are not affected: `rankSegments` ranks without expanding.

## Fix

Make the non-BYSETPOS expansion resumable. New private `rIterator` fields:

- `expanding bool`: a period's day set and filter are prepared and its expansion is not done.
- `dayPos, clockPos int`: the next dayset index and timeset index to offer.
- `filtered bool`: the filter result, today a local variable, read later by the sub-daily
  advance; it must survive a pause.

`generate()` keeps its loop `for remain.Len() == 0`, and its body is split, unchanged, into
`prepare` (UTC UNTIL early stop, `calcDaySet`, `fillDaySetMonotonic`, day filter, and the
unchanged BYSETPOS branch), `expand` and `advance` (frequency step and
`release(frontier())`). Each iteration prepares a new period unless an expansion is in
progress, runs the expansion if one is armed, and advances only when it has finished; the
BYSETPOS branch never arms one, so it prepares and advances as before. The expansion offers
candidates from `(dayPos, clockPos)` in the same order as today and **returns as soon as
`remain` is non-empty**, saving the position after the candidate just offered. When the
cursor passes the last day, `expanding` is cleared and control falls through to the
unchanged frequency advance and the `release(frontier())` step.

Why the output cannot change: `offer`, `emit`, `release` and `finish` see exactly the same
calls, with the same arguments, in the same order. The only difference is that `Pop` calls
are interleaved between them, and `emit`'s decisions depend on `last`, `haveLast`, `count`,
`until` and `dtstart`, never on `remain`. Everything the expansion reads (`dayset`,
`timeset`, the `ii` masks, `iterator.year/month/day/hour…`) is written only in the
preparation and advance steps, which do not run while `expanding` is true. The civil-day
profile cache is keyed by date and recomputes on a miss.

Bound after the fix. Without BYSETPOS, outside a gap, `remain` holds at most one. In a gap,
`pending` holds the gap's shifted instants, each once; a gap is at most one civil day, so at
most 86,400. A sub-daily rule accumulates them across periods (SECONDLY in New York's spring
gap: 3,600), and a nominal offer or `release(frontier())` can move them all to `remain` at
once. The BYSETPOS branch selects at most one instant per distinct BYSETPOS value into
`remain`; `rankSegments` scratch is at most one gap window per gap day. These hold for the
peak and for the reused buffers' capacity, not only for the lengths after `Next`.

## Out of scope (known limits)

- **CPU per Next.** Candidates before DTSTART, or rejected as duplicates, do not pause the
  expansion, so a dense rule whose DTSTART is late in its first period still takes the
  period's CPU time on the first `Next`, without allocating. Bounding time is #38
  (cancellation, v1.13.0).
- **The gap window** (C1, C2) stays materialized, in `pending` and in BYSETPOS ranking
  scratch: up to one day's clock list, about 2 MB, only on a day with a DST gap. Making it a
  lazy stream would be new machinery for a constant bound (AGENTS.md guardrail 5).
- **Cumulative allocation** (C6): `Set` queries that skip many excluded occurrences, and
  BYSETPOS periods, allocate per-period scratch that is collected; retained memory is bounded.
  `All` on a rule with no COUNT or UNTIL is unbounded by definition, and `All`/`Between`
  return as many occurrences as the rule has in range.
- **Setters during iteration** (C5): an iterator reads its rule through a pointer. In v1.12.1
  a setter call took effect from the next period, because the current one was already
  buffered; now it can take effect within the current period. The results were never
  specified; `doc.go` now says so, and the changelog tells callers to make a new iterator.
- Public API, `String()` output and occurrences are unchanged.

## Verification

All run 2026-12-15 on the candidate.

1. **Red then green** (new tests fail on unfixed main, pass on the fix; checked in a temporary
   worktree of main):
   - `TestDensePeriodNextIsIncremental`: dense DAILY, MONTHLY and YEARLY (YEARLY uses
     COUNT=5000 to keep its red run cheap). After each of the first 1,000 `Next` calls, `remain` holds at most
     one. Unfixed: 86,399, 2,678,399 and 4,999 after the first call.
   - `TestDensePeriodFirstNextAllocation`: dense MONTHLY's first `Next` allocates under 1 MiB.
     Unfixed: 392,892,008 bytes.
   - `TestDensePeriodGapBound`: Pacific/Apia across the skipped 2011-12-30 (MONTHLY, YEARLY,
     MINUTELY), New York's spring gap (MONTHLY, SECONDLY, MINUTELY), Apia with BYSETPOS and a
     sparse UTC rule with 31 BYSETPOS values, a MINUTELY BYSETPOS rule through New York's gap,
     and an Apia DAILY;INTERVAL=2 rule whose skipped day drains into `remain` in one `Next`.
     After every `Next`, `remain + pending` is at most 86,401 plus the BYSETPOS count; the peak
     pending is at most 86,400; `remain`'s capacity is at most twice the bound; and each gap
     case asserts that it reached a gap. Unfixed: 172,799 held after the first result.
   - `TestDensePeriodZonedIncremental` (dense London month outside a gap: at most one held;
     unfixed 2,591,999) and `TestDensePeriodSetFirstNext` (a `Set` with RDATE and EXDATE over
     a dense month allocates under 1 MiB for its first two results; unfixed 392,956,192
     bytes).
2. **Resume equivalence against the independent oracle** (`dstAgree`; regression guards that
   pass on both): `TestDensePeriodResumeMatchesOracle` (dense minute lists across gaps and
   folds in New York, London and Lord Howe; every frequency from YEARLY to HOURLY; COUNT,
   UNTIL, INTERVAL, mid-period DTSTART) and `TestDensePeriodResumeBoundaries` (small
   timesets pausing at the last clock, last day and period boundary; COUNT ending
   mid-period and on a period's last candidate; UNTIL equal to a candidate; late DTSTART;
   filtered HOURLY, MINUTELY and SECONDLY; weekly year crossing; dense gap and fold hours).
   `TestDensePeriodEmptyFirstTimeset` (asserts the first timeset is empty), 
   `TestDensePeriodCountMidExpansion` (COUNT ends inside a paused period; the iterator stays
   finished with no armed expansion) and `TestDensePeriodExhaust` (drain at year 9999).
3. **Differential against the published v1.12.1 module** (scratch program, not committed):
   20,000 seeded random rules (4 seeds × 5,000) over every frequency, INTERVAL, BYMONTH,
   BYMONTHDAY, BYYEARDAY, BYWEEKNO, BYDAY with ordinals, BYHOUR, BYMINUTE, BYSECOND,
   BYSETPOS, BYEASTER, COUNT, UNTIL and seven zones including Apia's skipped day; first 400
   occurrences of each rule, and of a `Set` with RDATE and EXDATE drawn from the rule. Rules
   are parsed leniently, so COUNT and UNTIL can appear together. Every rule has an UNTIL, a
   few days out for sub-daily rules, and sub-daily rules carry no BYSETPOS or BYEASTER: the
   first runs without these limits stopped on rules that scan for minutes in both builds
   (the known UNTIL-scan limit, issue 03), identically, before reaching 1,000 rules.
   Result: **all 20,000 rules byte-identical** to v1.12.1: 1,685,737 rule occurrences and
   1,168,002 set occurrences, 1,413 BYSETPOS rules, 2,049 rules starting before Apia's
   skipped day; no parse errors or timeouts.
4. Golden comparator `docs/repro/12-calendar-text-interop` against v1.11.1: `RESULT: PASS`
   with the existing overrides.
5. `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` and Go 1.16.15 pass.
   `FuzzIterate` and `FuzzIterateZoned` ran 60 s each with no failure.

## Review

Both checkpoints named the resource-exhaustion property in the reviewers' brief.
Implementer: Claude Opus 5.5 (claude-opus-5-5). The named point-cut agents (paula-patterns,
debugger-debbie, reviewer-renata) are not installed as subagents in this session; each
checkpoint ran Codex (gpt-6.1-sol, read-only, a different vendor) and a Claude Sonnet 5.5
reviewer briefed with the named agents' lenses (a different model from the implementer).

**Post-plan, 2026-12-15.**
- Codex: C1 (major) shifted gap instants buffer a whole skipped day in `pending`, beyond the
  original literal property. C2 (major) BYSETPOS ranking materializes the same window. C3
  (major) the tests missed both. C4 (minor) boundary coverage. C5 (minor) setters during
  iteration. C6 (minor) retained versus cumulative memory. It found no output-order defect in
  the cursor for an immutable rule.
- Sonnet: S1 (major) test gaps: gap-zone bound, `filtered` persistence, COUNT/UNTIL at
  boundaries, UTC UNTIL stop, exhaust drain, late DTSTART, Set, empty timeset. S2 (minor) the
  bound is `1 + peakPending`, not 1. S3 (minor) end-of-expansion and BYSETPOS paths must stay
  separate from the pause. Verdict: design sound.
- Disposition: C1, C2 and S2 by narrowing the property to the stated constant bound and
  testing it (known limit above). C3, C4 and S1 by the tests in Verification. C5 by the
  `doc.go` note and changelog. C6 recorded as a known limit. S3 by the prepare/expand/advance
  split.

**Pre-merge round 1, 2026-12-15.**
- Codex: no correctness finding for an immutable rule. R2 (major) BYSETPOS selections
  exceed the stated `len(timeset)+1` bound with a sparse timeset. R3 (major) a sub-daily rule
  accumulates a whole gap in `pending` across periods (3,600 for SECONDLY in New York), also
  beyond that bound. R4 (minor) the empty-timeset test did not start empty. R5 (minor) the
  bound test checked only lengths after `Next`. R6 (minor) the brief and changelog
  overclaimed, and placeholders remained. Go 1.16: none.
- Sonnet (reviewer-renata lens): no major finding; it confirmed the new tests fail on HEAD for
  the intended reason. Minor: no committed `Set` test; no test of COUNT ending mid-expansion;
  setter caveat should name the setters (a `Set` iterator copies RDATE and EXDATE); the
  changelog bound wording; the advisory link and brief must not land publicly before the
  advisory is published; placeholders. Nits: per-`Next` retention untested in a zone without
  a gap; a too-short BYSETPOS bound case.
- Disposition: R2 and R3 are inherited bounds, both constants; the property, brief and
  changelog now state them exactly and the bound test checks them, with SECONDLY, MINUTELY
  and sparse-BYSETPOS cases, the peak pending and `remain`'s capacity (R5). R4: the test now
  uses a rejected hour and asserts the empty timeset. New tests: `Set`, zoned
  incremental, COUNT mid-expansion. Setter caveat names `RRule.DTStart`, `RRule.Until`,
  `Set.DTStart` and `Set.RRule`. Landing: the branch stays local; the patch reaches the public
  repo only through the advisory's private fork, published with the advisory.

**Pre-merge round 2, 2026-12-15 (Codex gpt-6.1-sol).** R4 resolved; R2 and R3 covered under
the revised bound. R2-1 (major) `remain`'s capacity can exceed the bound when a skipped day
drains at once (Apia DAILY;INTERVAL=2). R2-2 (major) a caller-built location jumping by more
than a day exceeds 86,400. R2-3 (minor) the changelog gave the gap and BYSETPOS terms as
alternatives, not a sum. R2-4 (minor) the Apia MINUTELY case ended before the gap.
Disposition: capacity is allowed twice the bound and tested with Codex's drain case (R2-1);
the property and test constant are scoped to IANA zones (R2-2); the changelog states the sum
(R2-3); COUNT raised, and every gap case asserts it reached a gap (R2-4).

**Pre-merge round 3, 2026-12-15 (Codex gpt-6.1-sol).** R2-1 to R2-4 resolved; no IANA-zone
counterexample to the restated length or capacity bounds; no findings in `CHANGELOG.md` or
`doc.go`. One nit (verification wording for COUNT=5000), fixed. Review closed.

## Landing

- GitHub runs no checks in an advisory's temporary private fork, and the advisory's merge still
  evaluates repository rulesets. So with Kent's approval the four required CI jobs ran on the
  fix commit in a throwaway private repository (all green), which was then deleted.
- The advisory page refused the merge under the `protect main` ruleset (required status
  checks). Kent approved adding Repository admin as a bypass actor for the merge only; it was
  removed straight after the merge, which left the ruleset with no bypass actors again.
- CI on the merged main (Go 1.16.x and stable on Ubuntu, macOS and Windows, CodeQL, Changelog,
  Pages) passed before the tag. The Go proxy serves v1.12.2. The first `Next` of the dense
  YEARLY rule allocates 6,888 bytes on v1.12.2, against 4.3 GiB on v1.12.1.
