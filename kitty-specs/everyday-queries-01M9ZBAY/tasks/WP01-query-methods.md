---
work_package_id: WP01
title: Next N, count and membership on RRule and Set
dependencies: []
requirement_refs:
- FR-001
- FR-006
- C-001
- C-005
- FR-002
- FR-003
- FR-004
- FR-005
- C-002
- C-003
- C-004
planning_base_branch: feat/everyday-queries
merge_target_branch: feat/everyday-queries
branch_strategy: Planning artifacts for this mission were generated on feat/everyday-queries. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/everyday-queries unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
phase: Phase 1 - API
history:
- at: '2026-12-16T12:05:38Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: util.go
create_intent:
- rrule_query_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- util.go
- rrule.go
- rruleset.go
- rrule_query_test.go
- CHANGELOG.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP01 – Next N, count and membership on RRule and Set

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md`, `plan.md` (D-1 to D-5, test plan), `research.md` (R-1 to R-8),
  `data-model.md`, `contracts/api.md` and `reviews/post-plan.md`;
- the brief `docs/issues/16-everyday-queries.md`.

---

## Objective

Add the API the lead signed off on 2026-12-16, on `*RRule` and `*Set`:

```go
var ErrUnbounded = errors.New("schedule has no COUNT or UNTIL")

func (r *RRule) AfterN(dt time.Time, n int, inc bool) []time.Time
func (r *RRule) Count() (int, error)
func (r *RRule) Contains(dt time.Time) bool
func (set *Set) AfterN(dt time.Time, n int, inc bool) []time.Time
func (set *Set) Count() (int, error)
func (set *Set) Contains(dt time.Time) bool
```

Each answer equals a composition on v1.12.2 code: `AfterN` the first value passing `After(dt,
inc)`'s test plus the iterator values after it, at most n; `Count` `len(All())`; `Contains` "the
first iterator value at or after dt exists and equals dt". Nothing existing changes.

## Context & Constraints

- **Do not edit** `rIterator`, `Set.Iterator`, `all`, `between`, `before` or `after` (C-001): M1
  (#38) edits `rrule.go` and `rruleset.go` too. Add code beside them.
- `util.go` already has `contains([]int, int) bool`. The new helpers are `afterN`,
  `countOccurrences` and `isOccurrence`.
- Go 1.16: no generics, no `min` builtin, no `math.MaxInt` (use `math.MaxInt32` in tests).
- Public repository: no session IDs, bus content or home paths in code, tests or commits.
- Conventional Commits, scoped `git add` (`spec-kitty safe-commit`), never force-push or stash.
- Implementer: Claude Opus 5.5. Reviewer: Codex gpt-6.1-sol, read-only (C-004).

## Branch Strategy

Planning branch `kitty/mission-everyday-queries-01M9ZBAY`; final merge target
`feat/everyday-queries`. Execution worktrees are allocated per computed lane from `lanes.json`;
in this `single_branch` mission the WP runs in the repository-root checkout. Commit the WP's work
yourself before moving it to `for_review`.

Implementation command:

```bash
spec-kitty agent action implement WP01 --agent claude --mission everyday-queries-01M9ZBAY
```

## Subtasks & Detailed Guidance

Write T001 to T004 first in `rrule_query_test.go` (package `rrule`, so tests can use the private
helpers). Run them on the tree before T005 and T006: they must fail to compile (red), which
proves they call new API. Record the red run's output summary for the review note.

### Subtask T001 – Red tests: `AfterN`

**Purpose**: pin FR-001 and the inc semantics.

Cases (table-driven; compare with a reference computed in the test from `Iterator()`: skip with
`after`'s test, then take n):
1. DAILY UTC rule, COUNT=10. `AfterN(t, 3, false)` where t is the 2nd occurrence → occurrences
   3, 4, 5. With inc true → 2, 3, 4.
2. t between occurrences: inc makes no difference.
3. t before DTSTART → the first n.
4. n = 0 and n = −1 → `[]time.Time{}` (non-nil, length 0).
5. n larger than what remains (COUNT=10, t at the 8th, n = 5, inc true) → 3 values.
6. t after the last occurrence → empty non-nil.
7. Large n: `AfterN(t, math.MaxInt32, false)` on COUNT=10 returns ≤ 10 values and its capacity is
   at most 64 (`cap(result) <= 64`): the result must not be preallocated to n (the lead).
8. Set: rule DAILY COUNT=5 in America/New_York, an RDATE between two occurrences, an EXDATE on
   the 3rd, an RDATE equal to the 4th occurrence. `AfterN(dtstart, 10, true)` equals
   `set.All()`; `AfterN` from the RDATE with inc true starts at the RDATE.
9. A time in another location than DTSTART's (the same instant) behaves the same.

**Validation**: each case passes after T005/T006; the file does not build before.

### Subtask T002 – Red tests: `Count` and `ErrUnbounded`

**Purpose**: FR-002 to FR-004, through the public methods, over every construction path the
finiteness test depends on (post-plan finding 5).

For each case, the expected result is `len(r.All())` (or `len(set.All())`) with a nil error, or
0 with `errors.Is(err, ErrUnbounded)`:
1. `NewRRule` with COUNT=7; with UNTIL (UTC); with both, COUNT ending first and UNTIL ending
   first.
2. Parsed text, default and lenient modes: `COUNT=7`; `UNTIL=…Z`; floating UNTIL with a floating
   DTSTART; DATE UNTIL with a DATE DTSTART; lenient `COUNT=7;UNTIL=` decades away, which must
   return 7 within a time limit (run `Count` in a goroutine; fail after 2 s) — the lead's test.
3. Unbounded: no COUNT or UNTIL (`NewRRule` and parsed); lenient `COUNT=0` (if the parser accepts
   it) and a negative COUNT through `NewRRule` (clamped to 0, so unbounded).
4. Transitions: unbounded rule → `r.Until(u)` → bounded, count equals `len(All())`; then
   `r.Until(time.Time{})` → `ErrUnbounded`; `r.DTStart(d)` after `Until` keeps the bound.
5. Direct assignment without a rebuild: an unbounded rule with `r.OrigOptions.Count = 1` still
   returns `ErrUnbounded`; a COUNT=3 rule with `r.OrigOptions.Count = 0` still counts 3 (the
   built state rules, as for iteration).
6. The `empty` rule (`BYSECOND=60` only, lenient or as the parser allows): with COUNT → 0, nil;
   without → `ErrUnbounded`.
7. Sets: empty set → 0, nil; RDATE-only set (with a duplicate RDATE and an EXDATE on one RDATE)
   → equals `len(set.All())`; set with a bounded rule plus an RDATE equal to an occurrence →
   counted once; set with an unbounded rule → `ErrUnbounded`; a set holding a rule pointer
   that is then given an UNTIL through `r.Until(…)` → bounded count.

### Subtask T003 – Red tests: `Contains`

**Purpose**: FR-005, the zero-time pitfall, and the lead's set edges.

1. Each occurrence of a rule in America/New_York → true; the same instants given in UTC and in
   Asia/Tokyo → true; ±1 s → false; +500 ms → false.
2. Before DTSTART; after the last occurrence → false.
3. Zero time: an empty `Set` → `Contains(time.Time{})` false, while `After(time.Time{}, true)
   .Equal(time.Time{})` is true (assert both, to document the pitfall). A set whose only RDATE is
   `time.Time{}` → true.
4. Set: an instant that is both an RDATE and an EXDATE → false. A rule occurrence also given as an
   RDATE → true, and `Count` counts it once.
5. DATE EXDATE (parse a set with `EXDATE;VALUE=DATE:20270105`): each rule occurrence on
   2027-01-05 in DTSTART's location → false. The same instant as one of them, given as an RDATE
   in UTC so that its UTC date is 2027-01-06 (choose a rule occurrence at 23:00 New York time) →
   `Contains` true, matching `set.All()` (it is still yielded once). State in a comment that this
   is `Set.Iterator`'s rule (v1.12.0, D25 (b)) and that the methods inherit it (the lead,
   2026-12-16).
6. DST gap: a DAILY rule at 02:30 in America/New_York across 2027-03-14; the shifted instant
   (03:30 EDT) → true; it equals what `All()` yields for that day.
7. DST fold: an HOURLY rule across 2027-11-07 01:00–02:00 in New York; both 01:30 instants
   (EDT and EST) as `All()` yields them → true.
   *Corrected 2026-12-16 in implementation: `All()` yields 01:30 once, as EDT (RFC 5545
   section 3.3.5). The test queries both instants and requires `Contains` to match `All()`:
   EDT true, EST false.*

### Subtask T004 – Red tests: one walk and refusal before iterating

**Purpose**: NFR-001's "one walk" and post-plan finding 2.

1. A counting `Next` wrapper around `r.Iterator()`: `afterN(wrapped, t, 3, false)` with t the 4th
   occurrence calls it exactly 7 times (values 1–4 are read and skipped, since inc is false;
   5–7 are returned). `isOccurrence(wrapped, t)` with t
   the 4th occurrence → 4 calls; with t between the 4th and 5th → 5 calls.
2. Refusal before building an iterator: a `Set` whose rule is unbounded and sparse (for example
   `FREQ=SECONDLY;BYMONTH=2;BYMONTHDAY=30`, which never matches, with no UNTIL) — building
   `set.Iterator()` would scan for the first occurrence. `set.Count()` and `set.AfterN(t, 0,
   false)` must return within 50 ms (run in a goroutine with a timer). Do the same for the rule.
3. `countOccurrences` on a counting `Next` stops when the iterator does (COUNT=7 → 8 calls).

### Subtask T005 – Private helpers and `RRule.bounded`

**Purpose**: the single walk, shared by both types.

In `util.go`, after `after`:

```go
// afterN returns the first value of next that after would return, and up to n-1 values
// after it. n must be positive.
func afterN(next Next, dt time.Time, n int, inc bool) []time.Time {
	capacity := n
	if capacity > 64 {
		capacity = 64
	}
	result := make([]time.Time, 0, capacity)
	for len(result) < n {
		v, ok := next()
		if !ok {
			break
		}
		if len(result) == 0 && !(inc && !v.Before(dt) || !inc && v.After(dt)) {
			continue
		}
		result = append(result, v)
	}
	return result
}

// countOccurrences returns how many values next yields.
func countOccurrences(next Next) int { … }

// isOccurrence reports whether the first value of next at or after dt is dt.
func isOccurrence(next Next, dt time.Time) bool { … }
```

Note the skip test must match `after`'s exactly. Once the first value is taken, later values are
appended without the test (the iterator is ordered).

In `rrule.go`, a private method near `Iterator`:

```go
// bounded reports whether the rule's iteration ends at COUNT or an explicit UNTIL. buildRRule
// sets until to dtstart plus the largest Duration when no UNTIL is given; that default keeps a
// sub-second fraction, while an explicit UNTIL is whole seconds, so the two never coincide.
func (r *RRule) bounded() bool {
	return r.count > 0 || !r.until.Equal(r.dtstart.Add(time.Duration(1<<63-1)))
}
```

Check that claim in a test: for a rule with no UNTIL, `r.until.Nanosecond() != 0`.

### Subtask T006 – Exported API

**Purpose**: FR-001 to FR-005 with the signed-off doc comments, verbatim from `contracts/api.md`
and plan D-1 to D-3, with the lead's three changes (AfterN: "Times are compared at second
precision, as After does."; capacity capped at 64; Count: "To count under a deadline, iterate
and count." without naming `IteratorContext`).

- `ErrUnbounded` next to the other package-level declarations in `rrule.go` (import `errors`).
- `RRule.AfterN`, `Count`, `Contains` after `RRule.After`; `Set.AfterN`, `Count`, `Contains`
  after `Set.After`.
- `AfterN`: `if n <= 0 { return []time.Time{} }` **before** calling `Iterator()`.
- `Count`: `if !r.bounded() { return 0, ErrUnbounded }` before `Iterator()`. For a set:
  `if set.rrule != nil && !set.rrule.bounded()`.
- `Contains`: `return isOccurrence(r.Iterator(), dt)`.

### Subtask T007 – CHANGELOG

Under `## Unreleased`, `### Added`: one entry per issue or one combined entry, consumer-focused,
with public links ([#42], [#43], [#44] reference definitions as the file does), naming the
methods, `ErrUnbounded`, and that `Count` walks every occurrence. Run
`go run ./tools/changelog check`.

## Test Strategy

Red: `go test -run 'Query' .` fails to build before T005/T006. Green after. Then the full
`go test ./...`, `go vet ./...`, `gofmt -l .`. WP02 runs the full gate set.

## Definition of Done

- T001 to T004 pass; they did not build on the base tree (recorded).
- No edit to `rIterator`, `Set.Iterator`, `all`, `between`, `before`, `after`
  (`git diff` shows additions only in those files' regions).
- Doc comments match the signed-off text.
- `go test ./...`, `go vet ./...`, `gofmt -l .` clean; changelog check valid.
- Subtasks marked done with `spec-kitty agent tasks mark-status`.

## Risks

- An iterator built before the refusal check (T004 item 2 catches it).
- `afterN`'s skip test drifting from `after`'s (T001 compares with a reference loop).
- `bounded` derived from `OrigOptions` (T002 item 5 catches it).

## Reviewer Guidance

The reviewer is Codex (gpt-6.1-sol, read-only), a different vendor from the implementer. The
property: **each method equals its composition on v1.12.2 code, and nothing existing changes**.
Check:
1. No existing function body changed; additions only.
2. `AfterN` n ≤ 0 and `Count` unbounded return before any iterator is built.
3. `bounded` matches `buildRRule`'s default exactly, and the sub-second argument holds.
4. `afterN`'s skip test is `after`'s; the capacity cap holds.
5. Tests were red on the base tree and cover the lead's edges (COUNT before a far UNTIL; RDATE and
   EXDATE on one instant; RRULE and RDATE on one instant; DATE EXDATE by representation).
