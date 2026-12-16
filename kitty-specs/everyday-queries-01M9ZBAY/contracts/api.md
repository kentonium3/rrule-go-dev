# Contract: exported additions (v1.13.0)

Package `github.com/kentonium3/rrule-go`. Signed off by the lead on 2026-12-16 (C-002), with the
doc-comment changes recorded in the plan.

```go
// ErrUnbounded is returned by Count for a schedule with no COUNT or UNTIL, whose
// occurrences continue to the default horizon, about 290 years after DTSTART.
var ErrUnbounded = errors.New("schedule has no COUNT or UNTIL")

func (r *RRule) AfterN(dt time.Time, n int, inc bool) []time.Time
func (r *RRule) Count() (int, error)
func (r *RRule) Contains(dt time.Time) bool

func (set *Set) AfterN(dt time.Time, n int, inc bool) []time.Time
func (set *Set) Count() (int, error)
func (set *Set) Contains(dt time.Time) bool
```

| Call | Result | Equals on v1.12.2 code |
|------|--------|------------------------|
| `AfterN(dt, n, inc)`, n ≤ 0 | `[]time.Time{}`, no walk | — |
| `AfterN(dt, n, inc)`, n > 0 | up to n values, in order | the first value satisfying `After(dt, inc)`'s test and the iterator values after it, at most n |
| `Count()`, finite | count, nil | `len(All())` |
| `Count()`, not provably finite | 0, `ErrUnbounded`, no walk | — |
| `Contains(dt)` | bool | the first iterator value at or after dt exists and equals dt (`After(dt, true).Equal(dt)` except when dt is the zero time and nothing follows) |

Doc comments: see plan D-1 to D-3. Thread safety: as `All` and `After`, safe for concurrent use
on one value (iteration does not write to the rule or set, since v1.11.1).
