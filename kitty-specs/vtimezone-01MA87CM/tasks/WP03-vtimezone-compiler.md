---
work_package_id: WP03
title: VTIMEZONE compiler and ParseVTimezone
dependencies:
- WP01
- WP02
requirement_refs:
- FR-005
- FR-009
- NFR-002
- C-001
- C-002
- C-004
- FR-006
- FR-007
- FR-008
planning_base_branch: feat/vtimezone
merge_target_branch: feat/vtimezone
branch_strategy: Planning artifacts for this mission were generated on feat/vtimezone. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/vtimezone unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-vtimezone-01MA87CM
base_commit: 27d8df55a4ec9dc0dde7d3894d674bbab8c23050
created_at: '2026-12-20T01:43:09.117838+00:00'
subtasks:
- T011
- T012
- T013
- T014
- T015
- T016
- T017
- T018
phase: Phase 2 - Core
agent: claude
history:
- at: '2026-12-20T00:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: vtimezone.go
create_intent:
- vtimezone.go
- tzif.go
- vtimezone_test.go
- tzif_test.go
- vtimezone_bench_test.go
- example_vtimezone_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- vtimezone.go
- tzif.go
- vtimezone_test.go
- tzif_test.go
- vtimezone_bench_test.go
- example_vtimezone_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP03 – VTIMEZONE compiler and `ParseVTimezone`

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read `AGENTS.md`, and this mission's `spec.md`, `plan.md`, `research.md` (all of R-1 to R-15), `data-model.md` and `contracts/parse-vtimezone.md` in full. The brief `docs/issues/25-vtimezone.md` §2 to §6 has the background. research.md calls this WP's calibration step "WP02"; it is this WP.

---

## Objective

Compile one VTIMEZONE block (WP01's `vtzSource`) into a `*time.Location`:
- **Validate** it.
- **Expand** each observance's onsets with the existing iterator, in a fixed zone, under WP02's work cap and a static cost check made first.
- **Build** a global timeline, check the zone profile, and encode TZif v2 with a reserved type 0.
- **Load** it with `time.LoadLocationFromTZData`.

Expose it as `ParseVTimezone(text string) (*time.Location, error)`, the mission's only new exported identifier.

Also provide the internal entry WP04 needs to compile every VTIMEZONE of one parse under a shared parse-level budget. For example:

```go
// compileZones compiles each block under one parse budget. It returns the
// locations keyed by exact TZID, and fails on the first error in source order.
func compileZones(zones []vtzSource) (map[string]*time.Location, error)
```

**Duplicate TZIDs in one parse are an error** (FR-003). Detect them here, since the TZID is only known after reading, and name both line numbers.

## Branch Strategy

- **Planning branch:** `kitty/mission-vtimezone-01MA87CM`, which targets `feat/vtimezone`. Merge target: `feat/vtimezone`.
- **Where you work:** the lane worktree from `lanes.json`.
- **Command:** `spec-kitty agent action implement WP03 --agent claude --mission vtimezone-01MA87CM`

## Ground rules

- **API:** exactly one exported identifier, `ParseVTimezone` (C-001). Go 1.16 (C-002), standard library only.
- **Files you may not edit:** `str.go`, `parser.go`, `resolver.go` and `rruleset.go` belong to WP04, and `rrule.go` to WP02. Use their internals read-only:
  - `logicalLines`, `splitContentLine`, `splitParamsValue`, `splitParams`, `paramParts` and `asciiUpper`;
  - the rule-part parser through `strToROption`;
  - `NewRRule`;
  - WP02's capped iterator and `workCap`.

  If you need a change in one of those files, stop and raise it. Don't edit around it.
- **Streaming:** iterate with `Next`, never `All()`.
- **Test-first:** T011 is written and red first. Record the red run.
- **Error format:** every error starts `VTIMEZONE <tzid>:`, or `VTIMEZONE (line N):` before the TZID is known, and names the property or the limit (data-model "Errors"). Plain `error` values only.

## Subtasks

### T011 Tests first (`vtimezone_test.go`, `tzif_test.go`)

Write a slow **reference evaluator** in the test file. Given an observance list, it computes the offset at an instant by brute force from the expanded onsets. Use it as the oracle for compiled zones in the cases below and for WP05's fuzz target, and export it within the package's tests only.

**Validation (FR-006).** Each of these is an error naming the TZID and the property:
- no TZID, or two TZIDs; no observance;
- a missing or second DTSTART, TZOFFSETFROM or TZOFFSETTO; two RRULEs;
- DTSTART or RDATE with `Z`, with TZID, with VALUE=DATE, or with VALUE=PERIOD;
- UNTIL not UTC;
- offsets `+2400`, `-240000`, `+0060`, `+000060`, `-0000` and `-000000`; an offset with no sign;
- FREQ other than YEARLY;
- an inline `DTSTART` or `BYEASTER` part;
- an unknown rule part (only the RFC parts are allowed, R-2);
- a list part over 64 values;
- a BYHOUR × BYMINUTE × BYSECOND product over 24;
- a TZNAME containing a control character, which cannot go into the TZif abbreviation table.

**Ignored:** `X-` properties, LAST-MODIFIED, TZURL, RFC 7808 properties and COMMENT.

**TZID handling:** `TZID:Foo\,Bar` decodes to `Foo,Bar`, and `TZID:/Example/Zone` keeps its leading `/`.

**Offsets and ties (FR-007):**
- an onset converted with TZOFFSETFROM, not TZOFFSETTO. Mutation: TZOFFSETTO must turn it red;
- source-order independence: STANDARD first versus DAYLIGHT first, and observances shuffled, give identical offsets at every sample;
- equivalent simultaneous onsets count once;
- conflicting simultaneous onsets are an error;
- tied earliest onsets with different TZOFFSETFROM are an error, in both orders;
- a TZOFFSETFROM chain mismatch is read as written, with no transition invented;
- offsets with seconds, such as `+053328`.

**Type 0 (R-5):**
- earliest onset STANDARD: before it, the offset is its TZOFFSETFROM, `isDST` is true, and the name is numeric;
- earliest onset DAYLIGHT: `isDST` is false;
- a tie between kinds: STANDARD decides;
- a later return to type 0's tuple gets its own type;
- decode the TZif in the test and assert that no transition refers to type 0. Mutation: referring to it turns a test red.

**Onsets (R-2, R-10, FR-008):**
- the Outlook shape (both DTSTARTs `16010101T020000`, rules `BYMONTH=11;BYDAY=1SU` and `BYMONTH=3;BYDAY=2SU`) compiles. Eastern gives -05:00 on 2025-03-08 and -04:00 on 2025-03-10. The first onset is the first rule occurrence, not 1601-01-01;
- without an RRULE, DTSTART is an onset;
- an onset exactly at UTC UNTIL is included, and one second after it is not. Mutation: excluding the one at UNTIL turns this red;
- COUNT;
- an RDATE after UNTIL, an RDATE before DTSTART, and an RDATE equal to a rule occurrence (counted once). Mutation: applying UNTIL to RDATEs turns this red;
- DTSTART only, and RDATE only;
- a never-matching yearly rule beside a productive observance compiles; all observances empty is an error (`no onset`).

**Horizon (C-004):**
- an open rule from 1970 still has its onset in local year 9999, and its last transition is in 9999. Mutation: stopping at the generic 292-year default turns this red;
- a zone east of UTC with a change at local 10000-01-01 00:30 keeps the old offset at UTC 9999-12-31 23:00, the documented boundary. No crash, and the test names C-004.

**Zero instants (R-2, post-plan review 5):**
- DTSTART `00010101T000000` with TZOFFSETFROM `+0000`;
- `UNTIL=00010101T000000Z`;
- DTSTART at zero with UNTIL one second later, which forces δ = −1.

Each gives the same local onset fields as the same rule one day later, shifted by one day.

**Profile (FR-009, D-C):**
- a jump of exactly 24 hours (`+1200` to `-1200`, Apia 2011) is accepted, and 24 h + 1 s is rejected. Mutation: removing the 24-hour jump check turns this red;
- two changes exactly 72 hours apart are rejected, and 72 h + 1 s apart are accepted;
- the type 0 to first-transition jump is checked too.

**Limits (R-3):** for every row of the R-3 table, an input at the limit compiles and one over it fails, with an error naming the limit. Also:
- the static cost: two duplicate `BYDAY=MO,TU,WE,TH,FR,SA,SU;BYSETPOS=366` observances from year 0 are rejected before any iteration. Assert that with a counter on the capped iterator's creation;
- duplicate `COUNT=1` observances whose BYSETPOS never matches, scanned to 9999, are rejected by the static cost;
- the per-parse caps through `compileZones`: 64 zones are accepted when cheap; a parse whose zones each fit but whose sum exceeds the parse cap is rejected; 65 VTIMEZONEs are rejected.

**TZif (`tzif_test.go`):**
- encode, then load with `time.LoadLocationFromTZData`. Lookups at each transition, ±1 s and the midpoints match the input;
- 9999-12-31 and 1960-01-01 resolve;
- a zone with 255 types is accepted, and 256 is rejected; abbreviation bytes 255 versus 256.

### T012 `tzif.go`

- **Encoder:** `encodeTZif(types []zoneType, trans []transition) ([]byte, error)`.
- **Header:** version `'2'`.
- **v1 block:** minimal: 0 transitions, 1 type, 1 abbreviation byte (`\x00`), with leap, std and ut counts 0.
- **v2 block:** 64-bit transition times, one type index byte per transition, the types (`int32` offset, `isdst` byte, abbreviation index byte), the abbreviations NUL-terminated and deduplicated, and empty footer lines (`\n\n`).
- **Type 0:** reserved (R-5), and never the index of a transition. The encoder asserts this and returns an error rather than encoding a wrong table.
- **Limits:** at most 256 types in all, type 0 included (the one-byte index), and at most 255 abbreviation bytes. Over either is an error naming the limit.
- **Reference:** the R-1 spike's figures for a New York-shaped zone, 16,062 transitions and 144,681 bytes, are a sanity check, not an assertion.

### T013 Reader and validation (`vtimezone.go`)

- **Structure:** read a `vtzSource` into `vtzDefinition{tzid, observances}` (data-model).
- **Lines:** `splitContentLine` and `splitParamsValue`.
- **Size checks:** the bytes of the block and each line's length are checked against R-3 before any value is split or decoded. The lines are already unfolded; NFR-002 counts only the work beyond that, per Kent's 2026-12-19 decision.
- **Observance count:** checked as observances are read.
- **TZID:** TEXT-decoded (`\\`, `\,`, `\;`, `\n` and `\N`); kept exactly, case-sensitively.
- **Offsets:** `[+-]HHMM[SS]` per §3.3.14, with negative zero rejected.
- **RRULE value:**
  - **Allowed parts:** check each part's name against the RFC list (R-2) before parsing. Reject `DTSTART`, `BYEASTER` and anything else by name.
  - **Parsing:** parse with `strToROption("RRULE:"+value, …)` in default (strict) mode, so the existing grammar and conformance checks apply.
  - **Checks:** FREQ=YEARLY, list sizes, and the time-of-day product.
  - **`validateTimePair`:** bypassed (R-2). If `strToROption` calls it for this input, find a path that doesn't. Don't edit `str.go`; raise it if there is none.
- **RDATE:** local DATE-TIME values only. Count them toward the 10,000 cap as they are read, before parsing each.
- **TZNAME:** the first one wins, TEXT-decoded. Reject control characters.

### T014 Onset expansion and the static cost

- **Static cost first (R-3), for every observance before any iteration:**
  - span = years from DTSTART's year to the earlier of UNTIL's year and 9999. COUNT never shortens it;
  - weight = 1, plus the BYSETPOS weight, plus 1 with BYWEEKNO;
  - observances without an RRULE cost 0;
  - sum per zone (cap 40,000) and per parse (cap 160,000).
- **Calibrating the BYSETPOS weight:**
  - R-3 starts at 12. Calibrate it from measurement (T017).
  - A realistic BYSETPOS observance pair must compile: for example `BYMONTH=3;BYDAY=SU;BYSETPOS=-1` and `BYMONTH=10;BYDAY=SU;BYSETPOS=-1`, open, from 1601. A flat weight of 12 rejects it (2 × 8,399 × 13 > 40,000).
  - If measurement shows this pair is cheap, make the BYSETPOS weight depend on an upper bound of the rule's candidates per year, from BYMONTH, BYMONTHDAY, BYYEARDAY, BYWEEKNO and BYDAY. Record the formula and the measurements.
  - Both fixtures must hold: the realistic pair compiles, and the duplicate sparse adversaries are still rejected before any work.
  - If no formula within R-3's caps satisfies both, stop and raise it. That is a plan change for Kent.
- **Expansion (R-2, R-10):**
  - **Iterator:** a capped iterator (WP02) on an `RRule` with DTSTART in `time.FixedZone("", from)`, UNTIL as written, COUNT as written. With no UNTIL, Until is the end of year 9999 in that zone.
  - **Zero instants:** apply the δ rule (R-2). The evaluation zone's offset is `from + δ`, and the evaluation UNTIL is `UNTIL − δ`; read each onset's local fields back at `from`.
  - **Onsets:** the rule's occurrences, plus RDATEs (independent of UNTIL and COUNT). Without an RRULE, DTSTART and RDATEs.
  - **Records:** collect raw `(instant, type, observance index)` onsets under the 100,000 cap.
  - **Flush:** flush the cap after each observance.
  - **Errors:** a cap stop is an error naming the work limit, never a truncation.

### T015 Timeline

1. Sort the raw onsets by instant (`sort.Slice`, stable on observance index for determinism).
2. Group equal instants:
   - identical (offset, DST, name) tuples collapse;
   - different ones are an error naming both observances' DTSTART lines;
   - for the earliest group, all `from` values must also agree.
3. **Type 0:** the earliest onset's `from`, the opposite-kind DST flag (STANDARD decides a mixed tie) and a numeric name. Format the name as `+HHMM`, or `+HHMMSS` when there are seconds.
4. **Prune** each transition whose tuple equals the tuple in force, starting from type 0's tuple, so a first onset equal to type 0's tuple is dropped, which is correct.
5. **Profile:** each jump, type 0 to first included, is at most 24 h. Consecutive transitions are more than 72 h apart. An error names both onsets in UTC.
6. **Types:** assign indexes; equal tuples share one, and type 0 is never reused for a transition. Abbreviations are deduplicated. The 255 caps apply.

### T016 `ParseVTimezone`

- **Exported:** in `vtimezone.go`. Use the doc comment from `contracts/parse-vtimezone.md`.
- **Steps:**
  1. `logicalLines(text)`, trimming blank trailing lines as the set parser does.
  2. `splitComponents`.
  3. Require exactly one VTIMEZONE, and a candidate of `""` with no properties, or `"VCALENDAR"`, whose properties are ignored.
  4. Anything else is an error: an event component, bare properties outside a component, or a second VTIMEZONE.
  5. Compile under a fresh parse budget.
- **Example:** `example_vtimezone_test.go` holds an `ExampleParseVTimezone` with the contract's resolver example and an `// Output:` block.
- **Contract tests:**
  - a normal VERSION/PRODID wrapper;
  - a bare VTIMEZONE;
  - each error case;
  - concurrent calls with `-race`;
  - two calls on equal text give equal offsets and names, but distinct pointers.

### T017 Compile benchmark and calibration (`vtimezone_bench_test.go`, NFR-002)

- **What to measure:** benchmark the compiler on already-unfolded lines, which excludes the zone-free baseline Kent chose, for each R-3 fixture:
  - two Outlook observances from 1601;
  - two open observances from year 0;
  - the realistic BYSETPOS pair;
  - duplicate sparse BYSETPOS (rejected);
  - duplicate never-matching `COUNT=1` BYSETPOS (rejected);
  - three duplicate `BYWEEKNO=1;BYDAY=MO` from year 0;
  - 100 identical dense observances;
  - never-matching rules per zone and per parse;
  - a full-history vzic-style zone with 300 finite observances;
  - the worst accepted input under the final caps.
- **Record** ns/op, B/op and allocs/op for each. Also record the peak live heap for the worst accepted input, by `runtime.ReadMemStats` around one compile.
- **Bounds:** the worst accepted input compiles in ≤ 250 ms and ≤ 64 MB B/op on the dev machine. Each just-rejected fixture fails within the same bounds. A parse at the per-parse cap is ≤ 4×.
- **Work cap:** set the iterator cap from these measurements, so the worst statically accepted VTIMEZONE fits with room to spare. Assert in a test that the cap never fires for any statically accepted fixture.
- **Changing the R-3 values:** you may tighten them. Loosening any of them needs Kent; stop and raise it.

### T018 WP03 gates and mutations

- `go test ./...`, `go test -race ./...`, `go vet ./...` and `gofmt -l .`.
- `go test -run=^$ -fuzz=FuzzIterate -fuzztime=60s`.
- Go 1.16.15: `go build ./... && go vet ./...`, plus `go test .` if the session allows it.
- `GOARCH=386 go test .`
- **Mutations:** each R-9 mutation in this WP's code must turn a test red. Record the table:
  - TZOFFSETTO conversion;
  - excluding the onset at UNTIL;
  - stopping before the end of 9999;
  - a transition referring to type 0;
  - no 24-hour jump check;
  - no static cost;
  - pruning per observance;
  - UNTIL or COUNT applied to RDATEs;
  - inline DTSTART or BYEASTER accepted;
  - the pre-first DST flag always false.

## Definition of Done

- Only the six owned files change.
- T011 passes, and the T017 figures meet NFR-002.
- The R-3 values used, any tightening, the BYSETPOS weight formula and the mutation table are in the review notes.
- `ParseVTimezone` matches the contract, and `go doc` shows it.

## Reviewer guidance

- Check the expansion against R-2 and R-10 line by line, especially the zero-instant δ direction and UNTIL inclusion.
- Check that the static cost runs before any iterator is created, and that COUNT never shortens the span.
- Decode a compiled zone's TZif and check type 0 by hand.
- Check that errors never truncate: every limit is an error.
- Check that the realistic BYSETPOS pair compiles, and that the adversaries are rejected before any work.
