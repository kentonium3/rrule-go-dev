---
work_package_id: WP02
title: RDATE values of type PERIOD
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-006
- FR-008
- NFR-002
- C-001
- C-002
- C-003
- C-005
- FR-002
- FR-003
- FR-004
- FR-005
planning_base_branch: feat/rdate-period
merge_target_branch: feat/rdate-period
branch_strategy: Planning artifacts for this mission were generated on feat/rdate-period. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/rdate-period unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-rdate-period-01MA556B
base_commit: 1eddc42fd73e970b10e76d3fee80cc19ac0a1daf
created_at: '2026-12-18T18:45:41.355742+00:00'
subtasks:
- T005
- T006
- T007
- T008
- T009
- T010
- T011
phase: Phase 2 - PERIOD
history:
- at: '2026-12-18T20:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: period.go
create_intent:
- period.go
- period_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- period.go
- period_test.go
- civil_time.go
- rruleset.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP02 – RDATE values of type PERIOD

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave
according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model `claude-opus-5-5`)

Then read, in order:
- `AGENTS.md` and `.kittify/charter/charter.md`;
- this mission's `spec.md` (all of it), `plan.md` (IC-01, IC-02, Review record), `research.md` (R-1 to R-5b and R-9) and `data-model.md` (E-1 to E-3);
- `docs/issues/21-rdate-period.md`, and RFC 5545 §3.3.6, §3.3.9 and §3.8.5.2.

---

## Objective

Rule-set text accepts `RDATE;VALUE=PERIOD` values, in the explicit-end and the duration form. Each period's start is an RDATE occurrence. The set writes periods back as PERIOD, preserving start and end instants. Invalid periods are rejected in both modes. No exported identifier is added (C-001).

## Branch Strategy

- **Planning branch:** `kitty/mission-rdate-period-01MA556B`, which targets `feat/rdate-period`. Merge target: `feat/rdate-period`.
- **Where you work:** the lane worktree from `lanes.json`.
- **Command:** `spec-kitty agent action implement WP02 --agent claude --mission rdate-period-01MA556B`

**Ownership note:** the parsing entry point is `parseDates` in `str.go`, which WP01 owns. Put the PERIOD logic in the new `period.go`. Make one small, recorded out-of-map edit in `str.go`: thread an `allowPeriod` flag through `parseDates` and call into `period.go`. WP01 is approved before this WP starts, so there is no collision.

## Subtasks

### T005 Red tests for PERIOD acceptance

**Steps:**
1. Create `period_test.go` with table `TestPeriodAccepted`, built from spec User Story 1, scenarios 1 to 6:
   - the explicit end;
   - a duration;
   - a TZID (Berlin);
   - a floating value with a zoned DTSTART;
   - three comma-separated periods;
   - a period start equal to an RRULE occurrence, and one equal to another RDATE, each appearing once;
   - an EXDATE equal to a period start, which is removed.
2. Assert `All()`. Also assert `Between`, `After`, `AfterN`, `Count`, `Contains` and `IteratorContext` (with `context.Background()`) on one fixture, so every query path sees the start.
3. Run both modes. Record the failing output on unchanged code (`RDATE: unsupported VALUE=PERIOD`).

### T006 `parsedTime` layout and `periodEnd`

**Steps:**
1. In `civil_time.go`, move `hasTZID bool` next to `form timeForm` so they share a word. Add `period *periodEnd`.
2. Define `periodEnd` in `period.go` (data-model E-1): `end time.Time`, `endUTC bool`, `duration string`.
   - `duration != ""` marks a duration end.
   - Never test `end.IsZero()`, because a valid end can be Go's zero time.
3. Add `TestParsedTimeSize`. When `unsafe.Sizeof(uintptr(0)) == 8`, assert `unsafe.Sizeof(parsedTime{}) == 112`. Otherwise, log the size. Using `unsafe` in a test file is acceptable, but check that it builds on Go 1.16.
4. `affectsOutput()` returns true when `p.period != nil`.

### T007 PERIOD value parsing and validation

**Steps (period.go, called from parseDates when `allowPeriod` is set and VALUE is PERIOD):**
1. **Parameter scan (R-5b, FR-008):** if any VALUE parameter is `PERIOD` (ASCII case-insensitive), count the VALUE parameters. More than one is an error, in either order. Without PERIOD, legacy handling is untouched: duplicates stay accepted, and so does a DATE/DATE-TIME mismatch.
2. **Splitting:** for each comma-separated value, split it at `/`. It must contain exactly one `/`, with a non-empty part on each side.
3. **Start:** a DATE-TIME (15 or 16 characters) resolved with WP01's rule in the property location. A DATE start is an error.
4. **Duration end:** `P`, `+P` or `-P` prefix, case-insensitive. Validate the §3.3.6 ABNF exactly (research R-2). Reject a `-` sign, and require at least one non-zero digit. Never convert digits to numbers. Store the text upper-cased, with any `+` kept.
5. **Explicit end:** a DATE-TIME resolved the same way as the start; a DATE end is an error. It must be strictly after the start by instant (`end.After(start)`). Record `endUTC` for a `Z` value.
6. **Result:** the start goes to `ts[i]`. Its `parsedTime` is always allocated, with `period` set.
7. **Errors:** every error names RDATE, following the existing `fmt.Errorf("%s: %w", name, err)` pattern, and says what is wrong, for example `RDATE: period end is not after its start: "…"`. Errors are identical in both modes.
8. **Unchanged paths:** EXDATE, `StrToDates` and `StrToDatesInLoc` pass `allowPeriod=false`, and keep returning `unsupportedValueError` for PERIOD (FR-006).

### T008 Rejection and duration tables

Create `TestPeriodRejected` and `TestPeriodDurations` exactly as listed in research R-9:

- **Accepted durations** must parse, keep their text and fail on v1.13.0.
- **Rejected durations and other rejections** must fail with the new error, not `unsupported VALUE=PERIOD`. Assert the error text contains a fragment specific to each reason.
- **Accepted edge cases:** the Berlin fold period `20261025T023000/20261025T010000Z`, valid from 00:30Z to 01:00Z; the New York gap period `20260308T013000/20260308T023000`, from 06:30Z to 07:30Z; and `00000101T000000Z/00010101T000000Z`.

Every row runs in both modes.

### T009 PERIOD writer

In `rruleset.go`, when `dateValueString` gets a value with `p.valid(t) && p.period != nil` (and `!exdate`), delegate to a writer in `period.go` that follows data-model E-3:

1. Render the start exactly as the existing code would for a DATE-TIME RDATE. Factor that rendering into a helper that returns the parameter part and value, rather than string-splicing.
2. Emit `;VALUE=PERIOD` plus the start's parameters and value.
3. **The end:**
   - **Duration:** write the text.
   - **Explicit end, start written in UTC or `endUTC` set:** write `end.UTC()` with `Z`.
   - **Otherwise:** write the end's local digits in the start's written location.

Keep one line per value. Non-PERIOD output must stay byte-identical. The existing round-trip tests and WP03's comparator prove it.

### T010 Round trips and metadata behavior

1. **`TestPeriodRoundTrip`:** for each accepted fixture, parse, call `String()`, parse again with the same Parser and default location, and assert:
   - identical `All()`;
   - identical start and end instants, read from the re-parsed set's metadata through a test helper;
   - identical `String()`.
   Include Codex's example: `RDATE;TZID=Europe/Berlin;VALUE=PERIOD:20260110T090000Z/20260110T110000` with a UTC DTSTART. The end instant, 10:00Z, must survive.
2. **Location-exception fixtures (research R-5a):** `FixedZone("CustomEast", -18000)`, where re-parsing fails; `FixedZone("CET", 3600)` with a July period, where the instants differ and the test documents it; and a resolver alias. Assert and comment on the documented outcome of each.
3. **Metadata behavior (data-model E-1):** `Clone()` writes the same periods. After `RDate(x)` is appended, the existing periods remain. `SetRDates` writes date-times. An equal time written back keeps the period.

### T011 Allocation test

`TestPeriodAllocs` uses `testing.AllocsPerRun`. Compare parsing one set with one PERIOD RDATE against the same set with that start as a floating DATE-TIME RDATE. Repeat with three values. The difference must be at most one allocation per value (NFR-002).

## Definition of Done

- T005 and T008 are red on unchanged code (recorded) and green after. T010 and T011 are green.
- The existing test suite is unchanged and green.
- `go test -race ./...`, `go vet ./...`, `gofmt -l .`, a Go 1.16.15 run, and `GOARCH=386 go test ./...` all pass.
- No exported identifier is added. Check with `go doc -all . | diff` against main, or an equivalent.
- The out-of-map edit to `str.go` is recorded in the commit message.
- Commits say "Refs kentonium3/rrule-go#56".

## Reviewer guidance

- Try to make the writer change an end's meaning: mixed UTC and local, resolver zones, floating values inheriting a DTSTART TZID, non-UTC default locations.
- Check that legacy properties' VALUE handling is byte-for-byte unchanged.
- Check that `periodEnd` is never mutated after parsing.
- Check the duration grammar against the ABNF: `P1W2D` must be rejected, and `P1DT2H` accepted.
