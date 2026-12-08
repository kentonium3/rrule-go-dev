# Work Packages: Crashes and races (public #27, #28)

**Inputs:**
- `spec.md` (including the D6 and post-plan clarifications);
- `plan.md` (D-1, D-1a, D-2 to D-4, the test plan, the golden comparison and benchmarks);
- `research.md` (R-1 to R-8), `data-model.md` and `quickstart.md`;
- `reviews/post-plan-review-1.md`.

**Tests**: required by the spec (NFR-001 to NFR-003) and the charter (RRULE-002), and red first.

**Organization**: two work packages, one per issue (spec C-004).
- **WP01 fixes year 0 (#27).** It owns `rrule.go` and builds the golden harness.
- **WP02 stops iteration mutating the rule or set (#28).** It owns `rruleset.go` and depends on
  WP01, so the shared files change in sequence.
- **Out-of-map edits.** Each package makes one small, recorded edit to a file the other owns:
  - WP01 changes the zero-instant deduplication check in `Set.Iterator`;
  - WP02 removes the `RRule.len` write and the field from `rrule.go`, and adds its `CHANGELOG.md`
    entry.

## Subtask Format: `[Txxx] [P?] Description`

- **[P]** marks a subtask safe to run in parallel with others (different files).
- Subtask completion is recorded with `spec-kitty agent tasks mark-status`, not by editing rows.

---

## Work Package WP01: Year-0 iteration (Priority: P1) 🎯 MVP

**Goal**: implement plan D-1 and D-1a. A year-0 DTSTART iterates correctly for every frequency;
iterator-local flags replace the zero-time sentinels; the R-7 limit is documented; and the golden
harness exists and passes.
**Independent test**: `go test ./...` with `rrule_year0_test.go`, red on v1.11.0 first; the
golden comparison in `docs/repro/10-crashes-and-races/`.
**Prompt**: `tasks/WP01-year-0-iteration.md`

### Included Subtasks

T001 Red tests: the brief's four rows with exact dates, the same rules built with `NewRRule`, and a run from year 0 into year 1 and later (WP01)
T002 Fix: an unexported `built` flag in `iterInfo`; the year branch runs when not built or the year changed (WP01)
T003 Zero-instant sentinels: `haveLast` in `rIterator`'s order check and in `Set.Iterator`'s deduplication (out-of-map edit to `rruleset.go`), with red crossing tests through both paths (WP01)
T004 Year-2000 reference comparison over every FREQ and the BY parts (UTC, no BYEASTER, UNTIL translated, first 64 occurrences or until the rule ends); hand-computed BYEASTER dates; separate year-9999 horizon tests (WP01)
T005 [P] Fuzz: year-0 starts and the reference property in `rrule_fuzz_test.go`, run for 60 seconds (WP01)
T006 [P] Golden harness `docs/repro/10-crashes-and-races/`: comparator, `corpus-year0.json`, `overrides.json` with field-level expectations, sensitivity checks and README (WP01)
T007 [P] `docs/limitations.md` R-7 entry, and the #27 entry in `CHANGELOG.md` (WP01)
T008 Full gate set (test, race, vet, gofmt, a Go 1.16.15 run), the changelog check, and red/green evidence (WP01)

### Implementation Notes

- The `built` flag is the whole fix for the panic and the skip (R-1). Do not restructure `rebuild`.
- The reference comparison is a test technique only (D6). Keep it in test code.

### Parallel Opportunities

T005, T006 and T007 touch different files from T001 to T004.

### Dependencies

None.

### Risks & Mitigations

- **A reference comparison that passes vacuously** (for example, both sides empty). Assert that the
  year-0 side has at least one occurrence on every row. Run it on v1.11.0 to show it fails.
- **Changing output for years other than 0.** The golden comparison over all four existing corpora
  and the year-1, year-4 and year-400 controls guards against this.

---

## Work Package WP02: Iteration does not mutate (Priority: P2)

**Goal**: implement plan D-2 to D-4. Concurrent iteration of an unchanged RRule or Set is race-free;
the getters keep the caller's order; the guarantee is documented; and the benchmarks are within
budget.
**Independent test**: `go test -race ./...` with `rrule_concurrency_test.go`, which is red on v1.11.0
under the race detector; the set-order tests are red without it.
**Prompt**: `tasks/WP02-iteration-does-not-mutate.md`

### Included Subtasks

T009 Red concurrency tests: a barrier start, isolated expected fixtures, unsorted shared dates, a Set without an RRULE, a shared RRule iterated directly alongside its Set, and two Sets sharing one RRule (WP02)
T010 Red set-order tests: cloned snapshots of `GetRDate`, `GetExDate`, `Recurrence` and `String()` before and after `All`, `Between` and a partly consumed `Iterator`; an RRule's exported state unchanged after iterating to COUNT (WP02)
T011 Fix: `Set.Iterator` sorts copies of `rdate` and `exdate` (WP02)
T012 Fix: remove the `RRule.len` write and the field (out-of-map edit to `rrule.go`) (WP02)
T013 [P] Concurrency documentation: package comment in `doc.go` and `docs/usage.md`; #28 `CHANGELOG.md` entry (out-of-map edit) (WP02)
T014 [P] `BenchmarkSetIterator`, and an interleaved comparison with v1.11.0 for it and `BenchmarkIterator` (WP02)
T015 Rerun WP01's golden comparison on the combined tree; full gate set; evidence (WP02)

### Implementation Notes

- Sorting copies changes no occurrence (R-4). Any golden difference outside the listed year-0 rows
  is a bug.
- The documentation states what is safe and what needs the caller's lock, and links the
  quickstart's `RWMutex` pattern.

### Parallel Opportunities

T013 and T014 touch different files from T009 to T012.

### Dependencies

WP01: it owns `rrule.go`, and its harness is rerun here.

### Risks & Mitigations

- **A concurrency test that misses the race.** The expected results come from a separate fixture,
  and the shared fixture starts unsorted (post-plan review 1, finding 5). Show the test red on
  v1.11.0.
- **Iteration over the budget.** One copy per list per call to `Iterator`. Measure it (T014).
