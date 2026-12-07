# Data Model: DST gap instances per RFC 5545 Erratum 4271

No persisted data or exported types change. These are the unexported values the design relies on.

## Candidate (existing)

A wall-clock date and time in DTSTART's location, produced by frequency, interval and BY-parts:
`civilFields` and a day's clock in seconds.

## Day profile — `civilDay` (existing)

Fields: date, location, midnight (UTC seconds), `before`/`after` offsets, `gapStart`/`gapEnd`
(clock seconds; empty when `gapStart >= gapEnd`).

- **Invariant**: `before == after` means no transition that day; UTC always takes this branch.

## Resolved instance (changed)

`resolve(clock)` returns an instant and a `shifted` flag.

| Candidate clock | Instant | shifted |
|---|---|---|
| exists once | the only matching instant | false |
| occurs twice (fall-back) | the earlier instant (§3.3.5) | false |
| in `[gapStart, gapEnd)` (spring-forward) | `midnight + clock − before` (§3.3.5, Erratum 4271) | true |

- **Invariant**: resolution never fails for a calendar-valid date. Invalid dates are removed
  earlier by the day masks and never reach `resolve`.
- **Invariant**: a gap DTSTART's nominal clock resolves to exactly `r.dtstart` (the same formula
  as `civilFields.explicit`). The anchor shortcut stays, and is flagged `shifted` in a gap, because
  it also keeps an explicit later-fold DTSTART authoritative.

## Pending buffer (new) — `rIterator.pending`

A sorted, duplicate-free slice of shifted instants not yet released.

- **Insert**: a shifted instance, unless the same instant is already pending.
- **Release before a nominal instance N**: all pending instants `< N`, in order. A pending instant
  `== N` is dropped as a duplicate.
- **Release frontier at each period end**: all pending instants earlier than
  `L` = `S` − `max(before, after)` of `S`'s day profile, where `S` is the unfiltered start of the
  period actually generated next (after INTERVAL and WKST alignment, truncated for sub-daily).
- **Finish**: COUNT exhausted or UNTIL passed → discard; generation exhausted → drain in order
  through `emit`, then finish. Finishing is irreversible.
- **Invariant**: every instant reaches `emit` in strictly ascending order, so `emit`'s
  DTSTART, UNTIL, COUNT and uniqueness checks apply to the true chronological sequence.
- **Bound**: the rule's candidates inside one gap window (at most gap-seconds ÷ INTERVAL); the
  frontier stops it growing across periods, even for gap-only selectors.

## Period rank space for BYSETPOS (changed)

- **Regular day**: `len(timeset)` ranks, resolved on demand (unchanged fast path).
- **Gap segment**: the gap day, plus every selected same-period day whose resolved instant range
  overlaps its shifted range (the next day for a late-evening gap such as America/Nuuk, or for a
  whole-day skip such as Apia 2011-12-30), merged into one explicit sorted, duplicate-free list;
  its rank count is the list length. The period total is computed after merging.
- **Invariant**: a duplicate never takes a position (decision DM-01M97QFM33KZ2FC3GK7DQRRS7K).
