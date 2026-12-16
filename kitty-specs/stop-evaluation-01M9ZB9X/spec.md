# Mission Specification: Stop an evaluation in progress

**Mission Branch**: `kitty/mission-stop-evaluation-01M9ZB9X` (lands in `feat/cancellation`)
**Created**: 2026-12-16
**Status**: Draft
**Input**: Brief `docs/issues/17-cancellation.md`. Public issue kentonium3/rrule-go#38, whose
submitter accepted the four default design answers on 2026-12-15. Outcome `rrule-go/v1.13.0`,
mission M1 (outcomes O1 and O5).

## Intent Summary (confirmed 2026-12-16)

The rrule-library lead extracted the requirement set below from the brief. Kent delegated its
confirmation to the lead and the independent review protocol on 2026-12-16: the post-plan Codex
review is the independent check on these requirements.

A Go service, typically a calendar dashboard, expands recurring events (an `RRule`, or more often a
`Set` with RDATE and EXDATE) into a visible range. When the user changes the range or closes the
view, the refresh is superseded and its work should stop. Today the caller can stop only between
occurrences, and one `Next`, `Between`, `Before` or `After` call can spend seconds searching a sparse
rule before it returns anything.

After this mission, the caller passes a `context.Context` to an opt-in iterator or window query and
cancels it. The evaluation stops promptly, even in the middle of a long search, and the caller can
tell a stop apart from the natural end of the schedule. Nothing about the existing methods changes.

The rule that must always hold: without cancellation, the new calls return exactly what `Iterator`
and `Between` return. Once stopped, an iteration is terminal and emits nothing more. Its outcome is
fixed at the moment it happens.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A superseded refresh stops promptly (Priority: P1)

A dashboard iterates a `Set` through `IteratorContext(ctx)`. The set's rule is sparse, for example a
MINUTELY rule with BYMONTH and BYEASTER that matches a few times a year. The user changes the range
and the dashboard cancels `ctx` while one `Next` call is still searching.

**Why this priority**: it is the reported need (#38) and the submitter's only call.

**Independent Test**: cancel from another goroutine while `Next` searches a sparse rule. Measure the
time from cancellation until `Next` returns, and check the error function.

**Acceptance Scenarios**:

1. **Given** a sparse rule whose next occurrence takes seconds to find, **When** the context is
   cancelled during `Next`, **Then** `Next` returns false within the NFR-001 latency and the error
   function returns `context.Canceled`.
2. **Given** a stopped iterator, **When** `Next` is called again, **Then** it returns false every
   time, and the error is unchanged.
3. **Given** a set with RDATE and several EXDATEs, where the search is spent skipping EXDATE matches,
   **When** the context is cancelled, **Then** the stop takes effect inside that loop.
4. **Given** an iterator that has occurrences buffered internally, **When** the context is cancelled
   between two `Next` calls, **Then** the next `Next` returns false and nothing buffered is emitted.

---

### User Story 2 - A window query with a deadline (Priority: P1)

A service calls `BetweenContext(ctx, after, before, inc)` for a window far from DTSTART, with a
deadline on `ctx`.

**Why this priority**: `Between` walks from DTSTART inside one call, so without this the caller has
no stop point at all.

**Independent Test**: run a dense rule's window decades after DTSTART with a short deadline.

**Acceptance Scenarios**:

1. **Given** a deadline shorter than the query takes, **When** `BetweenContext` runs, **Then** it
   returns `context.DeadlineExceeded` within the NFR-001 latency of the deadline. The partial list it
   returns is documented as not a valid answer.
2. **Given** a context that is never cancelled, **When** `BetweenContext` runs, **Then** it returns
   exactly what `Between` returns, and a nil error.

---

### User Story 3 - A finished iteration stays finished (Priority: P2)

A caller drains `IteratorContext` to the natural end of the schedule, and cancels the context
afterwards as part of cleanup.

**Why this priority**: the caller uses the error to decide whether to discard the result. A late
cancellation must not discard a complete one.

**Acceptance Scenarios**:

1. **Given** an iteration that reached the end of the schedule, **When** the context is cancelled
   later, **Then** the error function still returns nil.
2. **Given** a context that is already done, **When** `IteratorContext` or `BetweenContext` is
   called, **Then** the iterator yields nothing, or `BetweenContext` returns at once, and the error
   is the context's error.

---

### User Story 4 - Nothing a caller sees changes (Priority: P1)

A service upgrades from v1.12.2 and never calls the new methods. Every rule and set gives the same
occurrences, in the same order, at the same cost.

**Acceptance Scenarios**:

1. **Given** any rule in the comparator corpus, **When** it is evaluated with the existing methods,
   **Then** the output equals v1.12.2's byte for byte.
2. **Given** random rules and sets, **When** they are evaluated through `IteratorContext` and
   `BetweenContext` with a context that is never cancelled, **Then** the results equal `Iterator` and
   `Between`.

### Edge Cases

- Cancellation inside the expansion of one dense period (the advisory's dense rule,
  GHSA-3v97-p5xq-873w), during a long period loop of a sparse sub-daily rule, and inside the Set's
  EXDATE-skipping and merge loops.
- A COUNT rule stopped part-way: no later call observes a half-advanced count, and nothing more is
  emitted.
- DST gap instants pending release (`pending`) when the stop happens: they are dropped, not emitted.
- Several goroutines each calling `IteratorContext` on one `RRule` or `Set`, with different contexts,
  some cancelled.
- A context whose `Done()` is nil (`context.Background()`): no polling cost beyond a nil check.
- The submitter's two rules (SECONDLY;INTERVAL=2;BYSECOND=1 over January 2026, and
  DAILY;BYMONTH=2;BYMONTHDAY=30) as regression benchmarks; both already end in milliseconds.
- A Set with no RRULE (RDATEs only), and a Set whose rule stops while the Set primes its first
  occurrence during construction.
- A `nil` context: `IteratorContext` and `BetweenContext` panic, as the standard library does for
  a nil context. The doc comments say so.
- The error function is read after `Next` has returned false, from the goroutine that owns the
  iterator. An iterator is not shared between goroutines, as with `Iterator()` today.
- Repeated values in BY lists (FR-009), and a sparse HOURLY rule with every BYMINUTE and BYSECOND,
  whose timeset is rebuilt every period.
- `BetweenContext` with `after` later than `before`, and with `inc` both ways.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Context-aware iterator | As a caller, I want `IteratorContext(ctx)` on `*RRule` and `*Set`, returning a `Next` and an error function, whose `Next` yields exactly what `Iterator()` yields until `ctx` is done. | High | Open | [build] | no |
| FR-002 | Terminal stop | As a caller, I want `Next` to return false for good once `ctx` is done, including for occurrences already buffered, and the error function to return `ctx.Err()`. | High | Open | [build] | no |
| FR-003 | Outcome latched | As a caller, I want the outcome fixed by the first terminal event. Once `Next` has returned false because the schedule ended, or the iterator already knows it has nothing left (for example COUNT=1 after its one occurrence), the error stays nil even if `ctx` is cancelled later. Once a stop is seen, it stays `ctx.Err()`. A cancellation that races a `Next` call resolves by one rule (plan D-1): the call returns a value only if its last check found `ctx` not done. | High | Open | [build] | no — tests cancel after exhaustion, after a COUNT=1 occurrence, and at an exact poll through a test hook |
| FR-004 | Window query with context | As a caller, I want `BetweenContext(ctx, after, before, inc)` on `*RRule` and `*Set`, which returns what `Between` returns when not stopped, and `ctx.Err()` when stopped. | High | Open | [build] | no |
| FR-005 | Stop inside a long search | As a caller, I want the context checked after a bounded amount of internal work, including inside one period's search, one period's expansion and the Set's merge and EXDATE loops, so that a stop takes effect while a sparse rule is still searching. | High | Open | [build] | no — a cancelled `Next` on a rule whose next occurrence is seconds away must return within NFR-001 |
| FR-006 | Already-done context | As a caller, I want a context that is already done to yield nothing, with the context's error. | Medium | Open | [build] | no |
| FR-007 | Concurrent use | As a caller, I want `IteratorContext` and `BetweenContext` on one `RRule` or `Set` from several goroutines to be race-free, as `Iterator` is since v1.11.1. | High | Open | [ratchet] | yes — paired with the FR-001 tests run under `-race` with concurrent callers on one value |
| FR-009 | Duplicate BY values bounded | As a service evaluating untrusted rules, I want repeated values in a BY list (for example a million `BYYEARDAY=366`) to cost what one value costs, so that one generation step stays bounded and a stop takes effect. Output and `String()` are unchanged. | High | Open | [build] | no — a test times a rule with 100,000 repeated values against the same rule with one |
| FR-008 | Existing methods unchanged | As a caller upgrading from v1.12.2, I want every existing method to return byte-identical output. | High | Open | [ratchet] | yes — paired with a positive control: a mutant that cancels after K occurrences must fail the uncancelled differential |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Stop latency | After cancellation, an in-progress `Next` or `BetweenContext` returns within 10 ms on every benchmark rule (linux/amd64, measured as in plan D-6), where v1.12.2 would keep searching for seconds or longer. The bound holds for the generation work between polls, which is accounted in weighted units (plan D-2). Two one-time costs proportional to caller data are excluded, and the doc comments say so: sorting a Set's RDATE and EXDATE lists when the iterator is built, and `BetweenContext` copying a result slice it has already collected. | Performance | High | Open |
| NFR-002 | No cost to existing calls | `Iterator()` and the existing methods show no regression beyond 2% (benchstat, `-count=10`) against v1.12.2 on the benchmark set. | Performance | High | Open |
| NFR-003 | Small cost when not cancelled | `IteratorContext` with a context that is never cancelled is at most 5% slower than `Iterator()` on the benchmark set when draining (geomean, and on each draining rule). On short calls that include construction and return about 30 values or fewer, it is at most 10% or 150 ns per call slower, whichever is larger. (Lead ruling 2026-12-16, plan D-6 decision record: the per-value delivery check FR-002 requires costs about 8 ns per value and cannot be amortized.) **Restated 2026-12-16 (plan D-6, second decision record):** at most about 300 ns per call, plus 10 ns per value delivered or walked, plus 5% on searches that deliver nothing. | Performance | High | Open |
| NFR-004 | Quality gates | `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty) and the suite on Go 1.16.15 pass; `FuzzIterate` and `FuzzIterateZoned` run 60 s each with no failure. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Additive API | The exported additions are `IteratorContext` and `BetweenContext` on `*RRule` and `*Set`, each justified in the plan. No new exported types, no new dependencies (`context` is standard library), and Go 1.16 remains the minimum. | Technical | High | Open |
| C-002 | Golden baseline | The golden comparator passes against v1.12.2 with no listed differences. | Technical | High | Open |
| C-003 | Scope | No public work-unit budget, and no context variants of `After`, `Before` or `All` (the #38 submitter uses only the iterator and window query). No change to iteration semantics. | Scope | High | Open |
| C-004 | Independent review | The implementer is Claude Opus 5.5, the rrule-library lead. Codex (gpt-6.1-sol, read-only) runs the post-plan review, each work-package review and the post-merge review. Each record names the models and the date. | Process | High | Open |
| C-005 | Delivery | `CHANGELOG.md` gets an Unreleased "Added" entry linking #38, and `go run ./tools/changelog check` passes. Delivery is a dev PR to `main` from `feat/cancellation`; no tag or public action. Feature-matrix rows wait for the release step, with the exact edits recorded in the brief. | Process | Medium | Open |

### Key Entities

- **Stop**: the iteration ends because its context is done; terminal, with the context's error.
- **Exhaustion**: the iteration ends because the schedule has no more occurrences; terminal, with a
  nil error.
- **Bounded work**: an internal amount of generation work after which the context is checked; not
  part of the API.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A cancelled evaluation of a sparse rule returns within 10 ms instead of continuing for seconds — [build] · no-op passable: no
- **SC-002**: Uncancelled context calls equal the existing calls on every differential case, and the positive control reports a difference — [ratchet] · no-op passable: no
- **SC-003**: Existing calls are within 2% of v1.12.2 — [ratchet] · no-op passable: yes — paired with SC-001 on the same benchmark rules

## Assumptions

- A check every bounded amount of work, with a cheap non-blocking poll, costs well under 5% on dense
  rules. The plan picks the unit and measures it.
- The submitter's two example rules already end in milliseconds since earlier fixes; they are kept
  as regression benchmarks, not as slow cases.

## Out of Scope

- Context variants of `After`, `Before`, `All`, and of M3's `AfterN`, `Count` and `Contains`.
- Starting `Between` near its window instead of at DTSTART (#41).
- Any public port, tag or release.
