---
work_package_id: WP01
title: RRule.Clone and Set.Clone
dependencies: []
requirement_refs:
- FR-001
- FR-006
- NFR-002
- C-001
- C-005
- C-007
- FR-002
- FR-003
- FR-004
- FR-005
- C-002
- C-003
- C-004
planning_base_branch: feat/copy-without-sharing
merge_target_branch: feat/copy-without-sharing
branch_strategy: Planning artifacts for this mission were generated on feat/copy-without-sharing. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/copy-without-sharing unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
phase: Phase 1 - API
agent: claude
history:
- at: '2026-12-16T13:04:56Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: clone.go
create_intent:
- clone.go
- clone_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- clone.go
- clone_test.go
- doc.go
- CHANGELOG.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP01 – RRule.Clone and Set.Clone

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md`, `plan.md` (D-1 to D-6, the test plan, and the post-plan review
  dispositions, which take precedence over the test plan), `research.md`, `data-model.md`,
  `contracts/api.md` and `reviews/post-plan.md`;
- the brief `docs/issues/18-copy.md`.

---

## Objective

Add the API the lead signed off on 2026-12-16 (`contracts/api.md`), in a new file `clone.go`:

```go
func (r *RRule) Clone() *RRule
func (set *Set) Clone() *Set
```

Use the doc comments exactly as in `contracts/api.md` (gofmt may reflow nothing; keep the
wording). Add the `doc.go` paragraph from the same contract, after the setter paragraph. Add the
CHANGELOG entry. Write the tests first.

## Context & Constraints

- **Additive and local (C-001).** Touch no existing function: not `NewRRule`, `buildRRule`, the
  setters, `Set.Iterator` or `String`. M1 (#38) edits `rrule.go` and `rruleset.go` concurrently.
- **Public surface (the lead, 2026-12-16).** Independence tests judge only occurrences, `String()`,
  `OrigOptions`, `Options`, `GetRDate`, `GetExDate`, `GetDTStart`, `GetUntil`. Never assert whether
  `buildRRule` shares its argument's slices: M1 deduplicates BY lists into new slices. The one
  approved exception is the structural guard (T005).
- **Go 1.16**: no generics, no `slices`/`maps` packages, no `any` alias, no `atomic.Bool`.
- **Bounded occurrences**: every fixture has COUNT (≤ 40) or an UNTIL near DTSTART, so `All()` is
  cheap. Never drain a rule without one.
- Red first: run the new tests on the base tree and record that they fail (compile errors count).

## Branch Strategy

- Planning/base branch: `feat/copy-without-sharing`. Final merge target:
  `feat/copy-without-sharing`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Before starting: confirm `feat/copy-without-sharing` contains M3 (`git log --oneline
  feat/copy-without-sharing | grep -i everyday`). If not, stop and report: C-007 requires `main`
  with M3 merged into the target first.
- Implement with `spec-kitty agent action implement WP01 --agent claude --mission copy-without-sharing-01M9ZEP5`.

## Subtasks & Detailed Guidance

Put all tests in `clone_test.go` (package `rrule`). Start the file with small helpers:

```go
// ruleSnap records what the public surface shows of a rule.
type ruleSnap struct {
    all       []time.Time
    str       string
    orig, opt ROption // deep copies (cloneOptionsForTest), compared with reflect.DeepEqual
    dtstart, until time.Time
}
func snapRule(t *testing.T, r *RRule) ruleSnap
func (s ruleSnap) check(t *testing.T, label string, r *RRule) // fails with a diff
type setSnap struct { all []time.Time; str string; rdate, exdate []time.Time; rule *ruleSnap }
func snapSet(t *testing.T, s *Set) setSnap
```

The test's own deep copy of an `ROption` must be written independently of `cloneOptions` (copy
each slice by hand), or a bug in `cloneOptions` would hide in the snapshot. Compare times with
`Equal` and location name, and `String()` byte-for-byte.

### Subtask T001 – Red tests: rule independence, both directions

**Purpose**: FR-003 for rules, each named slice one table row (the lead asked that each is seen).

**Steps**:
1. Fixture: parse a rule that fills every option slice and has a floating DTSTART and UNTIL, e.g.
   `DTSTART:20270104T090000\nRRULE:FREQ=YEARLY;COUNT=20;BYSETPOS=1,-1;BYMONTH=1,2;BYMONTHDAY=4,5;BYYEARDAY=4,5;BYWEEKNO=1,2;BYDAY=MO,TU;BYHOUR=9,10;BYMINUTE=0,30;BYSECOND=0,15;WKST=SU`
   (use lenient parsing if a combination is non-conforming; BYEASTER needs a code-built rule:
   add a second fixture via `NewRRule` with `Byeaster: []int{0, 1}` and COUNT). Check the fixture
   actually yields occurrences, so a change is visible.
2. Table rows, one per slice name: `Bysetpos`, `Bymonth`, `Bymonthday`, `Byyearday`, `Byweekno`,
   `Byweekday`, `Byhour`, `Byminute`, `Bysecond`, `Byeaster`; each row has a func writing element
   0 of that slice in a given `ROption` to a different valid value (e.g. `Bymonth[0] = 7`,
   `Byweekday[0] = FR`).
3. For each row and each container (`OrigOptions`, `Options`) and each direction:
   - forward: `c := r.Clone()`; snapshot `r`; write into `c`'s slice; `r` must equal its snapshot.
   - reverse: fresh `r`, `c := r.Clone()`; snapshot `c`; write into `r`'s slice; `c` must equal its
     snapshot.
   Use `t.Run(fmt.Sprintf("%s/%s/%s", container, field, direction), ...)`.
4. Setters, both directions: `DTStart` (new value), `Until` (new value).
5. `Set.RRule` on the clone (disposition 5): a rule built in code with **zero**
   `OrigOptions.Dtstart` and COUNT, cloned; put the clone into a set that has a DTSTART
   (`set.DTStart(...)` first), so `Set.RRule` resets the clone's DTSTART. The original's
   `GetDTStart`, `All`, `String` are unchanged.
6. Divergent state (disposition 5): a rule whose `OrigOptions.Freq` and `Options.Bymonth` were
   reassigned after construction without a rebuild. The clone's `All()` equals the original's (not
   a rebuild's), and `GetUntil()` (the default horizon for a rule without UNTIL, compared, not
   iterated) is equal.

**Validation**: red on the base tree; on the finished code, every row passes; a shallow
`OrigOptions` copy fails at least the reverse rows (verified in WP02's mutant runner).

### Subtask T002 – Red tests: set independence

**Purpose**: FR-002, FR-003 for sets, including the append-capacity hazard.

**Steps**:
1. Fixture via `StrToRRuleSet`:
   ```
   DTSTART:20270104T090000
   RRULE:FREQ=WEEKLY;COUNT=8;BYDAY=MO,WE
   RDATE;VALUE=DATE:20270110
   RDATE;TZID=America/New_York:20270112T100000
   RDATE:20270114T100000,20270116T100000
   EXDATE;VALUE=DATE:20270111
   ```
   (adjust to what the parser accepts; the point is DATE and TZID RDATEs, a DATE EXDATE, several
   RDATEs so the parsed slice was grown by `append` and has spare capacity). Assert in the test
   that `cap(GetRDate()) > len(GetRDate())` on the original, or build such a set in code with
   `SetRDates` of a slice with spare capacity; fail the fixture if the condition does not hold.
2. Forward: `c := s.Clone()`, snapshot `s` (and its rule via `snapRule`). On `c` run each setter:
   `DTStart`, `RRule(otherRule)`, `RDate`, `ExDate`, `SetRDates`, `SetExDates`; write
   `c.GetRDate()[0]` and `c.GetExDate()[0]` to new values; change `c`'s rule via `DTStart`. After
   each, `s` and its rule equal their snapshots.
3. Competing appends (disposition 6): fresh `s`, `c := s.Clone()`; `s.RDate(a)`; `c.RDate(b)`;
   then `s.GetRDate()` must end in `a` and `c.GetRDate()` in `b`; `s.All()` contains `a` not `b`,
   and `c.All()` the reverse. Same for EXDATE. Also an empty non-nil RDATE list with spare capacity
   (`SetRDates(make([]time.Time, 0, 4))`).
4. Reverse: same steps applied to `s`, checking `c`.
5. Shared rule: `r` held by `s1` and `s2` (`s1.RRule(r)`, `s2.RRule(r)`); `c := s1.Clone()`; change
   `c`'s DTSTART and its rule. `r`, `s1` and `s2` are unchanged. Also check `c`'s rule is not `r`
   through behaviour: `r.DTStart(x)` afterwards does not change `c.All()`.

### Subtask T003 – Red tests: read-back, revision, example

**Purpose**: FR-004, FR-005; dispositions 1 and 4.

**Steps**:
1. Read-back table (rule): DTSTART/UNTIL pairs in UTC (`...Z`), floating, DATE (`VALUE=DATE`
   both), TZID, and TZID through `Parser{Resolver: ...}` with a name Go cannot load (map
   `"Custom/Zone"` to `time.FixedZone`). Also COUNT without UNTIL, and a code-built rule.
   `r.Clone().String() == r.String()` and `All()` equal.
2. Read-back table (set): each form for DTSTART, RDATE and EXDATE, parsed; plus a code-built set
   and one mixing parsed and `RDate`-added values. `Clone().String()` and `All()` equal.
3. Revision: for each rule form, `opt := r.Clone().OrigOptions; opt.Freq = WEEKLY;
   opt.Byweekday = []Weekday{MO, WE}; r2, err := NewRRule(opt)`; `r2.String()` has the same
   DTSTART line and UNTIL value text as `r.String()`; `r` unchanged (snapshot).
4. Boundaries (disposition 4), asserting the current behaviour so it is visible:
   - `opt.Dtstart` changed to another value: DTSTART written as code-built (form dropped);
   - same instant, different `*time.Location` pointer (`time.FixedZone` with the same offset): form
     dropped;
   - DATE rule revised to `HOURLY`: record `r2.String()` (DATE DTSTART with FREQ=HOURLY) and that
     `StrToRRule(r2.String())` fails in default mode; comment that this is an existing boundary
     listed in the brief's known limits.
5. Rule without DTSTART (disposition 1): `r, _ := NewRRule(ROption{Freq: DAILY, Count: 3})`.
   Assert `r.Clone().OrigOptions.Dtstart.IsZero()` (the clone keeps the zero, so `String()` stays
   equal), and that the documented recipe (`if opt.Dtstart.IsZero() { opt.Dtstart =
   r.GetDTStart() }`, then `NewRRule`) gives `GetDTStart()` and `All()` equal to `r`'s. Do not
   assert that omitting the line moves the start: within the same second it may not.
6. `ExampleRRule_Clone` in `clone_test.go`: floating DTSTART rule, clone, revise FREQ via the
   recipe, print `r.String()` and the revised `String()`; `// Output:` block.

### Subtask T004 – Red tests: running iterators and edge cases

**Purpose**: NFR-002 with barriers (disposition 8); spec edge cases.

**Steps**:
1. Rule: record `want := r.All()`. Start k = 4 goroutines; each `next := r.Iterator()`, takes 2
   values, signals `ready` (a `sync.WaitGroup`), waits on a `start` channel, then drains, collecting
   all values into its slot. Main: wait `ready`; `c := r.Clone()`; write into every slice of
   `c.OrigOptions` and `c.Options`; `c.DTStart`, `c.Until`; drain `c.Iterator()`; then
   `close(start)`; wait; each goroutine's sequence equals `want`.
2. Same for a set (`s.Iterator()`), mutating the clone with every set setter and through
   `c.GetRDate()[0] = ...`.
3. Run under `go test -race -run Clone ./...`; no race.
4. Edge cases: `(*RRule)(nil).Clone() == nil`; `(*Set)(nil).Clone() == nil`; a set with no RRULE
   (`&Set{}` plus RDATEs; and a parsed set with DTSTART and RDATE only); an empty `&Set{}`; a
   BYSECOND=60-only rule (lenient or code-built; `All()` empty both sides, `String()` equal); a
   clone of a clone; nil vs empty slices: an `ROption` with `Bymonth: nil` and `Byhour: []int{}`
   keeps `nil` and empty-non-nil respectively in both `OrigOptions` and `Options` of the clone
   (`reflect.DeepEqual` and explicit nil checks).

### Subtask T005 – Structural guard and pinned sharing

**Purpose**: the approved exception to public-surface testing; FR-006.

**Steps**:
1. `TestCloneStructuralGuard`: a table
   ```go
   var cloneFieldPolicy = map[string]map[string]string{ // type -> field -> "copy" | "share" | "value"
       "RRule":   {...}, "ROption": {...}, "Set": {...},
   }
   ```
   listing every field of the three types per `data-model.md`. Walk `reflect.TypeOf` of each type:
   - a field missing from the table fails with: `field <Type>.<name> (<kind>) is not classified
     for Clone: decide whether Clone copies or shares it, update clone.go, and add it to
     cloneFieldPolicy in clone_test.go`;
   - a reference-kind field (slice, map, pointer, interface, func, chan) classified `"value"` fails;
   - a table entry naming a field that no longer exists fails.
2. Same test, dynamic part: build a fixture where every `"copy"` slice of `RRule`, `ROption` (both
   containers) and `Set` is non-empty (YEARLY rule with all BY lists including `Byeaster` and
   `Bysetpos`, code-built so `bynweekday`/`bynmonthday` are populated, e.g. `Byweekday` with
   `MO.Nth(1)` and `Bymonthday` with `-1`; a set with RDATE/EXDATE parsed so the parsed lists are
   non-nil). For each `"copy"` field, via `reflect.ValueOf(x).Elem().FieldByName(name)`:
   - if the original is non-empty: `clone.Pointer() != orig.Pointer()` and `cap == len` on the clone;
   - if empty: nil-ness equal, `len == 0`, `cap == 0`.
   Fail if any `"copy"` field is empty in the fixture (so the guard cannot go vacuous): list them.
   `reflect.Value.Pointer` works on unexported fields (verified for Go 1.16 by the post-plan review).
3. `TestNewRRuleSharesOrigOptions`: `r` from `NewRRule` with `Bymonth: []int{1, 2}` and COUNT;
   `r2, _ := NewRRule(r.OrigOptions)`; `r2.OrigOptions.Bymonth[0] = 7`; assert
   `r.OrigOptions.Bymonth[0] == 7` and `strings.Contains(r.String(), "BYMONTH=7,2")`. Failure
   message: `NewRRule(r.OrigOptions) no longer shares r's option slices; this sharing is
   documented in doc.go (Clone paragraph). If the change is deliberate, update that paragraph,
   Clone's doc comment and this test.` This test passes on the base tree too: it pins, it is not red.

### Subtask T006 – `clone.go`

**Purpose**: the implementation (plan D-1, D-2; data-model.md).

**Steps**:
1. File header: package `rrule`, imports `time` only.
2. Helpers, each preserving nil and empty-non-nil, with cap == len:
   ```go
   func copyInts(s []int) []int {
       if s == nil { return nil }
       c := make([]int, len(s))
       copy(c, s)
       return c
   }
   ```
   and `copyWeekdays([]Weekday)`, `copyTimes([]time.Time)`, `copyParsed([]*parsedTime)`.
   `make([]T, 0)` for an empty non-nil input gives an empty non-nil result with cap 0 — correct.
3. `cloneOptions(o ROption) ROption`: copy the struct, then one line per slice (10 lines), one
   slice per line, so WP02's mutants can remove one line each. Comment that `parse` is shared
   because parse records are never mutated (research R-1).
4. `RRule.Clone`: nil check; `c := *r`; `c.OrigOptions = cloneOptions(r.OrigOptions)`;
   `c.Options = cloneOptions(r.Options)`; then one line per private slice (13 lines:
   `bysetpos`, `bymonth`, `bymonthday`, `bynmonthday`, `byyearday`, `byweekno`, `byweekday`,
   `bynweekday`, `byhour`, `byminute`, `bysecond`, `byeaster`, `timeset`); `return &c`.
5. `Set.Clone`: nil check; build `&Set{dtstart: set.dtstart, parsedStart: set.parsedStart, rrule:
   set.rrule.Clone(), rdate: copyTimes(set.rdate), exdate: copyTimes(set.exdate), rdateParsed:
   copyParsed(set.rdateParsed), exdateParsed: copyParsed(set.exdateParsed)}` — one field per
   line. A nil `set.rrule` gives nil via the nil-receiver check.
6. Doc comments verbatim from `contracts/api.md`.

**Validation**: all T001 to T005 tests green; `go vet`, `gofmt -l .` empty.

### Subtask T007 – `doc.go` and CHANGELOG

**Steps**:
1. `doc.go`: insert the contract's paragraph as a new paragraph after the one ending "A Set
   iterator copies the set's RDATE and EXDATE lists when it is created." — comment lines only.
2. `CHANGELOG.md` Unreleased → "Added": one entry, consumer-focused, linking
   `https://github.com/kentonium3/rrule-go/issues/45`: `RRule.Clone` and `Set.Clone` return
   independent copies that keep how dates were written; revise other options with
   `NewRRule(r.Clone().OrigOptions)` after editing; `NewRRule(r.OrigOptions)` shares slices with
   `r` (unchanged, now documented). Follow the style of the existing Added entries (M3's).
3. `go run ./tools/changelog check` passes.

## Test Strategy

Tests are required by the spec. Red first (record the base-tree failure output in the review
handoff), then green. Commands: `go test ./...`, `go test -race ./...`, `go vet ./...`,
`gofmt -l .`. Run `go test -count=3 -run Clone ./...` to catch order or timing flakiness.

## Definition of Done

- [ ] T001 to T005 written first and shown red (compile failure) on the base tree; T005's pin
      test passes on the base tree.
- [ ] `clone.go` matches plan D-1, D-2 and `data-model.md`; doc comments verbatim from the contract.
- [ ] `doc.go` gains only comment lines; no existing function changed (`git diff` shows only
      `clone.go`, `clone_test.go`, `doc.go` comments, `CHANGELOG.md`).
- [ ] `go test ./...`, `-race`, `vet`, `gofmt` clean; changelog check passes.
- [ ] Implementer and model recorded in the review handoff, with the date.

## Risks

- A snapshot helper that reuses `cloneOptions` hides its bugs: write it independently.
- A fixture whose slice is empty makes the guard vacuous: the guard fails on that.
- Race test goroutines finishing early: the barrier makes the clone happen mid-iteration.
- Assuming `buildRRule` aliasing: forbidden; judge by public behaviour.

## Reviewer Guidance

- Check each named slice appears as a T001 row in both containers and both directions.
- Check the competing-append test would fail with a shared `rdate` slice (reason it through, or
  try a local mutant).
- Check the guard's failure message names the field and the files to update.
- Check that no existing function body changed and that tests never assert `buildRRule`'s sharing.
