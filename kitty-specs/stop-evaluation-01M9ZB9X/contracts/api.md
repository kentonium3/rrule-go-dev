# API contract: Stop an evaluation in progress

Four exported methods; no new types.

```go
// IteratorContext returns an iterator over the rule's occurrences that stops when ctx is done.
// Until then, next yields exactly what Iterator yields. Once ctx is done, next returns false from
// then on, and anything already computed is discarded. A call to next returns an occurrence only if
// ctx was not done when it last checked. err returns ctx.Err() if iteration stopped because ctx was
// done, and nil if the rule ran out of occurrences. The outcome is fixed when it happens: once next
// has returned false at the end of the rule, or the rule has nothing left, cancelling ctx doesn't
// change err. Call err after next returns false, from the goroutine that iterates; an iterator is
// not safe for concurrent use. ctx must not be nil.
func (r *RRule) IteratorContext(ctx context.Context) (next Next, err func() error)

// BetweenContext returns the occurrences between after and before, as Between does, stopping when
// ctx is done. If it stops, it returns ctx.Err(), and the occurrences returned with it are not a
// complete answer. Growing the result slice is not interrupted, so a very large window can take
// longer to stop; iterate with IteratorContext to bound that too. ctx must not be nil.
func (r *RRule) BetweenContext(ctx context.Context, after, before time.Time, inc bool) ([]time.Time, error)

// IteratorContext returns an iterator over the set's occurrences that stops when ctx is done, as
// RRule.IteratorContext does. The check also covers the work of skipping EXDATE matches and of
// finding the rule's first occurrence. Sorting the set's RDATE and EXDATE lists when the iterator is
// built is not interrupted.
func (set *Set) IteratorContext(ctx context.Context) (next Next, err func() error)

// BetweenContext returns the set's occurrences between after and before, as Between does,
// stopping when ctx is done, as RRule.BetweenContext does.
func (set *Set) BetweenContext(ctx context.Context, after, before time.Time, inc bool) ([]time.Time, error)
```

## Justification (AGENTS.md rule 3)

- **Why exported:** a caller cannot stop work inside one `Next` or `Between` call from outside, so
  this needs library support (#38).
- **Why these four:** the #38 submitter uses `*Set.IteratorContext` and window queries. `RRule`
  gets the same pair for symmetry: `Set` builds on `RRule`, and single-rule callers have the same
  need. `After`, `Before` and `All` get no variants because nobody asked for them, and a caller can
  build each from `IteratorContext`.
- **Why `(Next, func() error)`:** it keeps the existing `Next` type, so existing helper code works
  unchanged. A separate error function lets the caller distinguish a stop from exhaustion after the
  loop, which is the shape of `bufio.Scanner.Err`.
- **Why the `Context` suffix:** it follows Go convention (`net.Dialer.DialContext`,
  `database/sql.QueryContext`).

## Compatibility

All four methods are new, and no existing method's signature or behaviour changes. Go 1.16 has
`context`.

## Nil and background contexts

A nil `ctx` panics, as `http.NewRequestWithContext` and the `context` documentation expect of a
caller. A context whose `Done()` is nil (`context.Background()`, `context.TODO()`) takes the
no-signal path, with exactly `Iterator`'s cost, and `err` always returns nil.
