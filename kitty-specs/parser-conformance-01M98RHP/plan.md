# Implementation Plan: Parser conformance: reject RFC 5545-forbidden rule forms

**Branch**: `kitty/mission-parser-conformance-01M98RHP` → `fix/parser-conformance` | **Date**: 2026-12-07 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/parser-conformance-01M98RHP/spec.md`; brief `docs/issues/09-parser-conformance.md`

## Summary

Make the text parser reject, by default, every rule form RFC 5545 §3.3.10 forbids, with errors
that give the part, its value, the reason and what is allowed instead. Add an explicit lenient
mode, `rrule.Parser{Lenient: true}`, that accepts and evaluates exactly what v1.10.0 does, so
applications with stored rules can load and migrate them. Every new conformance rejection wraps one
exported sentinel, `ErrNonConformingRule`; the value-range errors the options functions now report
keep `NewRRule`'s text and do not (research R-3). Rule-set parsing names the failing RRULE line and wraps its cause
(#25). Rules that RFC 5545 permits keep byte-identical results against v1.10.0. Target v1.11.0.

Decisions, rationale and rejected alternatives are in [research.md](research.md) (R-1 to R-9).

## Technical Context

**Language/Version**: Go; `go.mod` minimum stays `go 1.16`; developed on Go 1.27; the Go 1.16.15 toolchain is used for the minimum-version run
**Primary Dependencies**: standard library only; no new dependencies
**Storage**: N/A
**Testing**: `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .`; table tests red on v1.10.0 first; `FuzzParseConformance` for 60 s; golden comparison against v1.10.0 (`docs/repro/09-parser-conformance/`); interleaved benchmarks
**Target Platform**: library consumers on any Go-supported OS; CI runs Linux, macOS and Windows
**Project Type**: single Go library package (`github.com/kentonium3/rrule-go`)
**Performance Goals**: parse benchmarks regress by at most 10% against v1.10.0 (NFR-003); iteration is untouched
**Constraints**: C-001 to C-006 in the spec; RRULE-001 to RRULE-004 in the charter
**Scale/Scope**: `str.go` parser and set parser, one new file for the `Parser` type and sentinel, tests, golden harness, docs

## Charter Check

- **RRULE-001 (compatibility and minimal fixes):** RFC 5545 normative ✔. Existing signatures unchanged ✔. Behaviour changes only where §3.3.10 forbids the input (R-1) ✔; everything else byte-identical to v1.10.0 by golden comparison ✔. No new dependencies ✔. Go 1.16 ✔. Exported additions: `Parser` (one field, four methods) and `ErrNonConformingRule`, justified in R-2 and R-3; minor release v1.11.0 ✔.
- **RRULE-002 (test-first, independent review):** red-first tests; full gate set; fuzzing; implementer `claude-opus-5-5`, reviewer Codex `gpt-6.1-sol` (different vendor) ✔.
- **RRULE-003 (public workspace):** no private material; no public action without Kent's sign-off ✔.
- **RRULE-004 (scope):** #15 and #25; reject by default; lenient opt-out equal to v1.10.0 (Kent's decision B, `DM-01M98RHZ59236TTY604P4RKS77`); target v1.11.0; release notes list every rejected form ✔. Additions beyond #15's list (value grammar, options-path ranges, COUNT/INTERVAL sign forms) are recorded as FR-011 and FR-012 and in R-1 and R-4; the DATE-start time-part rejection was withdrawn at analysis (R-1 item 10).

No violations; Complexity Tracking is empty.

## Design

### D-1 Default checks in the text parser (FR-001 to FR-006, FR-009 to FR-012)

`strToROption` gains a `lenient bool` argument. When it is false, the parser applies the checks in
[data-model.md](data-model.md) in the order of R-6, using the raw text of each part for messages.
Every check is a pure function of the raw parts, the parsed values and the DTSTART form, so all
entry points, including RRULE lines in sets, get identical behaviour by construction. The default
also applies the RFC value ranges in the text parser, so the options-returning functions reject
out-of-range values with `NewRRule`'s existing messages (review 1, finding 2). The ranges come from
`validateBounds`'s table with BYSECOND widened to 60 for the text path only (review 2, finding 1);
`NewRRule` itself is unchanged.

### D-2 Lenient mode equals v1.10.0 (FR-007)

When `lenient` is true, none of the D-1 checks run, so the parse is v1.10.0's parse. Existing
validation (value ranges, the UNTIL/DTSTART form pair, unknown parts) is unchanged in both modes
(FR-010). EXRULE validation inside sets always runs leniently (R-6), keeping C-005.

### D-3 Public API (C-001)

New file `parser.go` with `Parser`, its four methods and `ErrNonConformingRule`, specified in
[contracts/parser-api.md](contracts/parser-api.md). The six existing functions delegate to
`Parser{}` and keep their signatures and documentation, plus one sentence each saying they reject
forbidden forms and pointing to `Parser{Lenient: true}`.

### D-4 Errors (FR-005, FR-008)

An unexported error type carries the message and unwraps to `ErrNonConformingRule`. The message
catalogue is in [data-model.md](data-model.md). In sets, an RRULE failure is wrapped as
`invalid RRULE line "<line>": %w` (R-7).

### D-5 Unchanged by design

`NewRRule` and `ROption` (R-5); evaluation and iteration; serialization; RDATE/EXDATE parsing;
EXRULE; the rejection of lowercase part names; the last-RRULE-wins set behaviour.

### Test plan (red first)

- `str_conformance_test.go`:
  - value-grammar rejections (`BYHOUR=+9`, `BYHOUR=009`, `BYMONTH=+1`, `BYDAY=0MO`, `WKST=1MO`,
    `COUNT=+3`) and positive controls (`COUNT=01`, `INTERVAL=01`, `BYMONTH=01`, `BYDAY=+01MO`,
    `BYSETPOS=-001`, `BYDAY=1MO`, `BYDAY=01MO`, `COUNT=2;FREQ=DAILY`, and `BYSECOND=60` through
    `StrToROption`);
  - mixed-fault sets (a forbidden RRULE followed by an invalid RDATE; a forbidden RRULE then an
    invalid RRULE; `FREQ=MINUTELY;BYSECOND=60;COUNT=0` through `ROption`, `RRule` and the set
    methods) under both modes, documenting the narrowed sentinel guarantee;
  - options-returning functions (`StrToROption`, `StrToROptionInLocation`, `Parser.ROption`)
    tested directly, including `BYMONTH=13`, so building an RRule afterwards cannot mask a gap;
  - error ordering with empty values, malformed numbers, repeated parts and range errors together;
  - every forbidden form (the ten in #15, `COUNT=0`, `COUNT=-1`, `COUNT=+3`, `INTERVAL=+2`,
    repeated `WKST`, a repeated part with the same value, and repeated inline `DTSTART=`) under the default: error, `errors.Is` sentinel,
    message contains the part with its value and the reason;
  - each case through all six functions and the four methods;
  - a permitted control for each forbidden form, built from the same fixture;
  - the lenient parser reproduces v1.10.0's recorded occurrences and `String()` for every form;
  - existing rejections stay rejected in both modes;
  - EXRULE inputs unchanged.
- `str_conformance_test.go` (also): #25 — set error names the line, contains the cause and
  unwraps to it; a forbidden RRULE line in a set reports the same reason as a standalone parse.
- Red evidence: the default-rejection and #25 tests run against v1.10.0 code first and fail.
  Tests that reference `Parser` cannot compile on v1.10.0; their red step is recorded as such and
  their behaviour is proven by the golden lenient comparison instead.
- Half-by-half: revert the COUNT check and the BYSETPOS check separately and show the
  corresponding tests fail, so neither passes by accident of another check.
- `FuzzParseConformance` (R-8) in `str_conformance_fuzz_test.go`, 60 s, plus the existing fuzz
  targets in `rrule_fuzz_test.go`, whose text paths parse leniently and also check the default.

### Golden comparison (NFR-001)

`docs/repro/09-parser-conformance/`:
- `corpus-conformance.json`: every forbidden form with `expect_reject` and the expected part, a
  permitted control for each, sets containing them, and the brief's measured rows.
- `driver/`: the 05-07 golden driver extended with a per-row occurrence `limit` (default 16, so
  existing corpora produce the same rows), no-DTSTART set evaluation anchored after parsing, and
  its parse calls and sentinel classification in one small file chosen by build tag: `baseline`
  (v1.10.0 calls, sentinel flag always false), `default` (`Parser{}`) and `lenient`
  (`Parser{Lenient: true}`). The extended driver is used for every mission comparison.
  Self-check (review 2, finding 4): the original 05-07 driver and the extended `baseline` driver,
  both built against the same v1.10.0 source over the existing corpora, must produce identical
  output. The new fields (`nonconforming`, unanchored string) are tagged `omitempty` and are empty
  for existing corpora with the default limit, so rows keep the original schema byte for byte
  (review 3, finding 4).
- `main.go` comparator: builds the extended driver as `baseline` against v1.10.0 and as `default`
  and `lenient` against the candidate; runs all four corpora (`corpus-dst`, `corpus-forms`,
  `corpus-gap`, `corpus-conformance`). Pass rules are in research R-8: accepted rows identical in
  both modes; `expect_reject` rows identical in lenient mode and rejected with the sentinel and
  expected part under the default (the `errors.Is` field and the message checked separately); rows
  rejected by v1.10.0 still rejected, with identical text except set RRULE-line failures, which
  must carry the #25 prefix followed by the row's hand-pinned `expected_cause`. The conformance
  corpus records up to 400 occurrences or exhaustion. Sets without a DTSTART are parsed as
  written; the driver records parse success and the unanchored `String()` first, and only then
  anchors evaluation with `Set.DTStart`. The corpus covers every DTSTART path listed in R-8. Sensitivity checks
  doctor outputs (a lenient row changed; an `expect_reject` row accepted; an unexpected rejection;
  a `String()` change; a changed wrapped cause; a changed exhaustion flag) and require each to be
  detected.

## Project Structure

### Documentation (this mission)

```
kitty-specs/parser-conformance-01M98RHP/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── contracts/parser-api.md
├── checklists/requirements.md
├── decisions/
├── evidence/          # red runs, gates, golden, bench, fuzz
└── reviews/           # post-plan, WP and post-merge reviews
```

### Source Code (repository root)

```
parser.go                    # new: Parser, ErrNonConformingRule, error type
str.go                       # strToROption lenient flag and checks; set parser errors
str_conformance_test.go      # new: catalogue, #25, ordering, lenient equality
parser_test.go               # new: Parser equivalences, concurrency
rrule_fuzz_test.go           # existing targets: text paths kept green
str_conformance_fuzz_test.go # new: FuzzParseConformance
parse_bench_test.go          # new: BenchmarkParse
example_parser_test.go       # new: ExampleParser
str_test.go, rruleset_test.go
docs/repro/09-parser-conformance/{main.go,driver/,corpus-conformance.json,README.md}
CHANGELOG.md, docs/usage.md, docs/limitations.md, MIGRATION.md
```

**Structure Decision**: single package, as today.

## Complexity Tracking

None.

## Implementation Concern Map

*Work packages (2026-12-07, tasks phase): WP01 implements IC-01 and the parser part of IC-02 because both edit `str.go`; WP02 holds IC-02's verification; WP03 its docs. See `tasks.md`.*

### IC-01 — Rule-set errors name the failing line and wrap the cause

- **Purpose**: fix #25 and establish the set-error form the conformance errors will travel through.
- **Relevant requirements**: FR-008; SC-004; C-001, C-002. Applies in both modes (research R-7).
- **Affected surfaces**: `str.go` (set parser), `str_test.go` or `rruleset_test.go`, `CHANGELOG.md`.
- **Sequencing/depends-on**: none.
- **Risks**: error text is observable; only the RRULE-line messages change, and the changelog says so.

### IC-02 — Default conformance checks and the lenient Parser

- **Purpose**: implement D-1 to D-4 for #15 and the R-1 additions, with docs and release notes.
- **Relevant requirements**: FR-001 to FR-007, FR-009 to FR-012; NFR-001 to NFR-003; SC-001 to SC-003; C-001 to C-006.
- **Affected surfaces**: `parser.go`, `str.go`, `str_conformance_test.go`, `rrule_fuzz_test.go`, `str_conformance_fuzz_test.go`, `parse_bench_test.go`, `example_parser_test.go`, `docs/repro/09-parser-conformance/`, `CHANGELOG.md`, `docs/usage.md`, `docs/limitations.md`, `MIGRATION.md`.
- **Sequencing/depends-on**: IC-01 (same set-parser code; IC-02's set tests rely on the wrapped form).
- **Risks**: an existing corpus row that uses a forbidden form would change under the default; the golden comparison surfaces it, and it is either marked `expect_reject` with its RFC citation or the check is wrong. The lenient path must stay exactly v1.10.0; the lenient golden run guards it.
