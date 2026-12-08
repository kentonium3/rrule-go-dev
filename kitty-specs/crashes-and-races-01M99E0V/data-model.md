# Data model: what iteration may touch

No new types and no exported changes. This records the invariant the mission establishes.

| State | Owner | During iteration (v1.11.0) | During iteration (v1.11.1) |
|---|---|---|---|
| `RRule` options, `timeset`, `dtstart`, `until` | the rule | read | read |
| `RRule.len` (unexported) | the rule | written at COUNT/UNTIL | removed |
| `Set.rdate`, `Set.exdate` | the set | sorted in place | read (copied, then the copy is sorted) |
| `Set.rrule` | the set | read; its own iterator writes `len` | read |
| `iterInfo` year and month tables | each iterator | built per iterator; year 0 never built | built per iterator, including year 0 |
| "no previous occurrence" state (`Set.Iterator` dedup, `rIterator.last`) | each iterator | Go's zero time used as the sentinel | an explicit `haveLast` flag (R-8, added by post-plan review 1) |

**Invariant (FR-003 to FR-005):** iterating an `RRule` or `Set` writes only to state owned by the
iterator it created. So two iterations of the same unchanged value share no writable memory.

**Iterator year-table state:** `built` starts false. The first `rebuild(year, month)` builds the
year tables, whatever the year, and sets `built`. Later calls rebuild them only when the year
changes.
