# Data Model: Next N, count and membership

No persistent data and no new types. One exported variable and six exported methods; no field
is added to `RRule`, `Set` or the iterator.

- **ErrUnbounded** (`error`): returned by `Count` with 0 for a schedule that is not provably
  finite.
- **Provably finite**: rule — its built state has COUNT > 0 or an UNTIL other than the default
  horizon (`r.count > 0 || r.until != r.dtstart.Add(1<<63-1)`); set — no RRULE, or a finite RRULE.
- **Occurrence**: a value of the type's `Iterator()`. Every method is defined on that sequence:
  - `AfterN(dt, n, inc)`: the first value v with `inc && !v.Before(dt) || !inc && v.After(dt)`,
    and the values after it, at most n.
  - `Count()`: the number of values.
  - `Contains(dt)`: the first value v with `!v.Before(dt)` exists and `v.Equal(dt)`.
- **Invariant**: no existing method, iterator or output changes.
