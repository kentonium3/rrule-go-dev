# 18: Copy or revise a rule or set without sharing state

**Status: released in v1.13.0 on 2026-12-16.**

Public issue: [kentonium3/rrule-go#45](https://github.com/kentonium3/rrule-go/issues/45). Outcome
`rrule-go/v1.13.0`, mission M4, outcome O4 (O5 holds throughout). Vehicle: full spec-kitty mission.
Golden baseline: v1.12.2. Additive: every existing method and its output stay byte-identical to
v1.12.2.

## Need

Editing a series ("this and following", a new UNTIL, a moved start) means deriving a rule or set
from an existing one. Every tool available today shares state with the original:

- `RRule.DTStart` and `RRule.Until` change the rule in place.
- `Set.DTStart` and `Set.RRule` can change the DTSTART of an `RRule` that other code, or another
  set, still holds.
- `NewRRule(r.OrigOptions)` builds a new rule whose option slices share storage with `r`.
  `buildRRule` keeps the `ROption` it is given as `OrigOptions` and uses its BY slices directly
  for iteration (`r.bymonth = arg.Bymonth`, and so on). Writing into one of the new rule's slices
  changes the old rule's `String()` and occurrences, and races with an iterator on it. Checked on
  v1.12.2 code on 2026-12-16: setting `BYMONTH[0] = 7` on the copy changed the original from
  `BYMONTH=1,2` to `BYMONTH=7,2`, and its occurrences with it.
- A hand-made copy (copy `OrigOptions` and each slice, then `NewRRule`) works for a rule, but a
  set's RDATE and EXDATE parse forms (floating, DATE, TZID) are private, so a set cannot be copied
  without losing how they read back.

Since v1.12.2, `doc.go` also warns that a setter called while an iterator is in use gives that
iterator unspecified results. python-dateutil provides `rrule.replace(**kwargs)` and copies
`rruleset`s; it is prior art for behaviour, not for names.

## Scope

1. **Copy.** A caller derives an independent copy of an `RRule` and of a `Set`. A set's copy holds
   a copy of its RRULE, not the same rule.
2. **Independence.** Changing the copy (any setter, writing into any exported option slice, or
   adding the copy to a set) never alters the original, another set holding the original, or an
   iterator already running on the original; and the reverse.
3. **Read-back.** The parsed forms of DTSTART, UNTIL, RDATE and EXDATE (floating, DATE, TZID, and
   a resolver-supplied TZID) are kept, so a copy's `String()` reads back as the original's, until
   a value is replaced.
4. **Revision.** A caller can change options on a copy: DTSTART and UNTIL through the existing
   setters, and other options (FREQ, a BY list) by editing the copy's options and building a rule
   from them, keeping DTSTART's and UNTIL's parse forms. The plan decides whether that needs an
   exported option editor or only documentation. The lead's starting preference (2026-12-16) is
   the smallest surface: `Clone` on `RRule` and `Set`, and an editor only if the plan shows a need
   that `Clone` and the setters cannot meet.

Names and signatures are settled in the plan, and the lead signs off on the exported surface
before tasks. Each exported addition needs a plan justification (AGENTS.md rule 3) and makes
v1.13.0 a minor release.

## Constraints

- **No change to existing behaviour.** Existing methods, setters, iteration and `String()` output
  stay byte-identical to v1.12.2; the golden comparator `docs/repro/12-calendar-text-interop`
  passes.
- **Local change.** M1 (#38, cancellation) edits `rrule.go` and `rruleset.go`: it adds an
  `rIterator` field and a private `set.iterator(...)` helper behind `Set.Iterator()`. M3 (#42 to
  #44) is merging first. M4 adds new methods and private helpers only, and does not refactor
  `Set.Iterator` or the setters. Once M3's PR lands, main is merged into this mission's target
  branch before implementation.
- **Go 1.16** remains the minimum. No new dependencies.

## Acceptance

- Red/green tests:
  - writing into every exported option slice of the copy, and calling every setter on it, leaves
    the original's occurrences and `String()` unchanged; and the reverse;
  - a set copy with RDATE and DATE EXDATE stays independent;
  - a copy's `String()` equals the original's for floating, DATE and TZID DTSTART and UNTIL;
  - a copy taken while an iterator runs on the original does not disturb it, under `-race`.
- A differential over random rules and sets: the copy's occurrences and `String()` equal the
  original's, and stay equal to the original's recorded values after the copy is changed. Mutants
  that the differential or the tests must catch include a shallow slice copy and dropped parse
  metadata.
- Golden comparator 12 passes. `go test ./...`, `-race`, `vet`, `gofmt` and Go 1.16.15 pass;
  `FuzzIterate` and `FuzzIterateZoned` run 60 s each.
- A CHANGELOG Unreleased "Added" entry with the public issue link.
- The `docs/features.json` row for copying a rule is updated in the release step; the exact edit
  is recorded in this brief.

## Known limits

- A copy is a snapshot: it does not follow later changes to the original, which is the point.
- **A revision keeps the written form only while the value and location are unchanged.** A
  setter (`DTStart`, `Until`) drops how a value was written even when the new value is identical,
  as before. In edited options, assigning a different instant, or the same instant in another
  `*time.Location`, writes the value as code-built.
- **Revising a DATE rule to a sub-daily FREQ keeps the DATE form.** `DTSTART;VALUE=DATE:20270104`
  with `FREQ=HOURLY` is what `String()` writes, and default parsing reads it back to the same
  text: since v1.12.0, BYHOUR, BYMINUTE and BYSECOND have no effect under a DATE DTSTART. No
  option editor normalizes such a revision; the plan recorded that normalization is not a
  requirement.
- **A rule built without DTSTART** keeps a zero `OrigOptions.Dtstart` in its copy, so the copy's
  `String()` matches. To revise it, set `opt.Dtstart = r.GetDTStart()` first, or `NewRRule`
  starts the new rule at the current time. `Clone`'s doc comment says so.
- **`Clone` concurrent with a change to the original is a data race**, like any read of a value
  being written. It may run while the original is being iterated.

## Release step

At release, the lead updates the feature comparison: in `docs/features.json`, the row "Copy a
rule with changes" changes for rrule-go from `no` / "Rebuild from options" to `yes` /
"`Clone`, then `NewRRule` on edited options", its `"planned": "1.13.0"` is removed, and
`docs/features.md` is regenerated with `go run ./tools/features generate` (see
`docs/runbooks/features.md`).

## Verification

Implemented by Claude Opus 5.5 (claude-opus-5-5) on 2026-12-16; each work package reviewed by
Codex CLI 0.171.0 (gpt-6.1-sol, read-only), a different vendor. Code at `0b0f298` after the post-merge review (WP01 at `31afb46`),
on `main` at `9537a8f` with M3 merged.

- **Red/green.** `clone_test.go` did not build before `clone.go` (`Clone` undefined on `*RRule`
  and `*Set`) and passes after. `TestNewRRuleSharesOrigOptions` passed before and after: it pins
  that `NewRRule(r.OrigOptions)` still shares `r`'s option slices. The tests write into every
  option slice of `OrigOptions` and `Options`, in both directions, and call every setter; check a
  set with DATE and TZID RDATEs, a DATE EXDATE and spare list capacity (appends on both sides);
  read back UTC, floating, DATE, TZID and resolver forms; check the revision recipe and its
  boundaries; and clone while four iterators on the original wait at a barrier, and again with
  nothing ordering the two sides (clones taken, changed and iterated while the original's
  iterators run), under `-race`.
- **Structural guard** (`TestCloneStructuralGuard`). It walks every package-owned type reachable
  from `RRule`, `ROption` and `Set`: the three types themselves, `Weekday`, `civilFields`, and the
  parse records `parseMetadata` and `parsedTime`. Every field must be classified. A slice must be
  copied by Clone. A shared pointer must target a type on an explicit, commented list of
  shared-immutable types: the parse records and `*time.Location`. Inside a shared type, only
  values and further shared pointers are allowed. A "copy" field is accepted only on `RRule`,
  `ROption` and `Set`, the types whose storage the guard checks at run time. An entry in the
  field policy, the shared-immutable list or the external-value list that the walk no longer
  reaches fails as stale. For the lead's review it was shown failing with
  a slice added to `parsedTime` and a map added to `parseMetadata`, with `parsedTime` taken off
  the shared list, with a field of `Weekday` or `civilFields` left out of the policy, with a stale
  entry on each list, and with a "copy" field inside `Weekday`. Each
  failure names the field, the path that reaches it and the file to update. All were reverted.
  A slice or pointer added to `Weekday` or `civilFields` does not build at all, because the package
  compares those types and builds them from positional literals.
- **Self-differential** (`TestCloneDifferential`, seed 20261216): 2,000 random parsed cases
  (1,186 sets, 814 rules), DTSTART written UTC 400, floating 413, DATE 376, TZID 408 and through
  a resolver 403; none of the 2,129 generated texts was rejected by the parser, and 129 rules
  were drawn again because their UNTIL came before their first match. A generated COUNT rule
  that never matches, or one that cannot be drained in 2 s, fails the test. Each clone's
  `String()` and occurrences equal the original's, and 12,159 random changes (setters, writes
  into option slices and RDATE/EXDATE lists, appends, a revised RRULE) left the other side as
  recorded; every write changes its value. Writes per option slice: Bysetpos 552, Bymonth 526,
  Bymonthday 493, Byyearday 520, Byweekno 528, Byweekday 784, Byhour 467, Byminute 465,
  Bysecond 446, Byeaster 514. 1.5 s (11.6 s under `-race`, slowest case 1.19 s over about
  fifteen drains). Seeds 1, 2, 3, 7, 8, 42 and 99 with 3,000 cases each also pass. The generator
  never mixes ordinal and plain weekdays in one BYDAY: such a list gives no occurrences in
  MONTHLY and YEARLY rules, as in v1.12.2
  ([#48](https://github.com/kentonium3/rrule-go/issues/48), outside this mission).
- **Mutants** (`docs/repro/18-copy`): control PASS, 33 of 33 mutants caught, `RESULT: PASS`.
  Seven are caught only by the structural guard, because their sharing cannot be observed
  through the public surface: `priv-bymonthday`, `priv-bynmonthday`, `priv-byweekday`,
  `priv-bynweekday` and `priv-timeset` (`buildRRule` allocates these anew and no code writes
  into them in place), and `set-rdateParsed-shared` and `set-exdateParsed-shared` (the public API
  only appends nil entries to those lists). Every other mutant, including the shallow
  `OrigOptions` and `Options` copies, each option slice, `parse-dropped`, the shared RRULE and
  the shared RDATE and EXDATE lists, fails public-surface tests and the differential.
- **Benchmarks** (linux/amd64, 10 runs, benchstat medians):

  | Benchmark | Time | Allocs | Ratio | Bound |
  |-----------|------|--------|-------|-------|
  | `Clone` / `NewRRule(r.OrigOptions)` (every option slice filled) | 468 ns / 691 ns | 32 / 12 | 0.68 | ≤ 1.2 |
  | `Set.Clone` / rebuild plus hand copy (20 RDATEs, 20 EXDATEs) | 398 ns / 681 ns | 13 / 12 | 0.58 | ≤ 1.2 |

- **Gates.** `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty),
  the changelog check, and Go 1.16.15 (unit tests; the mutant runner vets) pass. `FuzzIterate`
  and `FuzzIterateZoned` ran 60 s each. Comparator 12 against v1.11.1 with its overrides:
  `RESULT: PASS`, no failures; listed changes 1 and 1 (DST corpus), 5 and 5 (conformance), 0 and
  0 (year 0), 69 and 68 (content lines), default and lenient; every sensitivity check detected.
- **Mechanical diff check** (signed off in place of a whole-tree v1.12.2 differential): against
  the merge base `9537a8f`, the Go files changed are `clone.go`, `clone_test.go`,
  `clone_diff_test.go`, `clone_bench_test.go`, `doc.go` and `docs/repro/18-copy/main.go`, all
  additions; the `doc.go` hunk has only `//` lines. No existing function body changed.
