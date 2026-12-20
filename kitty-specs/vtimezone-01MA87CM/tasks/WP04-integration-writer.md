---
work_package_id: WP04
title: Parsing with defined zones, and writing them back
dependencies:
- WP01
- WP03
requirement_refs:
- FR-001
- FR-003
- FR-004
- FR-010
- FR-011
- NFR-001
planning_base_branch: feat/vtimezone
merge_target_branch: feat/vtimezone
branch_strategy: Planning artifacts for this mission were generated on feat/vtimezone. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/vtimezone unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-vtimezone-01MA87CM
base_commit: deceed571c7a4f181df23857463b1bbe99e31335
created_at: '2026-12-20T02:46:40.944782+00:00'
subtasks:
- T019
- T020
- T021
- T022
- T023
phase: Phase 3 - Integration
agent: claude
history:
- at: '2026-12-20T00:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: str.go
create_intent:
- vtimezone_parse_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- str.go
- parser.go
- resolver.go
- rruleset.go
- vtimezone_parse_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP04 – Parsing with defined zones, and writing them back

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read `AGENTS.md`, and this mission's `spec.md` (FR-001, FR-003, FR-004, FR-010, FR-011, User Stories 1 and 4, Edge Cases), `research.md` R-4, R-6 and R-7 in full, `data-model.md` ("Parse-local zone table") and `contracts/parse-vtimezone.md` ("Changed parsing behaviour"). research.md calls this WP's writer-listing step "WP03"; it is this WP.

---

## Objective

1. **Wiring:** call WP01's `splitComponents` on both parse paths, so all ten entry points read by component, in both modes.
2. **Zone table:** compile every VTIMEZONE of the text with WP03's `compileZones` once per parse, before any property is read. Use the resulting table first when resolving a TZID.
3. **Writer:** quote punctuated location names in the fallbacks, and stop writing `Z` for a DTSTART whose location is named `UTC` but has a non-zero offset at that instant.

## Branch Strategy

- **Planning branch:** `kitty/mission-vtimezone-01MA87CM`, which targets `feat/vtimezone`. Merge target: `feat/vtimezone`.
- **Where you work:** the lane worktree from `lanes.json`.
- **Command:** `spec-kitty agent action implement WP04 --agent claude --mission vtimezone-01MA87CM`

## Ground rules

- **API:** no new exported identifier. Existing signatures are unchanged (C-001).
- **Zone-free text** (no BEGIN or END line) gives byte-identical results and errors to v1.14.0 in both modes (NFR-001). The fast path in `splitComponents` makes this hold. Don't add work before it.
- **Undefined TZIDs:** `time.LoadLocation`, then `Parser.Resolver`, with the same order and number of Resolver calls (FR-004).
- **Test-first:** T019 is written and red on the pre-WP04 code first. Record the red run.

## Subtasks

### T019 Integration tests first (`vtimezone_parse_test.go`)

**Entry points (FR-001).** Run each case through all ten entry points where it applies, in default and Lenient mode:
- `StrToROption`, `StrToROptionInLocation`, `StrToRRule`;
- `StrToRRuleSet`, `StrSliceToRRuleSet`, `StrSliceToRRuleSetInLoc`;
- `Parser.ROption`, `Parser.RRule`, `Parser.RRuleSet`, `Parser.RRuleSetFromLines`.

For the slice entry points, pass the text split into lines, and also with folded elements.

**Cases:**
1. **The brief's misread example (SC-001):** VTIMEZONE first, then `DTSTART;TZID=Europe/Berlin:20250101T090000` and `RRULE:FREQ=DAILY;COUNT=2`.
   - The set's DTSTART is 2025-01-01 09:00 in the defined zone.
   - Its rule is the DAILY rule.
   - The VTIMEZONE's STANDARD and DAYLIGHT lines play no part.
   - Show the v1.14.0 result, the misread one or an error, in the test's comment.
2. **Outlook-shaped event:** `Eastern Standard Time`, from quickstart.md. It gives 2025-03-07 09:00 -0500, 2025-03-08 09:00 -0500 and 2025-03-09 09:00 -0400 (SC-001).
3. **Forward reference:** the VTIMEZONE after the VEVENT gives the same result. Mutation: skipping the compile-before-read step turns this red (R-9).
4. **D-B:** a VTIMEZONE named `America/New_York` with a made-up rule (a change on a different Sunday). Occurrences follow the text's definition. Mutation: `time.LoadLocation` first turns this red.
5. **Resolver unchanged for undefined names:**
   - a counting Resolver, with text holding a defined zone and two undefined names (one loadable, one not);
   - the Resolver is called only for the unloadable undefined name, as often and in the same order as on the pre-WP04 code;
   - write the expected calls from a run on v1.14.0 behaviour, not from the new code.
6. **Errors in both modes (FR-003):**
   - duplicate TZID;
   - a VTIMEZONE that fails validation, even when nothing uses it;
   - unbalanced BEGIN/END;
   - two VEVENTs.
7. **Compatibility rows (NFR-001):**
   - a VEVENT wrapper without a VTIMEZONE;
   - a VCALENDAR wrapper;
   - a VALARM without recurrence lines;
   - deep zone-free nesting.

   Each matches the result without the wrapper. The golden comparator in WP05 confirms against v1.14.0.
8. **Malformed zone-free text:** error strings are byte-identical to the pre-WP04 code for a sample of malformed lines: no colon, a bad parameter, a bad DTSTART.
9. **Identity (FR-010):**
   - DTSTART, RDATE, EXDATE and a PERIOD RDATE naming one defined zone share one `*time.Location` pointer;
   - a set using it stays eligible for #41's positioned queries. Use the existing near-query test hook or assert `Between` equals the full walk;
   - `Clone` keeps the pointer.
10. **Concurrency:** two goroutines parse texts defining `Example/Zone` differently, 100 times each under `-race`. Each always gets its own offsets.
11. **DATE values:** DATE RDATE and EXDATE in a defined zone. PERIOD RDATE values in a defined zone.
12. **TZID matching:** a quoted TZID parameter, a TZID with `,` `;` or `:` (quoted on the DTSTART line, TEXT-escaped in the VTIMEZONE), and a leading `/`.

**Writer (FR-011, R-7):**
- **Parsed text:** a defined zone with a punctuated name writes `DTSTART;TZID="A,B":…` and reads back with the VTIMEZONE prepended.
- **`ParseVTimezone` location used in code:** a `NewRRule` and a `Set` with DTSTART, RDATE, EXDATE and a PERIOD RDATE in a location named `A;B`. DTSTART and the set's local-time fallback quote the name.
  - Confirm and list which set fallback lines write a name. R-7 asked this WP to confirm them: `rruleset.go:107` `dateTimeValue` writes `t.Location().String()` unquoted today.
- **A location named `UTC`:** `time.FixedZone("UTC", 3600)` used in code: DTSTART is written as `;TZID=UTC:<local>`, not `:<local>Z`.
  - RDATE, EXDATE and PERIOD rows for it are unchanged (they already use `t.UTC()`).
  - `time.UTC` and `time.FixedZone("UTC", 0)` keep `Z`.
- **A compiled zone named `UTC` (documented limit, R-7):**
  - built with `ParseVTimezone` (`+0000` in winter, `+0100` in summer) and used in code with a winter DTSTART;
  - the written text has `Z`, and reading it back with the definition gives summer occurrences one hour off;
  - the test asserts that documented difference and names it as a limit.

### T020 Wiring

- **Set path:** in `strSliceToRRuleSet`, run `splitComponents` first on `lines` and use `props` from then on.
- **ROption path:** in `strToROption`, after `trimmedLines`, run `splitComponents` on the multi-line case. A VTIMEZONE in rule text must define its TZID for the DTSTART line.
- **No delimiter:** both paths use the input slice untouched.
- **Duplicate work:** `Parser.RRule` and `StrToRRule` call `strToROption`, so make sure the pass runs once per parse, not twice.

### T021 Zone table and precedence

- **Carrier:** the table rides in `parseConfig`, for example `zones map[string]*time.Location`. `parseDtStart` and `parseDates` take a `TZIDResolver`, not the config, so choose one of:
  - **(a)** wrap the resolver: an unexported `zoneTableResolver{zones, next TZIDResolver}`, which `loadTZID` recognizes with a type assertion so it can consult the table before `time.LoadLocation`;
  - **(b)** change the unexported signatures to take the table.

  Prefer the smaller diff. Either way, exported signatures don't change.
- **`loadTZID`:** with a table, a defined name returns its location with `fromResolver = true`, so parse metadata keeps and quotes the TZID (R-6). An undefined name goes to `parseTZID`, then the real resolver, exactly as today.
- **Compiling:** compile once per parse, after `splitComponents` and before any property is read, so errors come in the same place whatever the line order. With no VTIMEZONE, nothing is compiled and no table exists.
- **No sharing:** the table is never global and never cached between parses.

### T022 Writer

- **`timeToRFCDatetimeStr` (`str.go:520`), the DTSTART fallback:**
  - a location not named `UTC` writes `;TZID=` plus `tzidParam(name)` plus the local time;
  - a location named `UTC` with a non-zero offset at that instant writes `;TZID=UTC:<local>`;
  - a zero offset keeps today's `:<UTC>Z`.
- **`Set.dateTimeValue` (`rruleset.go:107`):** the local-time fallback quotes with `tzidParam`. Its UTC path (`t.UTC()`) and the second-fold fallback (`rruleset.go:95-110`) stay unchanged.
- **`parsedStartString` and the metadata path:** they already quote. Confirm, and leave them.
- **What may change:** for IANA names, nothing changes (no IANA name contains `;`, `:` or `,`, and none is `UTC` with a non-zero offset). Comparator 12 confirms it in WP05.

### T023 WP04 gates

- `go test ./...`, `go test -race ./...`, `go vet ./...` and `gofmt -l .`.
- `go test -run=^$ -fuzz=FuzzIterate -fuzztime=60s`, and the existing parser fuzz targets for 30 s each (`str_conformance_fuzz_test.go`, `str_contentline_fuzz_test.go`, `period_fuzz_test.go`).
- Go 1.16.15: `go build ./... && go vet ./...`, plus `go test .` if the session allows it.
- `GOARCH=386 go test .`
- Comparator 12 against a v1.14.0 baseline tree, strict and established modes: 0 differences.
- **Mutations (R-9):** each must turn a test red. Record the table:
  - dropping the fast path (the allocation test, or a changed error text);
  - reading a nested component's DTSTART;
  - skipping the compile-before-read step;
  - preferring `time.LoadLocation` over a defined zone.

## Definition of Done

- Only the five owned files change.
- T019 passes, with the red run recorded.
- The list of set writer fallback lines that write a name is in the review notes, for WP05's comparator 25.

## Reviewer guidance

- Diff `loadTZID` and check that undefined names take exactly the old path.
- Check that the pass runs once per parse on every entry point, and never on zone-free text beyond the probe.
- Check that the writer changes are confined to the two fallbacks named above.
- Check that concurrent parses never share a table.
