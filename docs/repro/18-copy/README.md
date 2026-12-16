# Copy without sharing: mutant runner

Mission copy-without-sharing adds `RRule.Clone` and `Set.Clone`
([#45](https://github.com/kentonium3/rrule-go/issues/45)). A clone must share no mutable state
with its original. This program checks that the tests would notice if it did.

## Run

From the module root:

```sh
go run ./docs/repro/18-copy/main.go -work <scratch dir>
```

Flags: `-work` (required) holds one copy of the module per mutant; `-timeout` is the `go test`
timeout per copy (default 5 m); `-parallel` is how many copies are tested at once (default 4).
The working tree is never edited.

## What it does

For the unmutated tree (the control) and for each mutant, it copies the module's Go files,
`go.mod`, `go.sum` and `testdata/` into `<work>/tree-<name>`, applies one textual edit to
`clone.go`, and runs

```sh
go test -count=1 -run 'Clone|NewRRuleShares' -json .
```

That runs every clone test, including the random self-differential `TestCloneDifferential`
(2000 parsed rules and sets by default) and `ExampleRRule_Clone`.

An edit whose old text does not occur exactly once in `clone.go`, or a mutant that does not
build, is `ERROR`. A mutant is `CAUGHT` when any test fails and `MISSED` when all pass. The
control must `PASS`. The program prints `RESULT: PASS` only when the control passes and every
mutant is caught, and exits non-zero otherwise.

## Mutants

| Name | Edit to `clone.go` |
|------|--------------------|
| `opt-<Field>` (10) | delete the `cloneOptions` line copying that option slice: `Bysetpos`, `Bymonth`, `Bymonthday`, `Byyearday`, `Byweekno`, `Byweekday`, `Byhour`, `Byminute`, `Bysecond`, `Byeaster`. Affects `OrigOptions` and `Options`. |
| `orig-shallow` | `c.OrigOptions = r.OrigOptions` |
| `opts-shallow` | `c.Options = r.Options` |
| `priv-<field>` (13) | delete the line copying that private slice: `bysetpos`, `bymonth`, `bymonthday`, `bynmonthday`, `byyearday`, `byweekno`, `byweekday`, `bynweekday`, `byhour`, `byminute`, `bysecond`, `byeaster`, `timeset` |
| `parse-dropped` | clear the parse record of both option sets after copying |
| `set-rule-shared` | the set clone holds the original's `*RRule` |
| `set-rdate-shared`, `set-exdate-shared` | the set clone holds the original's RDATE or EXDATE list |
| `set-rdateParsed-shared`, `set-exdateParsed-shared` | the set clone holds the original's list of parse records for RDATE or EXDATE |
| `set-parsed-dropped` | both lists of parse records cleared |
| `set-parsedStart-dropped` | the DTSTART parse record cleared |

## Reading `guard-only`

A mutant marked `guard-only` was caught only by `TestCloneStructuralGuard`, which checks that
every slice Clone should copy has new storage in the clone. No test of the public surface
(occurrences, `String()`, the option slices, the RDATE and EXDATE lists, the DTSTART and UNTIL
values) fails for it, because the sharing cannot be observed there:

- the private slices that `buildRRule` always allocates anew from the options (for example
  `bymonthday`, `bynmonthday`, `byweekday`, `bynweekday` and `timeset`) are never written in
  place: every setter rebuilds them;
- the lists of RDATE and EXDATE parse records only grow by `append` of nil entries through the
  public API, so a shared list has no visible effect.

The guard keeps these copies in place so that a later change that does write in place cannot
make the sharing visible. Which private slices are guard-only depends on `buildRRule`; another
mission that changes how it builds them may move a mutant between the two groups. Every mutant
must still be caught.
