# Implementation Plan: Calendar-text interoperability (milestone 1.12.0)

**Branch**: `kitty/mission-calendar-text-interop-01M9KNSV` → `feat/calendar-text-interop` | **Date**: 2026-12-12 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/calendar-text-interop-01M9KNSV/spec.md`; brief `docs/issues/12-calendar-text-interop.md`

## Summary

Make every rule and set parse entry point read calendar text as CalDAV clients send it:
- CRLF line endings and folded lines;
- case-insensitive names and enumerated values;
- unknown and X- parameters ignored, and quoted parameter values unquoted.

Add a caller-supplied TZID resolver for zone names Go cannot load (`Parser.Resolver`, D22 (a)).
Keep DATE RDATE and EXDATE values DATE through `String()`, so a set's text parses back to the same
set. Apply two RFC 5545 rules as Kent decided:
- with a DATE DTSTART, BYHOUR, BYMINUTE and BYSECOND are ignored in both modes (D17 (b), D19 (a),
  D23);
- BYSECOND=60 is accepted and never occurs (D18).

Everything else is byte-identical to v1.11.1 by golden comparison. Target: v1.12.0.

Decisions, rationale and rejected alternatives are in [research.md](research.md) (R-1 to R-13).
Kent settled the last open choices on 2026-12-12:
- D24 (a): an LF or CR line break followed by a space or tab folds, in both modes (R-2);
- D25 (b): a DATE EXDATE excludes every occurrence on its date (R-7);
- D26 (a): adding `Parser.Resolver` is accepted (R-5).

Each touches one design item.

## Technical Context

**Language/Version**: Go; `go.mod` minimum stays `go 1.16`; developed on Go 1.27; the Go 1.16.15 toolchain is used for the minimum-version run
**Primary Dependencies**: standard library only; no new dependencies
**Storage**: N/A
**Testing**:
- the standard checks: `go test ./...`, `go test -race ./...`, `go vet ./...` and `gofmt -l .`;
- table tests, which first fail (red) on v1.11.1;
- `FuzzParseContentLines` for 60 s;
- a golden and round-trip comparison against v1.11.1 (`docs/repro/12-calendar-text-interop/`);
- interleaved parse benchmarks.

**Target Platform**: library consumers on any Go-supported OS; CI runs Linux, macOS and Windows
**Project Type**: single Go library package (`github.com/kentonium3/rrule-go`)
**Performance Goals**: parse benchmarks regress by at most 10% against v1.11.1 (NFR-002); iteration cost is unchanged except for the D25 date check when a set has DATE EXDATEs
**Constraints**: C-001 to C-006 in the spec; RRULE-001 to RRULE-004 in the charter
**Scale/Scope**:
- `str.go`, which holds the content-line reader, the set parser and DATE metadata;
- `parser.go`, for the resolver;
- `rruleset.go`, for DATE output and D25 matching;
- `rrule.go`, for the leap second;
- `civil_time.go`, for the TZID text;
- tests, the golden harness and docs.

## Charter Check

- **RRULE-001 (compatibility and minimal fixes):**
  - RFC 5545 is normative ✔.
  - Existing signatures are unchanged ✔.
  - Behaviour changes only where the RFC requires it (§3.1 line handling, §2 case, §3.2 parameters,
    §3.3.10 time parts and the leap second) or for the round-trip defect ✔.
  - Everything else is byte-identical to v1.11.1 by golden comparison ✔.
  - No new dependencies, and Go 1.16 stays the minimum ✔.
  - Exported additions: `TZIDResolver`, `TZIDResolverFunc` with its method, and the
    `Parser.Resolver` field. D22 (a) authorised them, and R-5 justifies them. That makes this
    minor release v1.12.0 ✔.
- **RRULE-002 (test-first, independent review):**
  - Tests fail first (red), all the gates run, and the code is fuzzed ✔.
  - The implementer is `claude-opus-5-5`. Codex reviews each work package, a different vendor ✔.
- **RRULE-003 (public workspace):** the Vikunja samples stay private (C-005, R-10), and no public
  action happens without Kent's sign-off ✔.
- **RRULE-004 (scope):** the milestone 1.12.0 list, D17 (b) by D23, D18, D19 (a), D22 (a) ✔. VTIMEZONE,
  PERIOD values and several RRULEs per set are out of scope ✔.
- **Lenient agreement (C-002):** named exceptions:
  - D19, time parts on a DATE start;
  - D24 (a): indented ignored lines;
  - D25 (b): DATE EXDATE matching.

  Every other change only widens acceptance. The Vikunja lead gets the exact list (C-004).
- **Source compatibility (RRULE-001):** adding `Parser.Resolver` stops unkeyed `Parser{true}`
  literals from compiling. Kent accepted this as D26 (a) on 2026-12-12 (R-5); the changelog names
  the keyed migration.

*Resolved 2026-12-12 (Kent):* D26 (a), accept; Go's compatibility promise allows added struct fields.

No violations; Complexity Tracking is empty.

## Design

### D-1 Content-line reader (FR-001 to FR-006; R-1 to R-4)

A new unexported reader turns input text, or `RRuleSetFromLines` elements, into logical lines.
Each logical line has a name (upper-cased), its parameters (names upper-cased, values unquoted)
and its value. The reader:
1. ends a line at CRLF, LF or CR;
2. joins folds: any line break (CRLF, LF or CR) followed by one space or tab, in both modes (D24 (a));
3. trims each logical line;
4. splits name, parameters and value with a quote-aware scan, so the value starts at the first
   colon outside quotes.

The set parser, the two-line rule form in `strToROption`, `StrToDtStart` and `StrToDatesInLoc` all
read through it. RRULE values are upper-cased before their parts are split (R-3). A fast path
keeps today's split for plain input (R-11).

*Resolved 2026-12-12 (Kent):* D24 (a), every line break folds in both modes (R-2).

### D-2 TZID resolver (FR-007, FR-008; R-5)

`Parser` gains `Resolver TZIDResolver`. Internally the `lenient bool` argument becomes a small
unexported `parseConfig{lenient bool; resolver TZIDResolver}`, passed to every function that reads
a TZID. `parseTZID` tries `time.LoadLocation`, then the resolver, and returns the location plus the
name as read. Error forms are in [data-model.md](data-model.md).

### D-3 DATE values and the round trip (FR-009 to FR-011; R-6, R-7)

- `parsedTime` carries the TZID text as read.
- `Set` carries per-value metadata for RDATE and EXDATE, in unexported parallel slices.
- `Recurrence()` writes each value from valid metadata, or as today.
- A DATE EXDATE excludes every occurrence on that civil date in the occurrence's zone (D25 (b)).

*Resolved 2026-12-12 (Kent):* D25 (b), exclude every occurrence on that date in the occurrence's zone (R-7).

### D-4 RFC rules (FR-012 to FR-014; R-8, R-9)

- `buildRRule` leaves BYHOUR, BYMINUTE and BYSECOND out of its evaluation copies when the options'
  parsed start is a DATE. Parsing, `ROption` and `String()` are unchanged (R-8, revised after
  post-plan review).
- `buildRRule` drops 60 from its evaluation copy of BYSECOND, and marks a rule whose BYSECOND is
  only 60 as empty, so its iterator ends at once.
- `validateBounds` allows 60.

### D-5 Unchanged by design

- the conformance checks of v1.11.0 and their messages;
- the Lenient semantics apart from the named exceptions;
- evaluation of everything else;
- EXRULE (still ignored);
- the last-RRULE-wins set behaviour;
- the exported `StrTo*` signatures;
- the `GetRDate` and `GetExDate` return values.

### Test plan (red first)

- `str_contentline_test.go` (new):
  - FR-001 to FR-006 rows from spec stories 1 and the edge cases, in both modes and through every
    entry point;
  - case rows: `WKST=su`, `BYDAY=-1su`, `VALUE=date`, lower-case `tzid`;
  - quoted values containing `;`, `:` and `,`;
  - unknown parameters on DTSTART, RDATE and EXDATE;
  - `VALUE=PERIOD`, which still fails and names the parameter;
  - repeated TZID or VALUE, still accepted as today (the last TZID wins);
  - D24's indented-ignored-line rows.
- `parser_resolver_test.go` (new):
  - story 2: the mapping, no resolver (exact v1.11.1 error), a failing resolver, and a nil
    location;
  - resolved names containing `;`, `:` and `,`, written quoted, round-tripping;
  - a resolver is never called for a loadable name;
  - round trip with the resolver;
  - concurrent use of one `Parser` with a resolver under `-race`.
- `rruleset_date_test.go` (new):
  - story 3: DATE RDATE and EXDATE output, mixed lists, and D25's rows;
  - the public setters still print as today;
  - a Denver DTSTART set holding both `RDATE:20180223` and
    `RDATE;VALUE=DATE;TZID=America/Denver:20180223`, each printed per the data-model table;
  - resolver-backed DATE and DATE-TIME values round-tripping;
  - controls that must print as today: `RDATE;TZID=UTC:…` (written `…Z`), floating values, and
    `RDATE;VALUE=DATE;TZID=America/Denver:20180223` (midnight Denver, as `TestRDateValueDateStr`
    pins);
  - a modified returned slice falls back to legacy output.
- `str_rfcrules_test.go` (new):
  - the DATE-start time parts: inline, on their own line and shared, in both modes;
    HOURLY, MINUTELY and SECONDLY; BYSETPOS whose only companion is a time part; strict parse,
    print, then strict parse again; `Parser{Lenient: true}.ROption` with `BYHOUR=25` still
    accepted, and `NewRRule` still rejecting it;
  - BYSECOND=60 for every frequency, with COUNT, with UNTIL and with neither;
  - a DATE start with `BYSECOND=60`, which gives the dates (R-9 precedence);
  - lifecycle: `Set.RRule` propagation, `ROption` copies, UNTIL rebuilds, and a public
    `Set.DTStart` restoring BYHOUR's effect;
  - `BYSECOND=0,60` against `BYSECOND=0`, and `NewRRule` directly.
- A round-trip property test over every corpus row in the scope of R-10a (SC-003).
- Red evidence: each test file runs against v1.11.1 first and fails. Tests that reference the new
  API can't compile on v1.11.1; their red step is recorded as such, and the golden comparison
  proves their behaviour.
- Fuzzing: `FuzzParseContentLines` (R-12) for 60 s, and the existing fuzz targets stay green.

### Golden comparison (NFR-001, SC-001, SC-004)

`docs/repro/12-calendar-text-interop/`, as R-10 describes:
- the 09 driver in default and Lenient builds, extended with a build-tagged resolver hook;
- every earlier corpus plus `corpus-content-lines.json`;
- an `overrides.json` that lists each intended difference;
- a sensitivity check: each kind of doctored output is detected.

SC-002 runs privately against the Vikunja samples (R-10).

## Project Structure

### Documentation (this mission)

```
kitty-specs/calendar-text-interop-01M9KNSV/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── contracts/parser-api.md
├── checklists/requirements.md
├── decisions/
├── evidence/          # red runs, gates, golden, bench, fuzz, private sample counts
└── reviews/           # post-plan, WP and post-merge reviews
```

### Source Code (repository root)

```
str.go                       # content-line reader; set parser; DATE metadata; DATE-start time parts
parser.go                    # Parser.Resolver, TZIDResolver, TZIDResolverFunc
civil_time.go                # parsedTime TZID text
rruleset.go                  # per-value metadata, Recurrence output, D25 matching
rrule.go                     # leap second in validateBounds / buildRRule / iterator
str_contentline_test.go      # new
parser_resolver_test.go      # new
rruleset_date_test.go        # new
str_rfcrules_test.go         # new
str_contentline_fuzz_test.go # new: FuzzParseContentLines
parse_bench_test.go          # slow-path cases added
example_parser_test.go       # ExampleParser_resolver
docs/repro/12-calendar-text-interop/{main.go,corpus-content-lines.json,overrides.json,README.md}
CHANGELOG.md, docs/usage.md, docs/limitations.md
```

**Structure Decision**: single package, as today.

## Complexity Tracking

None.

## Implementation Concern Map

### IC-01 — Content-line reader

- **Purpose**: D-1; FR-001 to FR-006.
- **Affected surfaces**: `str.go`, `str_contentline_test.go`, `str_contentline_fuzz_test.go`, `parse_bench_test.go`.
- **Depends on**: nothing (D24 settled the fold rule).
- **Risks**: performance on plain input (R-11 fast path); messages quoting upper-cased text.

### IC-02 — TZID resolver and TZID text

- **Purpose**: D-2; FR-007, FR-008.
- **Affected surfaces**: `parser.go`, `str.go`, `civil_time.go`, `parser_resolver_test.go`, `example_parser_test.go`.
- **Depends on**: IC-01, because the resolver hooks into the reader's TZID handling.
- **Risks**: comparability of `Parser` (R-5); errors with no resolver must stay byte-identical.

### IC-03 — DATE values and round trip

- **Purpose**: D-3; FR-009 to FR-011.
- **Affected surfaces**: `rruleset.go`, `str.go`, `rruleset_date_test.go`.
- **Depends on**: IC-01 for the parameters, and IC-02 for the TZID text. D25 (b) sets the matching.
- **Risks**: the concurrency guarantees of v1.11.1 for `Set.Iterator` must hold with the new slices.

### IC-04 — RFC rules

- **Purpose**: D-4; FR-012 to FR-014.
- **Affected surfaces**: `str.go`, `rrule.go`, `str_rfcrules_test.go`.
- **Depends on**: none.
- **Risks**: the leap second and the v1.8.3 reachability guard; Lenient range checks for cleared parts.

### IC-05 — Golden, round trip, docs and notice

- **Purpose**: NFR-001 to NFR-003, SC-001 to SC-004, FR-015, C-004.
- **Affected surfaces**: `docs/repro/12-calendar-text-interop/`, `CHANGELOG.md`, `docs/usage.md`, `docs/limitations.md`.
- **Depends on**: IC-01 to IC-04.
- **Risks**: the private SC-002 check must leave no sample content in the repository.
