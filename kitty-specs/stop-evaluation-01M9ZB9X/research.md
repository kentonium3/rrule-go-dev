# Research: Stop an evaluation in progress

## R-1 Where a long search spends its time

- **Decision:** poll at three work steps: once per period in `generate`, once per candidate in
  `expand`, and once per attempt in `advance`'s sub-daily loops. The Set also polls once per merge
  turn and once per EXDATE advance.
- **Rationale:**
  - A sparse rule spends its time in many cheap periods, in the `generate` loop.
  - A dense rule queried far from DTSTART spends it in many cheap occurrences. `between`'s loop
    calls `Next`, and every `Next` polls on entry.
  - One dense period's expansion has paused once an occurrence is ready since v1.12.2, but candidates
    that `emit` rejects (before DTSTART, or a duplicate) can still run long inside one `expand`.
  - A sub-daily `advance` runs up to 86,400 attempts when BYHOUR, BYMINUTE and BYSECOND reject most
    clocks.
  - The Set skips EXDATE matches inside one `Next`.
- **Alternatives considered:**
  - Poll once per period only. An earlier adversarial review (2026-12-15) showed that one period, or
    one expansion, can be long.
  - Poll once per `Next` only. A single `Next` can search for seconds, which is #38 itself.
  - A goroutine watching `ctx` that sets an atomic flag. This adds a goroutine per iterator and a
    lifetime to manage, for no latency gain over a counter.

## R-2 Unpolled work: BYSETPOS ranking

- **Question:** can `rankSegments` and the BYSETPOS selection exceed 10 ms in one period?
- **Method:** benchmark the worst forms: YEARLY with every BYHOUR, BYMINUTE and BYSECOND and a
  BYSETPOS, in UTC and in a zone with gaps, and SECONDLY with BYSETPOS.
- **Rule:** if one period's ranking exceeds 2 ms, a poll goes inside the segment loop. Otherwise it
  stays unpolled.
- **Result (2026-12-16, linux/amd64, main at 328f5b3):** the slowest single `Next` was 21.8 µs:
  YEARLY with every BYHOUR, BYMINUTE and BYSECOND and BYSETPOS=-1, in America/New_York. UTC took
  17.4 µs, MONTHLY with BYSETPOS=2,-2 took 1.7 µs, and Pacific/Apia across 2011 took 12.5 µs. That is
  two orders of magnitude under 2 ms, so the ranking stays unpolled.

## R-3 Poll cost and the unit budget

- **Decision (revised after the post-plan review):** use weighted units (plan D-2), not a step count.
  A step can build a 3,600-entry timeset, drain a gap window or rank a period, so counting steps
  doesn't bound the work between polls. `pollUnits` starts at 4,096. WP01 measures the cost per unit
  on the slowest forms: timeset rebuilding, `iterInfo.rebuild`, BYSETPOS ranking in a gap zone, and
  the pending drain. It sets `pollUnits` so that the work between two polls stays under 1 ms, and
  records the numbers here.
- **Rationale:** a non-blocking receive costs tens of nanoseconds. At one poll per 4,096 units the
  overhead stays well under NFR-003's 5%, and weighting makes the latency bound real.
- **Alternatives considered:**
  - Calling `ctx.Err()` at each step takes a mutex, which is costlier.
  - Polling `time.Now()` against a deadline doesn't cover cancellation.
  - Counting steps, the first design, fails on the HOURLY-with-every-minute-and-second case Codex
    found.

## R-4 Latched outcome and linearization

- **Decision:** plan D-1's rule: known exhaustion wins, then a forced poll, then generation with
  weighted polls, then a delivery check. The first terminal event latches.
- **Rationale:** FR-003. Using the generator's `finished` flag alone would leak buffered values,
  because `finished` can be set with values still in `remain`. Latching only on a false `Next` would
  let a cancellation after COUNT=1's occurrence report an error.

## R-5 What a stop does to buffered state

- **Decision:** a stop clears `remain` (storage and backup) and `pending`, and sets `finished`. COUNT
  accounting is iterator-local, so nothing outside the stopped iterator can observe it.

## R-6 Struct size

- **Measured by the reviewer (linux/amd64):** `rIterator` is 688 bytes, in the 704-byte allocation
  class. Five inline fields (about 56 bytes) would move it to the 768-byte class and slow every legacy
  iterator, as M2 measured. **Decision:** one pointer (696 bytes). WP01 asserts the size class with
  `unsafe.Sizeof` in a test.

## R-7 One-time costs not polled

- A Set's construction-time preprocessing of its RDATE and EXDATE lists (copying, classifying DATE
  EXDATEs into the civil-date map, sorting) is linear or n log n in caller data. Round 2, finding 3
  named the classification loop explicitly.
- Sorting a Set's RDATE and EXDATE lists at construction is n log n in caller data. A million
  reverse-ordered dates take about 100 ms. Polling inside `sort.Sort` would need a custom sort for an
  exotic input. **Decision:** exclude it from NFR-001, say so in the doc comment, and poll right after
  it (guardrail 5).
- `between` appending to a large result: growing a slice copies it, and the runtime can't be
  interrupted. **Decision:** exclude it from NFR-001 and document it. A caller with a deadline and a
  huge window should iterate instead.

## R-8 Finite steps measured, not charged (round 2, findings 4 and 5)

WP01 records two measurements here, each against a 1 ms limit:
- the worst BYSETPOS selection: all 732 signed positions, a dense YEARLY timeset, in
  America/New_York and Pacific/Apia;
- cursor normalization for DAILY INTERVAL=2900000 from 2026.

If either exceeds the limit, D-2 adds a charge at that site.
