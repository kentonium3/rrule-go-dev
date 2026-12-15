# Data Model: UNTIL early stop in every time zone

No persistent data and no exported type changes. One private `rIterator` field is added: the cached
day profile `frontier()` last built, keyed by date.

- **Period start**: the cursor period's unfiltered civil start: January 1 (YEARLY), day 1 (MONTHLY),
  the cursor's day (WEEKLY, DAILY), plus the cursor's truncated clock (HOURLY, MINUTELY, SECONDLY).
  It is shared by `frontier()` and `pastUntil()`.
- **Lower bound** (`frontier()`): period start read as UTC, minus the larger offset of that day's
  profile.
- **Invariant**: `pastUntil()` is true only when the lower bound is strictly after `r.until`. Then
  no candidate of this or any later period can be emitted.
