# Data Model: UNTIL early stop in every time zone

No persistent data and no exported type changes. Private fields only (as built; updated 2026-12-15
after the post-merge review, replacing the planned cached day profile):

- `RRule.untilKey`: the civil key of UNTIL minus the 2-day margin, read as UTC, computed once in
  `buildRRule`. `pastUntil()` compares the period start's integer key with it before any time
  zone work.
- `rIterator.boundDay` and `rIterator.boundAt`: the date key and the midnight bound
  (`midnight − boundOffset`) `frontier()` last computed. `boundDay` fills existing padding, so the
  iterator keeps its allocation size class.

- **Period start**: the cursor period's unfiltered civil start: January 1 (YEARLY), day 1 (MONTHLY),
  the cursor's day (WEEKLY, DAILY), plus the cursor's truncated clock (HOURLY, MINUTELY, SECONDLY).
  It is shared by `frontier()` and `pastUntil()`.
- **Lower bound** (`frontier()`): period start read as UTC, minus the larger of the offsets one day
  before and two days after that date's midnight (`boundOffset`; zero for `time.UTC`).
- **Invariant**: `pastUntil()` is true only when the lower bound is strictly after `r.until`. Then
  no candidate of this or any later period can be emitted.
