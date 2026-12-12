# Work Packages: Calendar-text interoperability (milestone 1.12.0)

**Inputs:**
- `spec.md` (amended 2026-12-12 for D19, D22, D23 and R-10a);
- `plan.md` (D-1 to D-5, the test plan, the golden comparison, IC-01 to IC-05);
- `research.md` (R-1 to R-13, R-10a), `data-model.md`, `contracts/parser-api.md`, `quickstart.md`;
- `reviews/post-plan-review-1.md` and `reviews/post-plan-review-2.md`;
- the brief `docs/issues/12-calendar-text-interop.md` (on `feat/calendar-text-interop` since 08c2909).

Kent's settled decisions: D16, D17 (b) by D23, D18 (a), D19 (a), D21, D22 (a), D24 (a), D25 (b),
D26 (a), and the R-10a round-trip scope.

**Tests**: required by the charter (RRULE-002) and the spec (NFR-001 to NFR-003). Every new test is
red on v1.11.1 first. A test that cannot compile on v1.11.1 because it uses the new API records that
as its red step; the golden comparison proves its behaviour.

**Organization**: six work packages, one per implementation concern, with the verification and the
documentation split out so each package stays reviewable.

| WP | Concern | Owns | Depends on |
|---|---|---|---|
| WP01 | Content-line reader (IC-01) | `str.go`, `parser.go`, `str_contentline_test.go` | none |
| WP02 | TZID resolver (IC-02) | `resolver.go`, `civil_time.go`, `parser_resolver_test.go`, `example_parser_test.go` | WP01 |
| WP03 | DATE values and DATE EXDATE matching (IC-03) | `rruleset.go`, `rruleset_date_test.go` | WP01, WP02 |
| WP04 | RFC rules: DATE-start time parts, leap second (IC-04) | `rrule.go`, `str_rfcrules_test.go` | none |
| WP05 | Verification: golden, round trip, fuzz, benchmarks (IC-05) | `docs/repro/12-calendar-text-interop/**`, `str_roundtrip_test.go`, `str_contentline_fuzz_test.go`, `parse_bench_test.go` | WP01 to WP04 |
| WP06 | Changelog and documentation (IC-05) | `CHANGELOG.md`, `docs/usage.md`, `docs/limitations.md` | WP01 to WP05 |

**Recorded deviations from plan.md's file list (D-1 of the autonomous-run protocol: durable and
reviewable):**
- The resolver types live in a new `resolver.go`, owned by WP02, rather than in `parser.go`. WP01
  owns `parser.go` because `Parser.RRuleSet` splits lines, which the reader replaces. WP02 adds the
  `Resolver` field to `Parser` as a recorded out-of-map edit.
- `parseConfig` is introduced by WP01 with only `lenient`, so WP02's later edit to `str.go` is
  confined to TZID reading and DTSTART output.

**Out-of-map edits** (each recorded in the WP's history with a one-line rationale):
- WP02: `parser.go` (the `Resolver` field and its doc comment); `str.go` (pass the resolver into
  TZID reading, keep the TZID text in `parsedTime`, write a resolver name in DTSTART output).
- WP03: `str.go` (the set parser stores each RDATE and EXDATE value's metadata).
- WP04: none expected. If `str.go` needs a change, record it.
- WP05: none.
- WP06: none. `docs/features.json` is *not* changed here: its runbook allows `compared.rrulego` to
  move only to a released version, so it is updated in the release step.

**Lanes.** WP04 has no dependency and may run in its own lane. The others run in sequence.

## Subtask Format: `[Txxx] [P?] Description`

- **[P]** marks a subtask safe to run in parallel with others (different files).
- Subtask completion is recorded with `spec-kitty agent tasks mark-status`, not by editing rows.

## Subtask Index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Red tests for the reader, all entry points, both modes | WP01 | |
| T002 | Logical-line splitter: line endings and D24 folding | WP01 | |
| T003 | Content-line scanner: name, quote-aware parameters, value | WP01 | |
| T004 | `parseConfig`, and the set parser on the reader | WP01 | |
| T005 | DTSTART, RDATE and EXDATE parameters; rule-only entry points | WP01 | |
| T006 | Fast path for plain input | WP01 | |
| T007 | Gates and evidence | WP01 | |
| T008 | Red tests for the resolver | WP02 | |
| T009 | `TZIDResolver`, `TZIDResolverFunc`, `Parser.Resolver` | WP02 | |
| T010 | TZID reading through the resolver, errors E-3 and E-4 | WP02 | |
| T011 | `parsedTime.hasTZID` and `tzid`; DTSTART output of a resolver name | WP02 | |
| T012 | `ExampleParser_resolver` and concurrency under `-race` | WP02 | [P] |
| T013 | Gates and evidence | WP02 | |
| T014 | Red tests for DATE output and DATE EXDATE matching | WP03 | |
| T015 | Per-value metadata slices on `Set`, kept aligned by every mutator | WP03 | |
| T016 | The set parser records RDATE and EXDATE metadata | WP03 | |
| T017 | `Recurrence()` output table | WP03 | |
| T018 | DATE EXDATE matching in `Set.Iterator` (D25 (b)) | WP03 | |
| T019 | Gates and evidence | WP03 | |
| T020 | Red tests for DATE-start time parts and the leap second | WP04 | |
| T021 | `buildRRule` ignores time parts when the parsed start is DATE | WP04 | |
| T022 | Leap second: bounds, evaluation copy, `empty` rule | WP04 | |
| T023 | Lifecycle: rebuilds, `Set` propagation, `ROption` copies | WP04 | |
| T024 | Gates and evidence | WP04 | |
| T025 | Golden comparator against v1.11.1, with resolver hook | WP05 | |
| T026 | `corpus-content-lines.json` and `overrides.json` | WP05 | [P] |
| T027 | Round-trip property test over every corpus (R-10a scope) | WP05 | [P] |
| T028 | `FuzzParseContentLines` | WP05 | [P] |
| T029 | Slow-path benchmarks and the interleaved v1.11.1 comparison | WP05 | [P] |
| T030 | Private SC-002 check against the Vikunja samples | WP05 | |
| T031 | Gates, Go 1.16.15 run, and evidence | WP05 | |
| T032 | `CHANGELOG.md` Unreleased entries | WP06 | |
| T033 | `docs/usage.md`: calendar text, resolver, DATE values | WP06 | [P] |
| T034 | `docs/limitations.md` updates | WP06 | [P] |
| T035 | The C-004 acceptance-change list for the Vikunja lead | WP06 | |
| T036 | Changelog check and final gates | WP06 | |

---

## Work Package WP01: Content-line reader (Priority: P1) 🎯 MVP

**Goal**: plan D-1. Every rule and set entry point reads calendar text through one unexported
reader: CRLF, LF and CR line endings; folding by D24 (a); case-insensitive names and enumerated
values; quote-aware parameters; unknown parameters ignored; VALUE other than DATE or DATE-TIME
rejected by name.
**Independent test**: `str_contentline_test.go`, red on v1.11.1.
**Prompt**: `tasks/WP01-content-line-reader.md`

### Included Subtasks

T001 Red tests for the reader, all entry points, both modes (WP01)
T002 Logical-line splitter: line endings and D24 folding (WP01)
T003 Content-line scanner: name, quote-aware parameters, value (WP01)
T004 `parseConfig`, and the set parser on the reader (WP01)
T005 DTSTART, RDATE and EXDATE parameters; rule-only entry points (WP01)
T006 Fast path for plain input (WP01)
T007 Gates and evidence (WP01)

### Implementation Notes

- The reader is the only place lines are split. `Parser.RRuleSet` stops splitting on `\n` itself.
- Inputs v1.11.1 rejects and that stay rejected keep their exact error text, unless WP05's
  `overrides.json` lists them with a reason.

### Dependencies

None.

### Risks & Mitigations

- Parse performance: the fast path (T006); WP05 measures it.
- Error text drift on still-rejected input: golden comparison in WP05; keep today's messages.

---

## Work Package WP02: TZID resolver (Priority: P2)

**Goal**: plan D-2 and the contract. `Parser.Resolver` maps TZIDs Go cannot load; errors E-1, E-3
and E-4; the TZID text as read is kept and written back for resolver zones.
**Independent test**: `parser_resolver_test.go`; `ExampleParser_resolver`.
**Prompt**: `tasks/WP02-tzid-resolver.md`

### Included Subtasks

T008 Red tests for the resolver (WP02)
T009 `TZIDResolver`, `TZIDResolverFunc`, `Parser.Resolver` (WP02)
T010 TZID reading through the resolver, errors E-3 and E-4 (WP02)
T011 `parsedTime.hasTZID` and `tzid`; DTSTART output of a resolver name (WP02)
T012 [P] `ExampleParser_resolver` and concurrency under `-race` (WP02)
T013 Gates and evidence (WP02)

### Dependencies

Depends on WP01 (the reader's TZID handling and `parseConfig`).

### Risks & Mitigations

- `Parser` comparability (R-5): a test compares `Parser{}` and `Parser{Lenient: true}` values.
- No-resolver errors must stay byte-identical (E-1).

---

## Work Package WP03: DATE values and DATE EXDATE matching (Priority: P2)

**Goal**: plan D-3. DATE RDATE and EXDATE values read without a TZID print as `VALUE=DATE`;
resolver zones print by name; everything else prints as today; a DATE EXDATE excludes every
occurrence on its civil date (D25 (b)).
**Independent test**: `rruleset_date_test.go`.
**Prompt**: `tasks/WP03-date-values.md`

### Included Subtasks

T014 Red tests for DATE output and DATE EXDATE matching (WP03)
T015 Per-value metadata slices on `Set`, kept aligned by every mutator (WP03)
T016 The set parser records RDATE and EXDATE metadata (WP03)
T017 `Recurrence()` output table (WP03)
T018 DATE EXDATE matching in `Set.Iterator` (D25 (b)) (WP03)
T019 Gates and evidence (WP03)

### Dependencies

Depends on WP01 and WP02.

### Risks & Mitigations

- The v1.11.1 concurrency guarantees for `Set.Iterator`: copy the metadata at iterator creation;
  `go test -race` with the existing concurrency tests.

---

## Work Package WP04: RFC rules (Priority: P3)

**Goal**: plan D-4. With a DATE DTSTART, BYHOUR, BYMINUTE and BYSECOND are ignored at evaluation in
both modes; BYSECOND=60 is accepted and never occurs; a rule whose only second is 60 is empty.
**Independent test**: `str_rfcrules_test.go`.
**Prompt**: `tasks/WP04-rfc-rules.md`

### Included Subtasks

T020 Red tests for DATE-start time parts and the leap second (WP04)
T021 `buildRRule` ignores time parts when the parsed start is DATE (WP04)
T022 Leap second: bounds, evaluation copy, `empty` rule (WP04)
T023 Lifecycle: rebuilds, `Set` propagation, `ROption` copies (WP04)
T024 Gates and evidence (WP04)

### Dependencies

None.

### Risks & Mitigations

- The v1.8.3 unreachable-set guard: an empty rule ends before the generation loop.
- `OrigOptions` and `String()` must keep every part as given.

---

## Work Package WP05: Verification (Priority: P1)

**Goal**: NFR-001 to NFR-003 and SC-001 to SC-004. A golden comparator against the published
v1.11.1, the content-line corpus with every intended difference listed, the round-trip property,
fuzzing, benchmarks and the private sample check.
**Independent test**: `go run ./docs/repro/12-calendar-text-interop/main.go` passes and detects
every sensitivity case.
**Prompt**: `tasks/WP05-verification.md`

### Included Subtasks

T025 Golden comparator against v1.11.1, with resolver hook (WP05)
T026 [P] `corpus-content-lines.json` and `overrides.json` (WP05)
T027 [P] Round-trip property test over every corpus (R-10a scope) (WP05)
T028 [P] `FuzzParseContentLines` (WP05)
T029 [P] Slow-path benchmarks and the interleaved v1.11.1 comparison (WP05)
T030 Private SC-002 check against the Vikunja samples (WP05)
T031 Gates, Go 1.16.15 run, and evidence (WP05)

### Dependencies

Depends on WP01, WP02, WP03 and WP04.

### Risks & Mitigations

- Overrides copied from candidate output would make the comparison vacuous: expected values are
  written by hand from the RFC and the spec.
- Sample content leaking into the repository (C-005): the check reads a directory given on the
  command line and prints only counts.

---

## Work Package WP06: Changelog and documentation (Priority: P2)

**Goal**: FR-015 and C-004. Consumer-facing Unreleased entries; usage and limitations docs; the
exact acceptance-change list for the Vikunja lead.
**Independent test**: `go run ./tools/changelog check`.
**Prompt**: `tasks/WP06-changelog-and-docs.md`

### Included Subtasks

T032 `CHANGELOG.md` Unreleased entries (WP06)
T033 [P] `docs/usage.md`: calendar text, resolver, DATE values (WP06)
T034 [P] `docs/limitations.md` updates (WP06)
T035 The C-004 acceptance-change list for the Vikunja lead (WP06)
T036 Changelog check and final gates (WP06)

### Dependencies

Depends on WP01 to WP05.

### Risks & Mitigations

- Private material in public docs: no mission IDs, bus traffic, sample content or home paths.
