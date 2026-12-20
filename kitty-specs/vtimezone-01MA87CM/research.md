# Research: VTIMEZONE definitions

The design input is `docs/issues/25-vtimezone.md`. It covers what RFC 5545 requires, python-dateutil's `tzical` as prior art, Go's constraints, and Kent's decisions D-A to D-E. Codex reviewed it five times on 2026-12-19, and round 5 gave GO. This file records the plan-phase findings and measurements that the brief does not.

Measurements were taken on the dev machine on 2026-12-19, with Go 1.16.15 and 1.27.3, against dev main `6d26b00`.

## R-1 Compile to TZif v2, explicit transitions, no footer

- **Decision:**
  - A compiled definition is written as TZif version 2 data.
  - The v1 block is minimal: no transitions, one type and one abbreviation byte. The v2 block holds all transitions.
  - The footer is empty, and the data is loaded with `time.LoadLocationFromTZData(tzid, data)`.
- **Rationale:** it is the only way Go makes a location that changes offset (brief, constraint section). An empty footer avoids proving that a POSIX rule is equivalent; brief §5.5 and Codex rounds 2 to 4 cover why.
- **Measurement (spike):** a New York-shaped zone written out from 1970 to the year 10000 has 16,062 transitions and 144,681 bytes. Building and loading it took:

  | Go | Time | Allocated |
  |---|---|---|
  | 1.16.15 | 0.80 ms | 818 KB |
  | 1.27.3 | 0.46 ms | 893 KB |

  - **Offsets:** it agreed with `America/New_York` on name and offset at every hourly sample from 2007 to 2037, with 0 mismatches.
  - **Lookups:** 2 million `Zone()` lookups took 44 ms on the compiled zone against 177 ms on IANA's (Go 1.16), and 19 ms against 104 ms (Go 1.27). A table lookup is faster than evaluating the footer, so NFR-003's query bound is not at risk from the zone itself.
  - **Ends:** 9999-12-31 and 1960-01-01 both resolve.
- **Alternatives considered:**
  - A POSIX footer: smaller, but equivalence is hard to prove (deferred, out of scope).
  - `time.FixedZone`: not possible, because the offset changes.

## R-2 Onset generation and its cost

Revised after post-plan review 1 (Codex, 2026-12-19): findings 2, 5, 7 and 8.

- **Decision:**
  - **Rule:** each observance's RRULE value is checked against the RFC 5545 rule parts and nothing else: FREQ, INTERVAL, UNTIL, COUNT, BYMONTH, BYWEEKNO, BYYEARDAY, BYMONTHDAY, BYDAY, BYHOUR, BYMINUTE, BYSECOND, BYSETPOS and WKST. The library's extensions (inline `DTSTART`, `BYEASTER`) are an error, so the observance DTSTART stays authoritative.
    - It is then read by the existing rule-part parser with the default (strict) conformance checks, and must be FREQ=YEARLY (D-C).
    - The generic `validateTimePair` check is bypassed: it would refuse a floating DTSTART with a UTC UNTIL, which is exactly the form an observance requires.
  - **Iterator:** the rule runs with DTSTART in `time.FixedZone("", TZOFFSETFROM)`, and UNTIL (a UTC instant) and COUNT as written. With no UNTIL, Until is set to the end of year MAXYEAR (9999), not the generic default of DTSTART plus about 292 years. The iterator itself stops at MAXYEAR.
  - **Rule and RDATEs bound separately:** UNTIL and COUNT bound only the rule's occurrences. RDATEs are onsets whatever UNTIL and COUNT say, including RDATEs before DTSTART. An RDATE equal to a rule occurrence counts once (R-10 has the DTSTART rule).
  - **No timeline zone:** onsets are never computed in the zone being compiled.
  - **Go's zero time (post-plan review 4, finding 2):** `NewRRule` treats a zero DTSTART as "now" and a zero UNTIL as "no UNTIL" (`rrule.go:199-212`). An observance DTSTART of `00010101T000000` at offset zero, or `UNTIL=00010101T000000Z`, is exactly Go's zero instant, and is valid in the supported range.
    - **Fix, in the compiler only:** when either instant would be zero, the rule is evaluated in an evaluation zone whose offset is TZOFFSETFROM + δ. That moves every instant by −δ, so the evaluation UNTIL is the original UNTIL − δ. δ is +1 or −1 second, whichever leaves neither the evaluated DTSTART nor the evaluated UNTIL at zero (post-plan review 5). The local fields, and so the occurrences' local fields, are unchanged. Each occurrence's local fields are then read back at the true TZOFFSETFROM.
    - **Ordinary behaviour:** constructor behaviour is unchanged.
    - **Tests:** both zero cases, and DTSTART at zero with UNTIL one second later (the case that forces δ = −1), each compared with the same rule one day later.
- **Horizon (supersedes the brief's guard date of 10000-01-04 UTC):**
  - **The case:** the existing iterator ends at MAXYEAR (`rrule.go:1067`). An onset early in local year 10000 can fall late in UTC year 9999 in a zone east of UTC.
  - **Kent's scope rule (2026-12-18):** no effort on years outside 0 to 9999 unless something crashes or hangs. A local year-10000 onset is outside that range.
  - **Decision (revised after post-plan review 2, finding 4):** an onset at local year 10000 can still govern instants whose local time, after the change, is in 9999. For example, a change from `+0200` to `+0100` at local 10000-01-01 00:30 sets the offset of UTC 9999-12-31 22:30 onward, local 23:30 on 9999-12-31. Because offsets are under 24 hours, such an onset can only affect instants at or after 9999-12-31 00:00 UTC. So the supported domain for a compiled zone is instants before 9999-12-31 00:00 UTC, one day short of the library's range. After the last onset the last offset stays in force, nothing crashes, and a test pins that.
  - **Why accept it:** supporting that last day would need year-10000 expansion in the shared iterator, a mechanism for an exotic case (AGENTS.md rule 5) outside Kent's 0-to-9999 scope. `docs/limitations.md` states the boundary. **Kent accepted it on 2026-12-19** (plan decision 01MA88YA2972FDYXFS6FSWS31S; spec C-004).
  - **Why not extend the iterator:** a private horizon override would add machinery to the shared iterator for instants outside the supported range.
- **Measurement (spikes, existing iterator, Go 1.27.3):**

  | Rule | Onsets | Time | Allocated (total) |
  |---|---|---|---|
  | `BYMONTH=3;BYDAY=2SU` from year 0 | 10,000 | 15.7 ms | 31 MB |
  | Outlook `BYMONTH=3;BYDAY=2SU` from 1601 | 8,399 | 14.8 ms | 25 MB |
  | `BYMONTH=2;BYMONTHDAY=30` (never matches) | 0 | 8.6 to 13.6 ms | 7 KB |
  | Every weekday, `BYSETPOS=366` (sparse) | 2,425 | 203 to 207 ms | 0.2 to 0.4 MB |
  | `COUNT=1` with every hour, minute and second | 1 | 2.1 ms | 2 MB |

- **Where the time and memory go:**
  - **Time:** the scan, not the TZif. A sparse BYSETPOS rule costs about 20 µs per year.
  - **Allocation:** an ordinal BYDAY allocates a fresh `nwdaymask` (about 3 KB) on every yearly rebuild (`rrule.go:696-712`), which is about 3 MB per 1,000 years, all of it garbage soon after.
  - **Dense rules:** a dense time-of-day rule builds its whole clock table up front (`rrule.go:292-300`).
- **Timeline construction (finding 5):**
  1. Raw onsets from every observance are collected, under the raw-onset cap (R-3), as records of (instant, zone type, observance index). That is 24 bytes, at most about 2.4 MB. The observance index gives each onset's TZOFFSETFROM and kind, which type 0 and the tied-earliest check need (post-plan review 2, finding 6).
  2. They are sorted globally by instant.
  3. Ties are grouped and checked.
  4. Transitions that change nothing are pruned, against the tuple in force on the merged timeline.

  Nothing is pruned per observance: each DAYLIGHT onset repeats the previous DAYLIGHT tuple, but a STANDARD onset lies between them.
- **Empty definitions (finding 6):**
  - An observance that yields no onset contributes nothing.
  - A VTIMEZONE whose observances yield no onset at all is an error (`VTIMEZONE <tzid>: no onset`), since it defines no offset.
  - The spec's "never-matching rule compiles" edge case means a never-matching observance beside productive ones.

## R-3 Limits (NFR-002)

Revised after post-plan review 1: findings 3 and 4.

Each value is an error when exceeded, and the error names the limit. The values below are the plan's starting point; WP02 measures the worst accepted input against them and may tighten them, but never loosen them without Kent.

| Limit | Value | Reason |
|---|---|---|
| VTIMEZONE components per parse | 64 | real calendars carry a handful |
| Bytes of one VTIMEZONE, unfolded | 256 KiB | full-history tzurl-style definitions are tens of KiB |
| Unfolded line length inside a VTIMEZONE | 8 KiB | RDATE lists are the longest lines |
| Nesting inside a VTIMEZONE | STANDARD or DAYLIGHT, one level | any other nested component is an error; zone-free text has no depth limit (post-plan review 4) |
| Observances per VTIMEZONE | 1,000 | full-history definitions have hundreds |
| RDATE values per VTIMEZONE | 10,000 | |
| Values in one RRULE list part | 64 | yearly onset rules use one or two |
| BYHOUR × BYMINUTE × BYSECOND sizes in one observance RRULE | 24 | onset rules give one time; bounds the clock table |
| Iterator work units per VTIMEZONE | set by WP02 (below) | |
| Iterator work units per parse | 4 × the per-zone cap | |
| Raw onsets per VTIMEZONE | 100,000 | |
| Distinct zone types per VTIMEZONE | 255 | the TZif type index is one byte, and type 0 is reserved (R-5) |
| Abbreviation bytes per VTIMEZONE | 255 | the TZif abbreviation index is one byte |

- **Work units (finding 3):** counting years after the fact cannot stop one `Next` call that scans thousands of years before returning. The cap is enforced inside the iterator instead, through the charge path cancellation already uses (#38).
  - **How:** `stopSignal` charges work units at every yearly rebuild (366 per year), every candidate and every expansion step (`rrule.go:1072-1076`, `budgetSpent`). The compiler runs each observance with an internal stop signal that carries a private work cap. When the units charged across the VTIMEZONE (and across the parse) pass the cap, the signal stops the iterator, and the compiler returns a limit error.
  - **Public API:** unchanged.
  - **Ordinary iteration:** no cap is set, so behaviour is unchanged; the cancellation tests and benchmarks guard it.
  - **Two layers (revised after post-plan review 2, finding 1):** the iterator's existing charges do not weight BYSETPOS ranking. Two duplicate sparse observances spend about 22 million units, fewer than two ordinary year-0 observances (about 15 million each), yet take about 410 ms. A cap on those units alone cannot separate them. So:
    - **Static cost, checked before any iteration:** each observance's cost is its year span times a weight. The weight is 1, plus 12 with BYSETPOS, plus 1 with BYWEEKNO. The span is from DTSTART's year to the earlier of UNTIL's year and 9999. COUNT never shortens it: COUNT bounds the occurrences produced, not the years scanned. A `COUNT=1` rule whose BYSETPOS never matches scans to 9999 (post-plan review 3, finding 1). The costs are summed per VTIMEZONE (cap 40,000) and per parse (cap 160,000). Weights are calibrated from the measured per-year costs (R-2) and confirmed by WP02's whole-compilation benchmark. Two duplicate sparse observances from year 0 cost about 260,000, and are rejected before any work.
    - **Iterator work cap, the backstop:** it stops anything the static model underestimates. WP02 sets it from the whole-compilation measurements, so the worst statically accepted VTIMEZONE fits with room to spare.
  - **WP02 fixtures, measured as whole compilations with both sides asserted (accepted and just rejected):**
    - two Outlook observances from 1601;
    - two open observances from year 0;
    - duplicate sparse BYSETPOS observances, including duplicate `COUNT=1` observances whose BYSETPOS never matches;
    - three duplicate `BYWEEKNO=1;BYDAY=MO` observances from year 0;
    - 100 identical dense observances;
    - rules that never match, per zone and per parse.
- **Allocation (finding 4):**
  - **Peak memory:** NFR-002's 64 MB is cumulative allocation for compiling the worst accepted VTIMEZONE (benchmark B/op). Peak live heap is also measured and reported.
  - **Mask reuse:** today an Outlook observance allocates about 25 MB in total through per-year masks. `rebuild` therefore reuses `nwdaymask` and `wnomask` (`rrule.go:608`) when their capacity covers the year, clearing them before they are filled, instead of allocating them each year. Each mask is fully rebuilt per year, so reuse changes no result, and the golden comparison and existing tests guard that. WP02 audits every other per-year allocation in `rebuild` and records the result. The BYWEEKNO weight in the static cost also bounds it. Reuse lowers allocation for every ordinal-BYDAY and BYWEEKNO rule.
  - **Clock table:** the BYHOUR × BYMINUTE × BYSECOND cap bounds the table.
  - **Fixtures:** WP02 measures accepted and just-rejected adversarial fixtures, including 100 identical dense observances and three duplicate open observances from year 0.
- **Scope:** the budgets apply only inside VTIMEZONE processing. Zone-free text meets none of them (brief §6).
- **Measuring size before allocating (revised after post-plan review 2, finding 3):** this supersedes the brief's wording (§6), which asked for the byte limits before unfolding.
  - **What unfolding costs:** unfolding allocates in proportion to the input: the unfolded copy is never longer than the input, plus one slice header per line. v1.14.0 does exactly the same for every text, with or without a VTIMEZONE, and it runs before anything knows whether a VTIMEZONE is present.
  - **What the limits bound:** the work and allocation VTIMEZONE processing adds beyond that: value splitting, TEXT decoding, onset expansion, sorting and encoding. They are checked on the unfolded lines before any of that work begins.
  - **What they don't bound:** an input's own size, which is the caller's to bound, as for any parser. `docs/limitations.md` says so.
  - **Why not a pre-unfold scan:** scanning VTIMEZONE physical lines before unfolding would mean restructuring both line splitters, to save an allocation no larger than the input.
  - **NFR-002:** its bounds are measured as allocation beyond what v1.14.0 allocates for the same text. **Kent chose this reading on 2026-12-19** (plan decision 01MA88Y8YRVTAWZY1WTCH9RK28), and the spec's NFR-002 now says so. WP02's benchmark subtracts the zone-free baseline, so a huge folded COMMENT inside a VTIMEZONE costs nothing beyond the text it is.

## R-4 Where the component pass goes, and the fast path

- **Today:**
  - Set parsing is `logicalLines` or `elementLines`, then `strSliceToRRuleSet`, which resolves DTSTART first and then the other lines.
  - ROption parsing is `trimmedLines`, then `strToROption`, which accepts one or two lines. Any text with a BEGIN line is rejected there today (`expect DTSTART but: BEGIN`, or `invalid RRULE string`).
- **Decision:**
  - A new internal function, `splitComponents(lines) (props []string, zones []vtzSource, err error)`, runs right after line splitting on both paths. It returns:
    - the candidate component's property lines, with its own BEGIN/END removed;
    - the raw VTIMEZONE blocks.
  - **Fast path:** if no line's ASCII-upper-cased name is BEGIN or END, it returns the input slice unchanged, with no allocation. That is what guarantees byte-identical results for zone-free text (NFR-001) and no parse slowdown (NFR-003).
  - **Probe (post-plan review 1, finding 10):** the fast-path check is a non-allocating ASCII probe. It asks whether a line starts with `BEGIN` or `END`, in any letter case, followed by `:` or `;`. It does not call `splitContentLine`, which upper-cases names (allocating for lowercase ones) and builds errors for malformed lines. Only when the probe finds a delimiter does the structural pass split names. Malformed zone-free lines are never touched, so their errors are the existing code's, unchanged.
  - **Checks:** a lowercase delimiter (`begin:vevent`), malformed zone-free input (error text compared with v1.14.0), `testing.AllocsPerRun` on the fast path, and the parse benchmarks (NFR-003).
- **Compatibility:** the ROption path only gains, since its inputs with BEGIN lines all fail today. The set path changes exactly the brief's compatibility rows.

## R-5 Before the first onset, and zone type 0

- **Decision:**
  - TZif type 0 is reserved for the offset before the first onset. It takes:
    - the earliest onset's TZOFFSETFROM;
    - the DST flag of the opposite observance kind: true when the earliest onset is STANDARD (the time before it was daylight time), false when it is DAYLIGHT;
    - a numeric name such as `+0130`.

    This is the brief's convention (§5.3). The plan's first draft said always false, which post-plan review 1 (finding 9) caught. When tied earliest onsets differ in kind, a STANDARD one decides.
  - **Tests:** the earliest onset STANDARD, the earliest onset DAYLIGHT, and a later transition back to type 0's tuple, which gets its own type and never refers to type 0. The 1970-forward oracle does not cover this convention.
  - No transition refers to type 0, so Go's `lookupFirstZone` picks it in its first case, whatever the DST flags (Go 1.16 `zoneinfo.go:189-227`).
  - Equal (offset, DST, name) tuples after type 0 share one type.
- **Rationale:** it is source-order independent and follows libical (brief §5.3).

## R-6 Precedence and where zones plug in

- **Decision:**
  - `loadTZID(name, resolver)` gains a parse-local table of defined zones. When the name is defined in the parsed text, the compiled location is returned first, with `fromResolver = true`, so the writer keeps and quotes the TZID (FR-011).
  - Undefined names follow today's order: `time.LoadLocation`, then `Parser.Resolver`, called the same number of times.
  - The table travels in `parseConfig`, beside `resolver`, so `parseDtStart` and `parseDates` receive it without signature changes to exported functions.
- **Compiling:** every VTIMEZONE in the text is compiled once per parse, eagerly, after the structural pass and before any property is read. A VTIMEZONE that fails to compile fails the parse, even when nothing uses it (brief §Errors). Eager compiling keeps errors in the same place and order whatever the line order.
- **Identity:** one `*time.Location` per definition per parse, shared by every reference. #41's S1 check compares `Location()` pointers, so a set whose RDATEs use the same defined zone as its DTSTART stays eligible for positioned queries.

## R-7 Quoting a `ParseVTimezone` location used in code (FR-011)

- **Decision:** quote it.
  - The writer's fallback that writes `loc.String()` for a location without parse metadata (`str.go:522`, `rruleset.go:97`) uses `tzidParam`, so a name containing `;`, `:` or `,` is quoted.
- **Rationale:**
  - Today that text is invalid RFC 5545: it cannot be read back.
  - No location from `time.LoadLocation` has such a name (IANA names use letters, digits, `/`, `_`, `-` and `+`), so no output for a loadable zone changes.
  - **Golden coverage (post-plan review 1, finding 11):** comparator 12's corpus does include Resolver names with punctuation (`Custom:East`, `Pacific;Test`, `Tokyo,Std`). Those values are parsed, so they take the metadata path, which already quotes them, and their output is unchanged. Only locations used in code without parse metadata change.
  - **Expected differences against v1.14.0:** comparator 25 lists every writer row for a location named with `;`, `:` or `,`, and for a location named `UTC` with a non-zero offset, each used in code for DTSTART, RDATE, EXDATE and a PERIOD RDATE. Each row is marked changed or unchanged per the writer path above, and either way must show exactly its expected output. Every other row must be byte-identical.
  - This is an RFC correction under AGENTS.md rule 3, recorded in the changelog.
- **Alternative:** documenting the limit, rejected because the fix is one call and the current output is unreadable.
- **Second defect at the same spot:** `timeToRFCDatetimeStr` decides UTC by name (`time.Location().String() != "UTC"`). It then formats the time's local digits with a literal `Z`.
  - **Who it hits:** a location named `UTC` with a non-zero offset, which a VTIMEZONE with `TZID:UTC` can produce under D-B. Its times are written as the wrong instant.
  - **Where it is (revised after post-plan review 2, finding 5):** only in `timeToRFCDatetimeStr`, which only the DTSTART fallback calls (`str.go:749`). The set's RDATE, EXDATE and PERIOD fallbacks already convert to UTC with `t.UTC()` (`rruleset.go:110`, `period.go:234-238`), which is correct and stays unchanged, including the deliberate UTC fallback for a second-fold instant (`rruleset.go:95-110`).
  - **Fix:** in `timeToRFCDatetimeStr`, a location named `UTC` with a non-zero offset at that instant is written as `;TZID=<quoted name>:<local time>`. A zero offset keeps `Z` exactly as today.
  - **Compatibility:** `time.UTC` and `time.FixedZone("UTC", 0)` keep today's output.
  - **Parsed values:** they take the metadata path (`parsedStartString`, `Set.dateTimeValue`), which already writes the TZID.
  - **A compiled zone named `UTC` (post-plan review 3, finding 4):** a `ParseVTimezone` location named exactly `UTC` whose offset changes (for example `+0000` in winter, `+0100` in summer), used in code without parse metadata, still has a winter DTSTART written with `Z`. Reading that back anchors the rule to `time.UTC`, so summer occurrences move by an hour.
    - **Why not fix it:** Go 1.16 cannot tell such a location from `time.FixedZone("UTC", 0)`. A fix would need either a registry of compiled locations, which leaks, or `Time.ZoneBounds` (Go 1.19 or later). Changing `Z` for every location named `UTC` would change output for `FixedZone("UTC", 0)`.
    - **Settled:**
      - this is a documented limit (`docs/limitations.md`): a VTIMEZONE named `UTC` with an offset other than zero;
      - parsed text is unaffected, because the metadata path writes the TZID;
      - fixed locations named `UTC` keep `Z`;
      - comparator 25 has a row that builds such a rule in code across the change, writes it, reads it back with the definition, and asserts the documented difference;
      - a non-zero offset at DTSTART is handled by the fix above.
  - **Expected golden differences:** only DTSTART rows. Quoting applies to the DTSTART fallback and to the set's local-time fallback for a punctuated name, where `rruleset.go` writes the location's name; WP03 confirms which set fallback lines write a name and lists them. RDATE, EXDATE and PERIOD rows for a non-zero-offset location named `UTC` are expected to be unchanged.

## R-8 Verification approach

- **IANA oracle (NFR-004):**
  - **Test file:** a test with the build tag `go1.19`, the first Go with `Time.ZoneBounds`.
  - **Zone list:** zone names are read from `$GOROOT/lib/time/zoneinfo.zip` with `archive/zip`, part of the standard library.
  - **Generation:** for each zone, the test walks `ZoneBounds` from 1970 to 2037 and writes a VTIMEZONE. The first observance is an initial onset at 1969-12-25 00:00 UTC that sets the offset, DST flag and abbreviation in force then. That is more than 72 hours before any transition compared. Several zones in Go's zoneinfo (`America/Hermosillo`, `America/Mazatlan`, `America/Bahia_Banderas`, `Mexico/BajaSur`) have a transition at 1970-01-01 08:00 UTC, which an initial onset on 1969-12-31 would put inside the 72-hour profile window (post-plan review 3, finding 5). Those zones must compile, and the test asserts it. Each later transition becomes an RDATE onset of a STANDARD or DAYLIGHT observance.
  - **Comparison:** at each transition, one second either side, and the midpoint between transitions.
  - **Exclusions:** zones whose 1970 to 2037 history breaks the zone profile are listed and asserted to be rejected; research finds none expected. This tests offsets, not observance RRULEs, so hand-written yearly-rule zones (Outlook, Google and vzic shapes) cover RRULE onsets.
- **dateutil (NFR-004):**
  - **Tool:** a scratchpad script (`$S/venv`, python-dateutil 4.0.0) reads the same VTIMEZONE text with `tzical`. It compares `utcoffset` at the oracle's sample points with a Go dump of the compiled zone.
  - **Expected differences:** before the first onset, a UTC UNTIL, and `X-` properties.
  - **Record:** evidence goes in the WP review. No Python enters the repo.
- **Golden (NFR-001):**
  - The calendar-text comparator `docs/repro/12-calendar-text-interop` runs against a v1.14.0 baseline tree in strict and established modes.
  - A new comparator, `docs/repro/25-vtimezone/main.go`, holds the brief's compatibility rows and R-7's writer rows. Unchanged rows must be byte-identical, and each listed changed row must show exactly its expected new output.
  - **Round trips (finding 12):** an unknown name restored through `Parser.Resolver`, and a definition shadowing an IANA name, which re-reading without the VTIMEZONE resolves to the IANA zone. With the VTIMEZONE prepended again, the defined zone comes back.
- **Fuzz:**
  - **`FuzzVTimezone`:** arbitrary VTIMEZONE text. It must not panic, must stay within budget, and must agree with a slow reference evaluator of the observances at sampled instants.
  - **`FuzzComponents`:** arbitrary line structure around a fixed set. It must not panic, and text with no delimiter must parse as on the unchanged path.
  - Both need Go 1.18 or later (build tag), as the existing fuzz targets do.

## R-9 Mutation targets

Added after post-plan review 1: pruning per observance instead of on the merged timeline; applying UNTIL or COUNT to RDATEs; accepting inline DTSTART or BYEASTER in an observance; removing the iterator work cap; the pre-first DST flag set to always false; and the probe calling `splitContentLine`.

Each mutation must turn at least one test red:
- dropping the fast path;
- reading a nested component's DTSTART;
- skipping the forward-reference prepass;
- preferring `time.LoadLocation` over a defined zone;
- converting onsets with TZOFFSETTO instead of TZOFFSETFROM;
- excluding an onset at UNTIL;
- stopping expansion before the end of local year 9999 (for example, at the 292-year generic default);
- letting a transition refer to type 0;
- removing the 24-hour jump check;
- removing the scan budget.

The WP review records the mutation table.

## R-10 A DTSTART that is not on its rule's dates

- **Finding:**
  - **Outlook and Exchange:** they write every observance's DTSTART as `16010101T020000`, with an RRULE such as `BYMONTH=11;BYDAY=1SU` that never produces January 1.
  - **The problem:** if DTSTART were always an onset, the STANDARD and DAYLIGHT onsets would fall an hour apart on 1601-01-01 (06:00 and 07:00 UTC for Eastern). That breaks the 72-hour profile, and every Outlook zone would be rejected.
- **What the RFC and others do:**
  - **RFC 5545 §3.8.5.3:** a recurrence set whose DTSTART is not synchronized with its RRULE "is undefined".
  - **rrule-go today:** it does not include such a DTSTART (probe: DTSTART 1601-01-01, `BYMONTH=11;BYDAY=1SU;COUNT=2` gives 1601-11-04 and 1602-11-03).
  - **dateutil `tzical`:** it does not include it either, and gives Eastern -05:00 on 2025-03-08 and -04:00 on 2025-03-10 for the Outlook text.
- **Decision:**
  - **With an RRULE:** the observance's onsets are the rule's occurrences, which include DTSTART only when the rule produces it, plus its RDATEs.
  - **Without an RRULE:** DTSTART and the RDATEs are the onsets.
  - **Why:** this follows the existing iterator, dateutil and libical's handling of Outlook zones. The spec's definition of an onset and FR-007's tests include the Outlook shape, and the profile check runs on the resulting timeline.

## R-11 Post-plan review 1 (Codex, 2026-12-19): resolutions

NO-GO with 1 blocker, 7 major and 4 minor findings. All were accepted.

| # | Finding | Resolution |
|---|---|---|
| 1 | Brief and charter missing from the mission ancestry | `main` (brief 2569cfa, charter 7f33236) merged into `feat/vtimezone` and the mission branch (db948fa). plan.md's provenance is corrected. |
| 2 | Iterator stops at MAXYEAR before the brief's guard date | Horizon is local year 9999, per Kent's 2026-12-18 scope rule (R-2). FR-008 is amended. |
| 3 | No enforcement inside one `Next` | Private work cap on the existing stop-signal charge path (R-3). |
| 4 | Allocation not bounded by year counts | Cumulative-allocation bound, `nwdaymask` reuse, time-of-day product cap, adversarial fixtures (R-3). |
| 5 | Streaming pruning conflicts with global order | Collect, sort globally, then prune (R-2). |
| 6 | Definition with no onset undefined | It is an error; an empty observance beside others is fine (R-2). |
| 7 | UNTIL could drop RDATEs | UNTIL and COUNT bound only the rule (R-2). |
| 8 | Strict parser accepts extensions | Allowed RFC rule parts only; inline DTSTART and BYEASTER rejected (R-2). |
| 9 | Pre-first DST flag differed from the brief | Brief's convention restored (R-5). |
| 10 | The probe allocates | Non-allocating ASCII probe (R-4). |
| 11 | R-7 rationale and coverage | Corrected; comparator 25 lists the writer differences (R-7, R-8). |
| 12 | Write-back overpromised | quickstart and the round-trip tests distinguish shadowed IANA names (R-8). |

## R-12 Post-plan review 2 (Codex, 2026-12-19): resolutions

NO-GO with 5 major and 1 minor findings. All were accepted.

| # | Finding | Resolution |
|---|---|---|
| 1 | The work cap cannot separate sparse BYSETPOS rules | Static weighted cost checked before iteration, plus the iterator cap as backstop. Whole-compilation fixtures (R-3). |
| 2 | `wnomask` still allocated per year | Reuse `wnomask` too, audit `rebuild`, weight BYWEEKNO, add the fixture (R-3). |
| 3 | Unfolding allocates before limits | Unfolding is linear in the input and unchanged from v1.14.0. The limits bound everything VTIMEZONE processing adds, and NFR-002 is measured as allocation beyond the zone-free baseline. The brief's pre-unfold wording is superseded (R-3). |
| 4 | A year-10000 onset can govern local 9999 instants | Supported domain for compiled zones ends at 9999-12-31 00:00 UTC. Accepted narrowing, documented, Kent told. The mutation entry is fixed (R-2, R-9). |
| 5 | UTC-name fix over-applied | Limited to `timeToRFCDatetimeStr`. RDATE, EXDATE and PERIOD paths are unchanged, and the expected rows are listed per path (R-7). |
| 6 | Raw onset record loses TZOFFSETFROM | Record carries the observance index (R-2). |

## R-13 Post-plan review 3 (Codex, 2026-12-19): resolutions

NO-GO with 5 major and 1 minor findings.

| # | Finding | Resolution |
|---|---|---|
| 1 | COUNT shortens the static span | COUNT never shortens it, and a fixture is added (R-3). |
| 2 | Unfolding versus absolute bounds | Kent chose "beyond the zone-free baseline", and NFR-002 is amended. |
| 3 | Last UTC day of 9999 | Kent accepted the narrowed range, and C-004 is amended. |
| 4 | A compiled zone named `UTC` with a changing offset | Documented writer limit, with a comparator row; fixed `UTC` locations keep `Z` (R-7). |
| 5 | Oracle initial onset too close to 1970 transitions | Initial onset on 1969-12-25; the zones that hit it must compile (R-8). |
| 6 | Wrapper properties | VCALENDAR properties are ignored; other components or bare properties are errors (contract). |

## R-14 Post-plan review 4 (Codex, 2026-12-19): resolutions

NO-GO with 1 major and 1 minor finding.

| # | Finding | Resolution |
|---|---|---|
| 1 | The depth limit rejects zone-free nesting | No depth limit for zone-free text. Inside a VTIMEZONE, only one level of STANDARD or DAYLIGHT. Golden cases cover balanced zone-free nesting beyond eight levels in both modes and on both the string and slice paths, plus a rejection test for nesting inside a VTIMEZONE (data-model, R-3). |
| 2 | Zero DTSTART or UNTIL sentinels | Compiler-local evaluation zone one second away, with regression cases (R-2). |

## R-15 Post-plan review 5 (Codex, 2026-12-19)

GO. One minor finding, the sign of the one-second shift, is resolved in R-2.
