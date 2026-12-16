# Mission Specification: Next N, count and membership

**Mission Branch**: `kitty/mission-everyday-queries-01M9ZBAY` (lands in `feat/everyday-queries`)
**Created**: 2026-12-16
**Status**: Draft
**Input**: Brief `docs/issues/16-everyday-queries.md`. Public issues kentonium3/rrule-go#42, #43
and #44. Outcome `rrule-go/v1.13.0`, mission M3 (outcomes O3 and O5). Work request from the
rrule-library lead; the lead confirmed the requirement set on 2026-12-16, adding the cost note for
a long finite count and three set-membership edges.

## Intent Summary (confirmed by the rrule-library lead, 2026-12-16)

A Go developer using rrule-go holds a schedule, an `RRule` or a `Set`, and asks one of three
everyday questions: what are the next N occurrences after a time, how many occurrences does the
schedule have, and is this time an occurrence. Today the answers take enumeration code or extra
walks: N calls to `After`, `len(All())`, or `After(t, true).Equal(t)`.

After this mission each question has a direct method on both types. Each gives exactly the answer
of that composition on v1.12.2 code, from one walk. Counting a schedule that is not provably finite
is refused at once instead of walking to the default horizon. The rule that must always hold is
that nothing existing changes: every existing method and its output stay byte-identical to
v1.12.2.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Agenda: the next N occurrences (Priority: P1)

An agenda view shows the next 5 occurrences of a weekly meeting after now. The developer asks the
schedule for 5 occurrences after now, inclusive or not, and gets them in order from one walk. A
series that ends after 3 more meetings returns 3.

**Why this priority**: the most common query (#42); N `After` calls cost N walks.

**Independent Test**: compare the result with N successive values of one v1.12.2 iterator from the
first `After(t, inc)` value, and benchmark against N `After` calls.

**Acceptance Scenarios**:

1. **Given** a rule and a time t, **When** the next 5 after t are requested with inc false,
   **Then** the result equals the 5 occurrences that follow `After(t, false)`'s value, starting with
   it.
2. **Given** t is itself an occurrence, **When** inc is true, **Then** t is the first result; with
   inc false it is not.
3. **Given** a schedule with 3 occurrences after t, **When** 5 are requested, **Then** 3 are
   returned.
4. **Given** N of 0 or less, **When** requested, **Then** the result is empty and no walk happens.

---

### User Story 2 - Progress: how many occurrences (Priority: P1)

A course page shows "session 3 of 10". The developer asks a finite schedule for its count and gets
10 without building every occurrence. Asked of a schedule with no end, it gets an error at once.

**Why this priority**: #43; `len(All())` allocates every occurrence and does not end usefully
for an unbounded rule.

**Independent Test**: compare with `len(All())` on v1.12.2 code for finite schedules; check the
unbounded error returns without iterating.

**Acceptance Scenarios**:

1. **Given** a rule with COUNT=10, **When** counted, **Then** the answer is 10.
2. **Given** a rule with UNTIL, **When** counted, **Then** the answer equals `len(All())`.
3. **Given** a rule with COUNT=10 and an UNTIL decades away (lenient parsing), **When** counted,
   **Then** the answer is 10 and the count stops at the tenth occurrence, without walking to
   UNTIL.
4. **Given** a set with RDATEs, EXDATEs and an RDATE that duplicates a rule occurrence, **When**
   counted, **Then** the answer equals `len(Set.All())`: the duplicate once, excluded times not at
   all.
5. **Given** a rule, or a set whose rule, has neither COUNT nor UNTIL, **When** counted, **Then** an
   error is returned at once.

---

### User Story 3 - Validation: is this an occurrence (Priority: P2)

A user picks a date to move one meeting. The developer checks whether the chosen time is an
occurrence of the series before accepting it.

**Why this priority**: #44; less frequent than the other two, and `After(t, true).Equal(t)` already
works, at the same cost.

**Independent Test**: compare with `After(t, true).Equal(t)` on v1.12.2 code.

**Acceptance Scenarios**:

1. **Given** an occurrence t, in any location, **When** tested, **Then** true; one second later,
   false.
2. **Given** t with a sub-second part, **When** tested, **Then** false.
3. **Given** a set where t is both an RDATE and an EXDATE, **When** tested, **Then** false (EXDATE
   wins).
4. **Given** a set where the rule produces t and t is also an RDATE, **When** tested, **Then** true,
   and the set counts t once.
5. **Given** a set with a DATE EXDATE on a civil date, **When** a rule occurrence on that date is
   tested, **Then** false (the v1.12.0 rule: each occurrence is matched by its date in the
   location it is given in, so an RDATE for the same instant written on another date stays a
   member, as `All` returns it). *Wording made exact 2026-12-16 after the post-plan review.*
6. **Given** a rule occurrence whose local time falls in a DST gap, **When** the shifted instant is
   tested, **Then** true, as iteration yields it (RFC 5545 §3.3.5).

### Edge Cases

- Times before DTSTART, after the last occurrence, and the zero `time.Time`. Go's zero time,
  0001-01-01T00:00:00Z, can itself be an occurrence; `After` also returns it to mean "none", so
  the zero time is a member only when it is really an occurrence.
- DST folds: an occurrence at the earlier and at the later instant of a repeated hour.
  *Corrected 2026-12-16 after implementation (WP01; post-merge review): the iterator walks wall
  clock times, so a repeated wall time occurs once, at its earlier instant (RFC 5545 section
  3.3.5). The edge is that both instants are queried and the answers match `All()`; the later
  instant is not an occurrence.*
- COUNT and UNTIL together (lenient parsing): whichever ends the rule first.
- A rule that can never occur (BYSECOND=60 only): count 0, never a member, next N empty.
  *Corrected 2026-12-16 (analysis finding I1; post-merge review): count 0 when it has COUNT or
  UNTIL; without either, `Count` returns `ErrUnbounded`, as plan D-2 and the signed-off API say.*
- An empty set, and a set with RDATEs only.
- A time given in a different location from DTSTART's: instants are compared, not wall clocks.
- Very large N: the result holds only the occurrences that exist.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Next N after a time | As a developer, I want up to N occurrences after a time from an `RRule` or a `Set`, in order, with `After`'s `inc` meaning, fewer when the schedule ends, and an empty non-nil result without walking when N ≤ 0, so that an agenda needs one walk. It equals N successive values of one v1.12.2 iterator from the first `After(t, inc)` value on (#42). | High | Open | [build] | no — the method does not exist on v1.12.2 |
| FR-002 | Count a finite rule | As a developer, I want the number of occurrences of an `RRule` that has COUNT or UNTIL (set explicitly, not the default horizon), without keeping them, so that progress displays need no `All()`. It equals `len(All())`. A rule that can never occur counts 0. COUNT ends the walk at the COUNT-th occurrence even when UNTIL is far away (#43). | High | Open | [build] | no |
| FR-003 | Count a set | As a developer, I want the count of a `Set` per RFC 5545 §3.8.5.3: RDATEs added, EXDATEs removed (a DATE EXDATE by civil date), duplicates once. It equals `len(Set.All())`. A set is finite when it has no RRULE or its RRULE is finite; an empty or RDATE-only set is finite (#43). | High | Open | [build] | no |
| FR-004 | Unbounded count refused | As a developer, I want counting a schedule that is not provably finite to return an error at once, without iterating, so that a call never walks about 290 years of occurrences by accident. | High | Open | [build] | no — v1.12.2 has no such answer |
| FR-005 | Membership | As a developer, I want to know whether a time is an occurrence of an `RRule` or a `Set`, true exactly when the first value of a v1.12.2 iterator at or after the time equals it, which is `After(t, true).Equal(t)` except for one case: `After` returns the zero `time.Time` when nothing follows, so for t equal to the zero time and no occurrence at or after it the composition says true and the answer is false. Instants are compared at second precision in any location; EXDATE (a DATE EXDATE matches an occurrence by its date in the location it is given in; EXDATE beats RDATE) and DST-gap interpretation apply as in iteration; the walk stops at the first occurrence at or after the time, or at the end (#44). | High | Open | [build] | no |
| FR-006 | Existing behaviour unchanged | As a caller upgrading from v1.12.2, I want every existing method, its occurrences and `String()` output unchanged, so that the additions are safe. Comparator 12 passes with no listed differences; existing tests are unchanged. | High | Open | [ratchet] | yes — paired with FR-001 to FR-005, whose tests are red on v1.12.2 |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | One walk | Benchmarks on linux/amd64: next N with N = 50 takes at most 1.2× the time of one iterator walk to its last result, and at most a tenth of the time of 50 successive `After` calls on the same schedule; membership takes at most 1.1× `After(t, true)`. | Performance | High | Open |
| NFR-002 | Count keeps nothing | Count allocates nothing per occurrence beyond what draining `Iterator()` allocates (benchmark allocs/op equal to a drain of the same schedule); for a DAILY rule its allocations are the same at 100 and 10,000 occurrences, while `len(All())` grows. *Corrected 2026-12-16 in the plan phase (research R-7): the rule iterator itself allocates per period for some frequencies.* | Performance | High | Open |
| NFR-003 | Quality gates | `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty) and the suite on Go 1.16.15 pass; `FuzzIterate` and `FuzzIterateZoned` run 60 s each with no failure. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Additive and local | New exported methods on `*RRule` and `*Set`, plus private helpers beside the existing ones. No refactor of the rule iterator, `Set.Iterator` or the `all`/`between`/`before`/`after` helpers: M1 (#38) also edits `rrule.go` and `rruleset.go`, and M4 (#45) follows. | Technical | High | Open |
| C-002 | API sign-off | Each exported addition is justified in the plan (AGENTS.md rule 3); the lead signs off on names, signatures, doc comments and the unbounded-count answer before tasks. No context variants (M1 adds them). Count's doc comment states that it walks every occurrence, and points a caller with a deadline to iterating with M1's context-aware iterator. | Technical | High | Open |
| C-003 | Compatibility | Go 1.16 remains the minimum. No new dependency. RFC 5545 semantics unchanged. | Technical | High | Open |
| C-004 | Independent review | The implementer is Claude Opus 5.5. Codex (gpt-6.1-sol, read-only) runs the post-plan review, each work-package review and the post-merge review. A review by the lead (also Claude Opus 5.5) is degraded and recorded as such. Each review records models and date. | Process | High | Open |
| C-005 | No public action | No tag, release or push to the public repository; no issue-closing keywords in commits. Delivery is a dev PR to `main` of the development repository, which Kent merges. | Process | High | Open |
| C-006 | Changelog and features | `CHANGELOG.md` gets an Unreleased "Added" entry linking #42, #43 and #44, and `go run ./tools/changelog check` passes. The Querying rows of `docs/features.json` and the generated `docs/features.md` are updated where the generator supports it. | Process | Medium | Open |

### Key Entities

- **Schedule**: an `RRule`, or a `Set` (an optional RRULE plus RDATEs and EXDATEs).
- **Occurrence**: an instant the schedule's iterator yields.
- **Provably finite**: a rule whose iteration is bounded by COUNT or an explicit UNTIL, as the rule
  was last built (construction or a setter); a set whose RRULE, if any, is so.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Each new method equals its v1.12.2 composition on every differential case, 0 differences — [build] · no-op passable: no
- **SC-002**: An agenda of the next 50 occurrences costs one walk instead of 50 — [build] · no-op passable: no
- **SC-003**: Counting an unbounded schedule returns at once rather than walking about 290 years — [build] · no-op passable: no
- **SC-004**: Every existing call returns output identical to v1.12.2 — [ratchet] · no-op passable: yes — paired with SC-001

## Assumptions

- "One walk" means one pass of the existing iterator from DTSTART. Skipping ahead to the time
  would change shared iteration code and is out of scope; membership and next N therefore cost
  what one `After` call costs today, plus the returned occurrences.
- A finite count can still take long (a SECONDLY rule with UNTIL decades away). Count has no
  context variant; a caller with a deadline iterates with M1's context-aware iterator and counts.
- An RRULE with COUNT or UNTIL is finite in practice, as v1.12.2's iteration of it ends.

## Out of Scope

- Skipping ahead to a time instead of walking from DTSTART.
- Context variants of the new methods (M1, #38, adds `IteratorContext` and `BetweenContext`).
- Copying or revising a rule or set (M4, #45).
- Any public port, tag or release (the lead does the port at release time).
