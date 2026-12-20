# Tasks: VTIMEZONE definitions

**Mission:** `vtimezone-01MA87CM` · **Planning branch:** `feat/vtimezone` · **Merge target:** `feat/vtimezone`
**Inputs:**
- `spec.md`: FR-001 to FR-012, NFR-001 to NFR-004, C-001 to C-005, SC-001 to SC-004.
- `plan.md`: IC-01 to IC-04.
- `research.md`: R-1 to R-15.
- `data-model.md`, `contracts/parse-vtimezone.md`, `quickstart.md`.
- The brief `docs/issues/25-vtimezone.md`.

**WP numbers in research.md.** research.md was written before this breakdown:
- its "WP02" (limit calibration and the audit of per-year allocations) is WP03 here, with the iterator changes it relies on in WP02;
- its "WP03" (listing the set writer's fallback lines) is WP04 here.

**Ownership.** No two WPs share a file:
- WP01 builds the structural pass as a unit;
- WP04 wires it, and the zone table, into the parser files.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | `splitComponents` unit tests: compatibility rows, structural errors, nesting, the probe, `AllocsPerRun` | WP01 | |
| T002 | Non-allocating BEGIN/END probe and fast path | WP01 | |
| T003 | Structural pass: stack, candidate selection, error text | WP01 | |
| T004 | VTIMEZONE block collection and nesting rules inside a VTIMEZONE | WP01 | |
| T005 | WP01 gates | WP01 | |
| T006 | Work-cap and mask-reuse tests | WP02 | [P] |
| T007 | Private cumulative work cap on `stopSignal` | WP02 | |
| T008 | Capped iterator constructor shared across observances | WP02 | |
| T009 | `nwdaymask` and `wnomask` reuse; audit of per-year allocation in `rebuild` | WP02 | |
| T010 | WP02 gates, including the context benchmarks with benchstat | WP02 | |
| T011 | Compiler tests: validation, offsets, Outlook, ties, horizon, profile, zero instants, type 0 | WP03 | |
| T012 | `tzif.go`: TZif v2 encoder with reserved type 0 | WP03 | |
| T013 | VTIMEZONE reader and validation, with line and list limits | WP03 | |
| T014 | Onset expansion and the static weighted cost | WP03 | |
| T015 | Timeline: sort, ties, prune, type 0, profile, type and abbreviation caps | WP03 | |
| T016 | `ParseVTimezone` and its example | WP03 | |
| T017 | Compile benchmark and calibration (NFR-002) | WP03 | |
| T018 | WP03 gates and mutation runs | WP03 | |
| T019 | Integration tests over all ten entry points | WP04 | |
| T020 | Wire `splitComponents` into both parse paths | WP04 | |
| T021 | Parse-local zone table and `loadTZID` precedence | WP04 | |
| T022 | Writer: quoting fallbacks, the UTC-name fix, and the documented UTC-named zone limit | WP04 | |
| T023 | WP04 gates and mutation runs | WP04 | |
| T024 | IANA oracle test (go1.19) | WP05 | [P] |
| T025 | Fuzz targets `FuzzVTimezone` and `FuzzComponents` (go1.18) | WP05 | [P] |
| T026 | Comparator 25, and comparator 12 against v1.14.0 | WP05 | [P] |
| T027 | NFR-003 benchmarks and benchstat | WP05 | [P] |
| T028 | dateutil `tzical` differential (evidence only) | WP05 | [P] |
| T029 | Docs, CHANGELOG and feature comparison | WP05 | |
| T030 | Evidence record and the consolidated mutation table | WP05 | |

## WP01: Read text by component

- **Prompt:** [tasks/WP01-components.md](tasks/WP01-components.md)
- **Priority:** P1, first. **Requirements:** FR-001, FR-002, FR-003, NFR-003.
- **Goal:** an internal `splitComponents` that returns the candidate component's property lines and the raw VTIMEZONE blocks. It is an allocation-free no-op for text with no BEGIN or END line.
- **Independent test:** the T001 unit tests pass. The fast path makes 0 allocations. Each structural error is reported with the brief's text.

Subtasks:

T001 `splitComponents` unit tests (WP01)
T002 Probe and fast path (WP01)
T003 Structural pass (WP01)
T004 VTIMEZONE collection and nesting (WP01)
T005 WP01 gates (WP01)

**Dependencies:** none. **Risks:**
- an allocation on the fast path;
- touching a malformed zone-free line, which would change its error.

## WP02: Iterator work cap and mask reuse

- **Prompt:** [tasks/WP02-iterator-work-cap.md](tasks/WP02-iterator-work-cap.md)
- **Priority:** P1. **Requirements:** NFR-002, C-002.
- **Goal:**
  - A private, cumulative work cap that stops a capped iterator inside one `Next`, through the existing charge path.
  - `rebuild` reuses its per-year masks.
  - Ordinary and context iteration are unchanged.
- **Independent test:**
  - a never-matching yearly rule under a small cap stops with a cap error inside one `Next`;
  - with no cap, results and polls are unchanged;
  - mask reuse gives identical results and fewer allocations.

Subtasks:

T006 Work-cap and mask-reuse tests (WP02)
T007 Cumulative cap on `stopSignal` (WP02)
T008 Capped iterator constructor (WP02)
T009 Mask reuse and allocation audit (WP02)
T010 WP02 gates (WP02)

**Dependencies:** none. **Risks:** a slowdown on the hot charge path; a stale mask value leaking between years.

## WP03: VTIMEZONE compiler and `ParseVTimezone`

- **Prompt:** [tasks/WP03-vtimezone-compiler.md](tasks/WP03-vtimezone-compiler.md)
- **Priority:** P1. **Requirements:** FR-005 to FR-009, NFR-002, C-001, C-002, C-004.
- **Goal:** one VTIMEZONE becomes a `*time.Location` through TZif v2 data, within the measured bounds, and `ParseVTimezone` exposes it.
- **Independent test:**
  - the T011 tests pass;
  - the compile benchmark meets 250 ms and 64 MB beyond baseline for the worst accepted input;
  - each fixture just over a limit is rejected within the same bounds.

Subtasks:

T011 Compiler tests (WP03)
T012 TZif encoder (WP03)
T013 Reader and validation (WP03)
T014 Onset expansion and static cost (WP03)
T015 Timeline (WP03)
T016 `ParseVTimezone` (WP03)
T017 Compile benchmark and calibration (WP03)
T018 WP03 gates (WP03)

**Dependencies:**
- WP01, for `ParseVTimezone`'s VCALENDAR wrapper;
- WP02, for the work cap.

**Risks:**
- weights in the static cost that reject a realistic zone;
- type 0 referenced by a transition;
- a horizon that ends too early.

## WP04: Parsing with defined zones, and writing them back

- **Prompt:** [tasks/WP04-integration-writer.md](tasks/WP04-integration-writer.md)
- **Priority:** P1. **Requirements:** FR-001, FR-003, FR-004, FR-010, FR-011, NFR-001.
- **Goal:**
  - All ten entry points read components and use VTIMEZONE definitions first, with one location per definition per parse.
  - The writer quotes punctuated names and stops writing `Z` for a DTSTART in a non-zero-offset location named `UTC`.
- **Independent test:**
  - the brief's misread example and the Outlook event give the hand-computed occurrences in both modes;
  - Resolver calls for undefined names are unchanged;
  - golden rows outside R-7's list are byte-identical.

Subtasks:

T019 Integration tests (WP04)
T020 Wiring (WP04)
T021 Zone table and precedence (WP04)
T022 Writer changes (WP04)
T023 WP04 gates (WP04)

**Dependencies:** WP01, WP03. **Risks:**
- Resolver call count or order changing for undefined names;
- a table shared between parses;
- a golden difference outside R-7's rows.

## WP05: Verification, evidence and documentation

- **Prompt:** [tasks/WP05-verification-docs.md](tasks/WP05-verification-docs.md)
- **Priority:** P1. **Requirements:** FR-012, NFR-001, NFR-003, NFR-004, C-003, C-005, SC-001 to SC-004.
- **Goal:** prove the whole against IANA, fuzzing, the golden comparators, benchmarks and dateutil, and document it for users.
- **Independent test:**
  - 0 oracle mismatches;
  - 60 s per fuzz target with no failure;
  - 0 unexpected golden differences;
  - benchstat within NFR-003;
  - docs and CHANGELOG pass `go run ./tools/changelog check`.

Subtasks:

T024 IANA oracle (WP05)
T025 Fuzz targets (WP05)
T026 Comparators (WP05)
T027 NFR-003 benchmarks (WP05)
T028 dateutil differential (WP05)
T029 Docs and CHANGELOG (WP05)
T030 Evidence record (WP05)

**Dependencies:** WP04. No library code changes in this WP, except a fix that evidence proves necessary, recorded with its reason.

## Sequencing

WP01 and WP02 can run in parallel. WP03 follows both, WP04 follows WP03, and WP05 comes last.

## MVP

WP01 to WP04 deliver the feature. WP05 is the release evidence.
