# Implementation Plan: Copy or revise without sharing state

**Branch**: `kitty/mission-copy-without-sharing-01M9ZEP5` (lands in `feat/copy-without-sharing`) | **Date**: 2026-12-16 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/copy-without-sharing-01M9ZEP5/spec.md`; brief
`docs/issues/18-copy.md`.

## Summary

Two exported methods: `func (r *RRule) Clone() *RRule` and `func (set *Set) Clone() *Set` (#45).
Each copies the value and every slice it holds, exported and private, into new storage. Parse
records, locations and times are shared, because nothing changes them after creation (research
R-1). A set's clone holds a clone of its RRULE. Revision needs no new API: a caller clones, edits
the clone's `OrigOptions` and passes them to `NewRRule`, which keeps the parsed DTSTART and UNTIL
while those values are unchanged (D-3, research R-3). `NewRRule` and the setters do not change.
`doc.go` documents that `NewRRule(r.OrigOptions)` shares slices with `r`, names `Clone` as the safe
path, and a test pins the sharing (D-4). The code goes in a new file `clone.go`, away from M1's
edits to `rrule.go` and `rruleset.go`. The rest of the mission is evidence:
- red/green tests through the public surface;
- a structural guard that fails when a new reference field is not handled;
- a self-differential over random parsed rules and sets;
- a mutant runner that applies source mutants to `clone.go` and requires the tests to fail;
- benchmarks and gates.

## Technical Context

**Language/Version**: Go; `go.mod` says `go 1.16` (no generics, so one copy helper per element
type). Checked with Go 1.16.15 and the machine's Go 1.27.
**Primary Dependencies**: standard library only; no new dependency.
**Storage**: N/A
**Testing**: `go test`: new tests fail to compile on v1.12.2 code (red), and the mutant runner shows
the tests have teeth. Also `-race`, `go vet`, `gofmt -l .`, `FuzzIterate` and `FuzzIterateZoned`
for 60 s each, and the golden comparator `docs/repro/12-calendar-text-interop`. A new self-differential
`TestCloneDifferential` and a mutant runner `docs/repro/18-copy/main.go`. Benchmarks use benchstat.
**Target Platform**: any Go platform; measured on linux/amd64.
**Project Type**: single Go library.
**Performance Goals**: copying a rule costs at most 1.2× `NewRRule` on its options, and never
iterates (NFR-001).
**Constraints**: additive only (C-001); the lead signs off the exported surface (C-002); Go 1.16.
**Scale/Scope**: about 80 lines of library code in `clone.go`, one `doc.go` paragraph, tests, an
example, a repro program and docs.

## Charter Check

- RRULE-001 (compatibility; an exported addition needs a justification and a minor release): two
  exported methods, justified in D-5. v1.13.0 is the planned minor release. Nothing existing
  changes, including `NewRRule`'s sharing (D-4). PASS once the lead signs off.
- RRULE-002 (test first, independent review): tests are written first and fail on v1.12.2 code.
  The mutant runner shows they detect each defect class. Codex reviews (C-004). PASS.
- RRULE-003 / AGENTS.md hard rules 1 and 2: no public action and no private material. PASS.
- RRULE-004 (scope): #45 only. There is no option editor (D-3) and no change to `NewRRule`,
  `buildRRule`, the setters or `Set.Iterator`. M3 merges first (C-007). PASS.
- Guardrail 5: no mechanism for exotic cases. The structural guard is one test, not machinery.

## Design

### D-1 `RRule.Clone` (FR-001, FR-003, FR-004)

```go
// Clone returns an independent copy of r. The copy has the same occurrences and String()
// output as r, including how DTSTART and UNTIL were written when r was parsed (floating,
// DATE or TZID); a setter that replaces a value drops its written form, as on r.
//
// Clone shares no mutable state with r. Setters on either, writes into the slices of
// either's OrigOptions or Options, and adding either to a Set leave the other unchanged.
// Clone reads r like an iterator does, so it may run while r is being iterated, but not
// while r is being changed (a setter, or a write into its option slices).
//
// Clone is the safe way to derive a rule from r. A rule built with NewRRule(r.OrigOptions)
// shares r's option slices, so writing into one changes the other. To revise options other
// than DTSTART and UNTIL, edit a clone's OrigOptions and pass them to NewRRule:
//
//	opt := r.Clone().OrigOptions
//	opt.Freq = rrule.WEEKLY
//	weekly, err := rrule.NewRRule(opt)
//
// NewRRule keeps the written form of DTSTART and UNTIL while their values and locations
// are unchanged. If r was built without a DTSTART, set opt.Dtstart = r.GetDTStart() first,
// or NewRRule starts the new rule at the current time.
//
// Clone of a nil *RRule returns nil.
func (r *RRule) Clone() *RRule
```

Implementation: `c := *r` (struct copy), then replace every slice with a copy:
- in `c.OrigOptions` and `c.Options`, the ten option slices `Bysetpos`, `Bymonth`, `Bymonthday`,
  `Byyearday`, `Byweekno`, `Byweekday`, `Byhour`, `Byminute`, `Bysecond` and `Byeaster`, through a
  private `cloneOptions(ROption) ROption`;
- the private slices `bysetpos`, `bymonth`, `bymonthday`, `bynmonthday`, `byyearday`, `byweekno`,
  `byweekday`, `bynweekday`, `byhour`, `byminute`, `bysecond`, `byeaster` and `timeset`.

Copies keep nil as nil and an empty non-nil slice as empty non-nil, so `reflect.DeepEqual`
callers see no difference. Their capacity equals their length, so an `append` on one side can never
write into the other's storage. Helpers `copyInts`, `copyWeekdays`, `copyTimes` and `copyParsed`
(Go 1.16: one per element type). `ROption.parse`, `time.Time`, `*time.Location` and `civilFields`
are shared or copied by value. They are immutable (R-1).

Why a struct copy, and not `buildRRule(cloneOptions(r.OrigOptions))`: a caller can assign
`OrigOptions` fields without rebuilding, so r's iteration state can differ from its
`OrigOptions`. A rebuild would then give a clone that iterates differently from r and break FR-001.
A struct copy is also cheaper (NFR-001).

### D-2 `Set.Clone` (FR-002, FR-003, FR-004)

```go
// Clone returns an independent copy of set: its DTSTART, a clone of its RRULE (see
// RRule.Clone), and copies of its RDATE and EXDATE lists, keeping how each value was
// written when the set was parsed. The copy has the same occurrences and String() output
// as set. Changing the copy never changes set, set's RRULE or other sets holding that
// RRULE, and changing set never changes the copy or the copy's RRULE. Like RRule.Clone,
// it may run while set is being iterated, but not while set is being changed.
// Clone of a nil *Set returns nil.
func (set *Set) Clone() *Set
```

Implementation: copy `dtstart` and `parsedStart` (immutable), then `rrule: set.rrule.Clone()`
(nil stays nil), plus `copyTimes(rdate)`, `copyTimes(exdate)`, `copyParsed(rdateParsed)` and
`copyParsed(exdateParsed)`. The `*parsedTime` entries are shared. The invariant "nil or as long as
its partner" is preserved because lengths are copied exactly.

### D-3 Revision without an option editor (FR-005)

A `With(func(*ROption)) (*RRule, error)` editor would give `r.With(func(o *ROption){ o.Freq = WEEKLY })`.
`Clone` already gives the same thing: `opt := r.Clone().OrigOptions; opt.Freq = WEEKLY; NewRRule(opt)`.
- The parsed forms survive because `opt.parse` travels with the struct. `parsedStart()` and
  `parsedUntil()` keep them while `Dtstart` and `Until` are unchanged, the same rule the setters
  apply (R-3, probed 2026-12-16).
- The new rule shares slices only with the clone the caller discarded, so it is independent of `r`.
- An editor would add an exported identifier for a three-line idiom, and it would invite the
  question of what happens when the edit changes DTSTART. Here the answer is the existing rule.

The idiom goes in `Clone`'s doc comment and in a runnable `ExampleRRule_Clone`. For a set, the
caller clones the set and calls `Set.RRule` with the revised rule. Recommendation: no editor.

### D-4 The `NewRRule(r.OrigOptions)` sharing (FR-006)

The sharing is unchanged (O5). `ROption` is a value whose slices are references, and `buildRRule`
keeps its argument as `OrigOptions`. Changing it would change `NewRRule` for every caller.
- **Document.** `doc.go` gets one paragraph next to the v1.12.2 setter paragraph: a rule built from
  another rule's `OrigOptions` shares its option slices; writing into an element of one changes the
  other's options, `String()`, and can change its occurrences; use `Clone` to derive an independent
  rule.
- **Pin.** `TestNewRRuleSharesOrigOptions`: build `r2` from `r.OrigOptions`, write
  `r2.OrigOptions.Bymonth[0]`, assert `r.OrigOptions.Bymonth[0]` and `r.String()` changed. It
  asserts only `OrigOptions` contents and `String()`, which M1's private deduplication does not
  affect (the lead, 2026-12-16). Its failure message says that the sharing is documented in doc.go
  and that changing it needs that paragraph updated.

### D-5 Why each export is needed (AGENTS.md rule 3)

- `RRule.Clone`: a caller cannot deep-copy a rule. The iteration state is private, and the
  only public route, `NewRRule(r.OrigOptions)`, shares slices with the original.
- `Set.Clone`: a caller cannot copy a set's parsed RDATE and EXDATE forms (private), so a hand copy
  changes its `String()`. It also cannot give the copy its own rule without `RRule.Clone`.
- Name: `Clone` is Go's convention for a deep copy (`http.Header.Clone`, `bytes.Clone`,
  `maps.Clone`), and it was the lead's starting preference. `Copy` reads as a fill-in-place verb in
  Go (`copy`, `io.Copy`).
- Not added: an option editor (D-3), `ROption.Clone`, and an equality method.

### D-6 No change to existing code paths (FR-006, C-001)

`clone.go` is new. `doc.go` gains one paragraph. No existing function changes, so comparator 12
and the existing tests show byte-identical behaviour. M1 adds fields or helpers in `rrule.go` and
`rruleset.go`. The structural guard (below) fails if M1, or anyone else, adds a reference-typed
field to `RRule`, `ROption` or `Set` without deciding how `Clone` treats it. That is the intended
cross-mission check.

## Test and evidence plan

All in package `rrule`, judged through the public surface: occurrences (`All` with COUNT or UNTIL,
or a bounded `Between`), `String()`, and `OrigOptions`/`Options`/`GetRDate`/`GetExDate` contents.
The exception is the structural guard. A spec table names each test.

1. **Rule independence, both directions** (FR-003): for each of the ten option slices, in
   `OrigOptions` and `Options`, write an element on the clone and check the original's snapshot
   (occurrences, `String()`, options) is unchanged; then the reverse (write on the original, check
   the clone). Also `DTStart` and `Until` on each side, and `Set.RRule(clone)` with a set DTSTART.
   Table-driven, so each named slice is one row.
2. **Set independence** (FR-002, FR-003): a parsed set with a floating DTSTART, an RRULE, RDATEs
   (one DATE, one TZID) and a DATE EXDATE. Run every set setter on the clone, `append` to the
   slices `GetRDate`/`GetExDate` return (rdate slices from parsing have spare capacity), and
   change the clone's rule through `DTStart`. Check the original set, its rule, and a second set
   holding the same rule. Then the reverse.
3. **Read-back** (FR-004): `Clone().String()` equals `String()` for DTSTART and UNTIL in UTC,
   floating, DATE, TZID and resolver-TZID form, for a rule and for a set with RDATE and EXDATE in each
   form. A code-built rule and set too.
4. **Revision** (FR-005): from each parse form, clone, change FREQ and a BY list, `NewRRule`;
   DTSTART and UNTIL read back unchanged; the original unchanged. `ExampleRRule_Clone` runs it.
5. **Running iterator** (NFR-002): goroutines iterate the original while the main goroutine
   clones, mutates the clone and iterates it. The original's iterators yield their recorded
   sequence. Run under `-race`.
6. **Edge cases**: nil receivers; a set with no RRULE; an RDATE-only set; an empty set; a
   BYSECOND=60 rule; a clone of a clone; nil vs empty slices preserved (`reflect.DeepEqual` of
   options).
7. **Pinned sharing** (FR-006): D-4.
8. **Structural guard**: by reflection over `RRule`, `ROption` and `Set`, every field of a
   reference kind (slice, map, pointer, interface, func, chan) must appear in a table that says
   "deep-copied" or "shared, immutable". An unknown field fails the test. For each deep-copied
   slice that is non-empty in a fixture where every slice is populated, the clone's
   `reflect.Value.Pointer()` must differ from the original's. This compares the clone with the
   original and does not depend on how `buildRRule` shares its argument.
9. **Self-differential** `TestCloneDifferential` (SC-001, SC-002): seeded random parsed rules and
   sets (each frequency; random BY lists; DTSTART/UNTIL forms UTC, floating, DATE, TZID,
   resolver TZID; RDATE/EXDATE in each form; COUNT or UNTIL so `All` is bounded). Per case:
   - clone; occurrences and `String()` must be equal;
   - snapshot both;
   - apply a random sequence of mutations to the clone (setters, slice-element writes, appends,
     `Set.RRule`), then check the original equals its snapshot;
   - the same with the roles swapped, on a fresh pair.
   Case count and seed are flags with defaults sized to run in under 10 s; -short runs fewer.
10. **Mutant runner** `docs/repro/18-copy/main.go` (`//go:build ignore`, SC-003): copies the tree
    to a temp dir, applies one textual mutant to `clone.go` at a time, and runs
    `go test -run 'Clone|NewRRuleShares' -count=1`. Each mutant must fail the run. Mutants:
    - one per ROption slice, for `OrigOptions` and for `Options` (20): the copy line removed, so
      the field is shared;
    - one per private slice (13): the copy line removed;
    - parse metadata dropped in the clone (`c.OrigOptions.parse = nil`);
    - set: `rrule` shared, not cloned;
    - set: `rdate`, `exdate`, `rdateParsed` and `exdateParsed` each shared;
    - set: parsed lists dropped (`nil`).
    A private-slice mutant may be invisible through the public surface. The guard (item 8) catches
    it regardless. The runner reports which test caught each mutant. The tree's own run must PASS.
11. **Benchmarks** (NFR-001): `BenchmarkClone` vs `BenchmarkNewRRuleFromOptions` on a rule with
    BY lists, and `BenchmarkSetClone` with 40 RDATE/EXDATE values. Ratio by benchstat, 10 runs.
12. **Gates** (NFR-003): test, race, vet, gofmt, Go 1.16.15, both fuzzers 60 s, comparator 12 vs
    the v1.11.1 baseline copy as in M2 and M3.

## Project Structure

### Documentation (this mission)

```
kitty-specs/copy-without-sharing-01M9ZEP5/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── contracts/api.md
├── checklists/requirements.md
├── tasks.md, tasks/WP01-*.md, tasks/WP02-*.md   (from /spec-kitty.tasks)
└── reviews/                                     (per-WP and post-merge reviews)
```

### Source Code (repository root)

```
clone.go                  RRule.Clone, Set.Clone, cloneOptions, copy helpers   (new)
clone_test.go             tests 1-8, ExampleRRule_Clone                        (new)
clone_diff_test.go        TestCloneDifferential (test 9)                       (new)
clone_bench_test.go       benchmarks (test 11)                                 (new)
doc.go                    one paragraph (D-4)
docs/repro/18-copy/       main.go mutant runner, README.md                     (new)
docs/issues/18-copy.md    Verification, release-step feature row
CHANGELOG.md              Unreleased "Added"
```

## Complexity Tracking

None. Two exported methods, justified in D-5.

## Implementation Concern Map

### IC-01 — Clone and its tests

`clone.go`, the `doc.go` paragraph, `clone_test.go` tests 1 to 8 and the example (red first),
CHANGELOG. FR-001 to FR-006, NFR-002.

### IC-02 — Evidence and documentation

The self-differential, the mutant runner, benchmarks, gates, and the brief's Verification and
feature-row record. SC-001 to SC-003, NFR-001, NFR-003, C-006. Depends on IC-01.

## Post-plan review dispositions (Codex gpt-6.1-sol, read-only, 2026-12-16)

Codex verified in source that parse records are immutable, that the field inventory covers all
current mutable state, that a struct copy preserves divergent option and iteration state, and
that M1's changes do not affect D-4's test. Every finding is accepted. The doc comments in D-1
and D-2 and in `contracts/api.md` were revised before sign-off. The items below amend the test
and evidence plan above and take precedence over it.

1. **(major) Rule without DTSTART.** `NewRRule` on a clone's `OrigOptions` with a zero
   `Dtstart` starts at the current time. The `RRule.Clone` comment now tells the caller to set
   `opt.Dtstart = r.GetDTStart()`. Test 4 adds a rule built without DTSTART: the recipe keeps
   its start, and omitting the line moves it.
2. **(major) Differential bounds.**
   - Test 9 generates rules with a fixed DTSTART in 2027.
   - COUNT is at most 40, or UNTIL is at most 90 days after DTSTART for sub-daily frequencies
     and at most 3 years for the others. INTERVAL is at most 3.
   - BY lists are drawn so that each rule matches at least once a year; a never-matching rule
     is not generated.
   - Mutations stay in the same family: DTSTART moves at most 30 days, UNTIL stays in the
     window, and replaced BY values come from the same domains.
   - Each drain takes at most 500 values from `Iterator()` and runs under a 2 s per-case timeout.
     A timeout fails the case; it is never skipped.
   - The seed and mutation order are deterministic (`math/rand` with a fixed seed flag).
3. **(major) Direct release comparison.** M4 changes no existing code. The evidence is
   `git diff <merge base with main> -- '*.go'`: it must list only the new `clone*.go` files and
   comment lines in `doc.go`, which the WP02 record checks mechanically. Byte identity of `main`
   to v1.12.2, apart from M2's and M3's approved differences, is established by their own
   evidence. Comparator 12 still runs. This shows directly that M4 adds no behaviour difference,
   which a comparison of the whole tree against v1.12.2 would mix with M2's and M3's approved
   changes.
4. **(minor) Revision boundaries.** Research R-3's "the same rule the setters apply" is
   corrected. A setter drops the written form even for an identical value. Assigning the same
   instant and location in the options keeps it. Test 4 adds a changed value, a changed location
   pointer, and a DATE rule revised to HOURLY. That last case records `String()` (DATE DTSTART
   with an HOURLY rule, which strict parsing rejects) as an existing boundary, listed in the
   brief's known limits. No option editor: normalization is not a requirement.
5. **(minor) Decisive fixtures.** Tests 1 and 6 add a rule whose `OrigOptions` and `Options`
   were reassigned without a rebuild: the clone iterates like the original, not like a rebuild.
   They also assert the default UNTIL horizon (`GetUntil`) is equal. Test 1's `Set.RRule` case
   uses a clone whose `OrigOptions.Dtstart` is zero and a set with a DTSTART, so the
   rule-changing branch runs.
6. **(minor) Spare capacity.** Test 2 uses competing appends: append to the original's list,
   append a different value to the clone's, then read both back. Fixtures include an empty
   non-nil slice with spare capacity. The guard asserts pointer inequality only for populated
   slices; for empty ones it asserts nil-ness, length and capacity 0.
7. **(minor) Structural exception and mutant granularity.**
   - The lead is asked to approve the guard (test 8) as the one test outside the public surface.
     After M1 it is the only check for private-slice mutants.
   - Mutants are defined to compile separately:
     - one per option slice line in `cloneOptions` (10), which affects both `OrigOptions` and
       `Options`;
     - one each for skipping `cloneOptions` on `OrigOptions` and on `Options` (2);
     - one per private slice (13).
   - Each mutant must fail a public-surface test, or the guard. A private-slice mutant caught
     only by the guard is reported as such.
8. **(minor) Race evidence.** Test 5 coordinates with barriers. Iterators on the original
   (rule and set) take their first values, then wait. The main goroutine clones, writes into the
   clone's exported slices, calls its setters and iterates it. Only then do the iterators resume
   and drain. Their sequences must equal those recorded before the test. Run under `-race`.
9. **(minor) `Set.Clone` wording.** Revised: changing the clone never changes the original set,
   its RRULE or other sets holding it, and the reverse. The concurrency sentence now excludes any
   change, including writes into exported slices.

**Correction (2026-12-16, WP01 implementation).** Disposition 4 says a DATE rule revised to
HOURLY produces text "which strict parsing rejects". It does not: `StrToRRule` in default mode
accepts `DTSTART;VALUE=DATE:20270104` with `RRULE:FREQ=HOURLY;COUNT=3` and reads it back to the
same text (since v1.12.0, BYHOUR, BYMINUTE and BYSECOND have no effect under a DATE DTSTART, and
FREQ=HOURLY itself is not refused). `TestCloneRevisionBoundaries` asserts that observed
behaviour, so the case stays visible. The brief's known-limits entry for this case (WP02, T012)
records it as a revision that keeps the DATE form with a sub-daily FREQ, not as unparsable text.
