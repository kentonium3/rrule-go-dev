# Data model: Stop an evaluation in progress

No persisted data. One iteration's lifecycle:

```
running --(Next returns false, no stop seen)--> ended    (err = nil, terminal)
running --(poll sees ctx done)--------------> stopped  (err = ctx.Err(), terminal; buffers cleared)
```

- **Invariant 1:** both end states are terminal, and `Next` returns false from then on.
- **Invariant 2:** the first end state wins. A cancellation after `ended` doesn't change `err`.
- **Invariant 3:** without a stop, the sequence of values equals `Iterator()`'s for the same rule or
  set.

Updated 2026-12-16 after the second post-plan review round: stop detection is shared, exhaustion
is local (plan D-1).

`stopSignal`, shared by a Set and its rule's iterator:

| Field | Meaning |
| --- | --- |
| `ctx` | the iteration's context, used for `Err()` |
| `done` | `ctx.Done()`; never nil (a nil `Done()` takes the no-signal path) |
| `units` | weighted work since the last budget poll |
| `stopped` | a stop was seen; terminal for every iterator sharing the signal |
| `err` | `ctx.Err()` at the stop |
| `hook` | tests only: called at each real poll with its site and whether it was forced |

On `rIterator`:

| Field | Meaning |
| --- | --- |
| `sig` | the shared `*stopSignal`, nil for `Iterator()` and the no-signal path |
| `ended` | this iterator ran out naturally; local, never shared |

The Set's closure keeps its own local `ended`.
