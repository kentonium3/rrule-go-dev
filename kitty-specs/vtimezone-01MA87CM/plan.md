# Implementation Plan: VTIMEZONE definitions

**Branch**: `kitty/mission-vtimezone-01MA87CM` → `feat/vtimezone` → PR to `main` | **Date**: 2026-12-19 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/vtimezone-01MA87CM/spec.md`; design brief `docs/issues/25-vtimezone.md` (merged to `main` in 2569cfa, rrule-go-dev#45). The 1.15.0 charter merged to `main` in 7f33236 (#46). `main` was merged into `feat/vtimezone` and this branch in db948fa, so both are in the mission's ancestry.

**Engineering alignment:** the brief, reviewed by Codex in five rounds (round 5 GO, 2026-12-19), with Kent's decisions D-A to D-E. Kent confirmed the requirement set on 2026-12-19. No planning question remains open. The plan-phase findings are in research.md (R-1 to R-11), including two design corrections: R-10 (Outlook's DTSTART) and the horizon in R-2, now local year 9999 under Kent's 2026-12-18 scope rule.

## Summary

Read calendar text by component, and read VTIMEZONE definitions into `*time.Location` values:
- **Structural pass:** after line splitting, a new pass keeps nested components' lines out of the rule or set. It is a no-op without BEGIN/END lines.
- **Compiler:** each VTIMEZONE becomes TZif v2 data with every transition written out to the end of local year 9999, loaded with `time.LoadLocationFromTZData`. Onsets come from the existing recurrence iterator in a fixed zone. A static weighted cost is checked before iteration, and a private work cap on the iterator's existing charge path backs it up inside the scan. Onsets are collected, sorted globally, then pruned.
- **Precedence:** defined zones take precedence over `time.LoadLocation` inside one parse.
- **API:** one exported function, `ParseVTimezone`, serves zones stored apart from rule text.
- **Writer:** it quotes TZIDs for locations used in code, and stops writing `Z` for a non-UTC location named `UTC`.

## Technical Context

**Language/Version**: Go; module minimum 1.16 (go.mod), tested on 1.16.15 and the current stable 1.27.3
**Primary Dependencies**: standard library only (`time`, `encoding/binary`, `archive/zip` in tests); no new module dependency (C-002)
**Storage**: N/A (in-memory TZif bytes per parse)
**Testing**: `go test ./...`, `-race`, `go vet`, `gofmt -l`; fuzz targets `FuzzVTimezone` and `FuzzComponents` (go1.18 tag), 60 s each, plus `FuzzIterate`; IANA oracle test (go1.19 tag); golden comparators 12 and new 25 against a v1.14.0 tree; dateutil `tzical` differential (scratchpad only); benchstat for NFR-003
**Target Platform**: any Go platform (CI: Linux, macOS, Windows; Go 1.16.x and stable)
**Project Type**: single Go library package at the repository root
**Performance Goals**: zone-free parse no more than 5% slower (geomean, 10 runs); queries on a compiled zone no more than 15% slower than on IANA's (measured faster in R-1)
**Constraints**: worst accepted VTIMEZONE compiles in at most 250 ms and 64 MB, and a whole parse within 4× that; budgets in research R-3; byte-identical results for text with no BEGIN or END line
**Scale/Scope**: about 16,000 transitions (150 KB of TZif) per ordinary zone; at most 64 zones per parse

## Charter Check

The charter is `.kittify/charter/charter.md`, scoped to 1.15.0 by rrule-go-dev#46 (7f33236, in this branch's ancestry).

| Rule | Status |
|---|---|
| RFC 5545 normative | Pass. Each behaviour change is an RFC correction: components (§3.6, §3.6.5), definitions (§3.2.19), quoting (§3.2), and `Z` only for UTC (§3.3.5). R-10 follows §3.8.5.3. |
| Exported API compatible; additions justified; minor release | Pass. The one addition, `ParseVTimezone`, is justified in contracts/parse-vtimezone.md (D-A). |
| Byte-identical outside the issue | Pass by design. The fast path leaves text without BEGIN/END untouched (R-4), the golden comparison runs against v1.14.0, and the writer changes affect only names containing `;`, `:` or `,`, or a non-UTC location named `UTC`, none of which are loadable IANA names (R-7). |
| No new dependencies; Go 1.16 minimum | Pass. The oracle test uses a go1.19 build tag and the fuzz targets a go1.18 tag, as existing tests do. |
| Crash/hang on accepted input in scope | Pass. Budgets and limits (R-3), and fuzz targets that assert bounds. |
| Test-first; different implementer and reviewer models | Pass. Each WP's regression tests are red on v1.14.0 first. Implementer Claude Opus 5.5; reviewer Codex. |
| Notify the Vikunja lead of acceptance changes | Done 2026-12-19. They replied there is no impact. |
| Public repo hygiene | Pass. No private material, and no vendor named in public copy. |

## Project Structure

### Documentation (this mission)

```
kitty-specs/vtimezone-01MA87CM/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── contracts/parse-vtimezone.md
├── checklists/requirements.md
└── tasks.md, tasks/ (created by /spec-kitty.tasks)
```

### Source Code (repository root)

```
components.go            # new: splitComponents, candidate selection, structural errors (IC-01)
vtimezone.go             # new: VTIMEZONE reader, validation, onset expansion, budgets, profile (IC-02)
tzif.go                  # new: TZif v2 encoder with reserved type 0 (IC-02)
rrule.go                 # stopSignal: private work cap; rebuild reuses nwdaymask (IC-02)
str.go                   # call splitComponents on both paths; zone table in parseConfig; loadTZID precedence; writer fallback (IC-03)
resolver.go              # loadTZID consults the parse's zone table first (IC-03)
parser.go                # ParseVTimezone doc cross-reference only if needed
components_test.go       # new: compatibility rows, structural errors, all ten entry points
vtimezone_test.go        # new: validation, offsets, R-10 Outlook shape, ties, horizon, profile, limits
vtimezone_oracle_test.go # new, go1.19: IANA oracle (NFR-004)
vtimezone_fuzz_test.go   # new, go1.18: FuzzVTimezone, FuzzComponents
vtimezone_bench_test.go  # new: compile budget (NFR-002), query and parse benchmarks (NFR-003)
example_vtimezone_test.go# new: ParseVTimezone example
docs/repro/25-vtimezone/main.go  # new: golden rows against a v1.14.0 tree
docs/usage.md, docs/limitations.md, CHANGELOG.md, docs/features.json, docs/features.md
```

**Structure Decision**: a single package at the repository root, as in every earlier mission.

## Implementation Concern Map

### IC-01 — Components

- **Purpose:** read text by component so nested lines never become set or rule properties (FR-001 to FR-003).
- **Relevant requirements:** FR-001, FR-002, FR-003, NFR-001, NFR-003 (parse side).
- **Affected surfaces:** `components.go`; `str.go` (`strToROption`, `strSliceToRRuleSet` call sites); tests.
- **Sequencing:** none. Until IC-03, VTIMEZONE blocks are collected and their TZIDs resolve as today.
- **Risks:**
  - The fast path must return before any allocation.
  - Error text for zone-free malformed input must not change.
  - The ROption path accepts one or two property lines after selection, as today.

### IC-02 — VTIMEZONE compiler

- **Purpose:** turn one VTIMEZONE into a location, standalone (FR-005 to FR-009).
- **Relevant requirements:** FR-005, FR-006, FR-007, FR-008, FR-009, NFR-002, part of NFR-004 (fuzz).
- **Affected surfaces:** `vtimezone.go`, `tzif.go`, `ParseVTimezone`; tests and benchmarks.
- **Sequencing:** none. It can proceed beside IC-01; `ParseVTimezone` uses IC-01's splitter only for its optional VCALENDAR wrapper, so it depends on IC-01 for that one call.
- **Risks:**
  - The observance RRULE path must bypass `validateTimePair` (R-2).
  - Streaming with `Next`, not `All()`.
  - The scan budget counts years, including for rules that never match (R-3).
  - Type 0 is never referenced (R-5).
  - The R-10 DTSTART rule.
  - UNTIL and COUNT bound the rule, not the RDATEs.
  - Only RFC rule parts are allowed in an observance RRULE.
  - The work cap must not change ordinary or cancellable iteration, which the existing context tests and benchmarks guard.
  - `nwdaymask` reuse must be invisible to results (golden comparison, Clone tests).

### IC-03 — Integration and writing

- **Purpose:** use defined zones in parsing, with identity and quoting (FR-004, FR-010, FR-011).
- **Relevant requirements:** FR-004, FR-010, FR-011, NFR-001.
- **Affected surfaces:** `str.go`, `resolver.go`, `rruleset.go` (writer only if needed); integration tests; comparator 25.
- **Sequencing:** after IC-01 and IC-02.
- **Risks:**
  - Resolver call order and count for undefined names.
  - #41 S1 eligibility with defined zones (one pointer per parse).
  - Concurrency, so two parses never share a table.
  - Clone.
  - Quoting fallback and the `UTC`-name fix must leave golden output unchanged.

### IC-04 — Verification and documentation

- **Purpose:** prove the whole against the oracle and document it (FR-012, NFR-003, NFR-004).
- **Relevant requirements:** FR-012, NFR-003, NFR-004, SC-001 to SC-004.
- **Affected surfaces:** `vtimezone_oracle_test.go`, the fuzz and bench files, the docs and CHANGELOG, `docs/features.json`, and the regenerated `docs/features.md`.
- **Sequencing:** after IC-03.
- **Risks:**
  - Oracle zones that break the profile must be listed and asserted to be rejected, not skipped silently.
  - The dateutil differences must match the listed ones exactly.

## Complexity Tracking

| Item | Why needed | Simpler alternative rejected because |
|------|-----------|--------------------------------------|
| A hand-written TZif encoder | Go makes a changing-offset location only from TZif data | No other constructor exists (R-1) |
| Scan-unit budget | Sparse yearly rules scan without producing onsets (R-2) | Counting onsets alone misses them (Codex round 1, finding 2) |
| Writer quoting and UTC-name fix | Defined zones can have names the writer mishandles today | Documenting the limit leaves unreadable or wrong output (R-7) |

## Review record

- **Design brief:** Codex, five rounds on 2026-12-19 (NO-GO with 15, 7, 4 and 3 findings, then GO). Kent approved decisions D-A to D-E on 2026-12-19.
- **Post-plan review 1:** Codex, 2026-12-19. NO-GO with 1 blocker, 7 major and 4 minor findings, all accepted (research R-11). The blocker was the brief and charter missing from the mission ancestry, fixed in db948fa. The main design changes:
  - the horizon moves to local year 9999;
  - an in-iterator work cap enforces the scan budget;
  - allocation is bounded, with mask reuse and a clock-table cap;
  - pruning happens on the global timeline;
  - RDATEs are independent of UNTIL and COUNT;
  - observance rules allow RFC rule parts only;
  - the pre-first DST convention follows the brief.
- **Post-plan review 2:** Codex, 2026-12-19. NO-GO with 5 major and 1 minor findings, all accepted (research R-12):
  - a static weighted cost is checked before iteration, with the iterator cap as backstop;
  - `wnomask` is reused too;
  - unfolding cost is scoped against the zone-free baseline;
  - the supported domain for compiled zones ends at 9999-12-31 00:00 UTC;
  - the UTC-name fix is limited to the DTSTART fallback;
  - onset records keep the observance index.
- **Post-plan review 3:** Codex, 2026-12-19. NO-GO with 5 major and 1 minor findings, all resolved (research R-13). Kent decided two of them on 2026-12-19:
  - NFR-002 is measured beyond the zone-free baseline;
  - compiled zones' range ends at 9999-12-31 00:00 UTC (C-004).
- **Post-plan review 4:** Codex, 2026-12-19. NO-GO with 1 major and 1 minor finding, both resolved (research R-14): no depth limit for zone-free text, and zero-instant sentinels.
- **Post-plan review 5:** Codex, 2026-12-19. **GO.** Its one minor finding, the sign of the zero-instant shift, is resolved (R-15).
