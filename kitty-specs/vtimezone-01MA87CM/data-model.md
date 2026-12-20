# Data model: VTIMEZONE definitions

All types are unexported except where noted. The only exported addition is `ParseVTimezone` (contracts/parse-vtimezone.md).

## Component structure (structural pass)

- **Input:** content lines after unfolding (`logicalLines` or `elementLines`).
- **Fast path:** no line named BEGIN or END. The input is returned unchanged.
- **Output:**
  - `props []string`: the candidate component's property lines, in source order, without its own BEGIN/END.
  - `zones []vtzSource`: each VTIMEZONE block, as its lines (including its observances' BEGIN/END), with its line number for error text.
- **Invariants:**
  - BEGIN/END names match and nest. Zone-free text has no depth limit (post-plan review 4, finding 1): balanced nesting of any depth is accepted as in v1.14.0. The pass tracks depth with a stack slice, not recursion, so its cost is linear in the lines. Inside a VTIMEZONE only STANDARD and DAYLIGHT may nest, one level, and anything deeper is an error.
  - At most one candidate component:
    - bare properties outside every component; or
    - one VEVENT, VTODO or VJOURNAL, optionally inside one VCALENDAR; or
    - one VCALENDAR's own properties when it holds no event component.
  - Bare properties beside an event component, two event components, or two VCALENDARs are an error.
  - Lines inside a VTIMEZONE or any other nested component never reach `props`.
  - Component names compare after ASCII upper-casing, as property names do (v1.12.1 folding).

## `vtzDefinition`

Read from one VTIMEZONE block.

| Field | Source | Rule |
|---|---|---|
| `tzid` | TZID property value, TEXT-decoded | exactly one; case and a leading `/` kept |
| `observances` | STANDARD and DAYLIGHT blocks | 1 to 1,000 |

Other VTIMEZONE properties (LAST-MODIFIED, TZURL, `X-`, RFC 7808) are ignored. A nested component other than STANDARD or DAYLIGHT is an error.

## `observance`

| Field | Source | Rule |
|---|---|---|
| `daylight` | component name | DAYLIGHT means true |
| `start` | DTSTART | exactly one; local DATE-TIME; no TZID, no `Z`, no VALUE=DATE |
| `from`, `to` | TZOFFSETFROM, TZOFFSETTO | exactly one each; `[+-]HHMM[SS]`, hours 00 to 23, minutes and seconds 00 to 59, no negative zero; seconds of offset as int |
| `rule` | RRULE | at most one; RFC 5545 rule parts only (no inline DTSTART, no BYEASTER); default-mode conformance; FREQ=YEARLY; UNTIL, if present, a UTC DATE-TIME; BYHOUR × BYMINUTE × BYSECOND sizes at most 24 |
| `rdates` | RDATE (any number) | local DATE-TIME values only; no TZID, no `Z`, no DATE or PERIOD |
| `name` | first TZNAME | optional; else the numeric form of `to`, such as `+0130` |

Onsets are the `rule`'s occurrences (which include `start` only when the rule produces it) plus each `rdate`. Without a `rule`, they are `start` and each `rdate` (research R-10). All are local times read in `time.FixedZone("", from)`. Each onset is the UTC instant `local - from`.

## `timeline` (compiled form)

- **Transition:** UTC instant, type index.
- **Zone type:** (offset seconds, isDST, name).
  - Type 0 is the offset before the first onset: the earliest onset's `from`, the DST flag of the opposite observance kind (a STANDARD onset decides a tie), and a numeric name. No transition refers to it (research R-5).
- **Construction:**
  1. **Expand** each observance (R-2):
     - the rule runs to COUNT, UNTIL or the end of local year 9999, under the private iterator work cap;
     - its RDATEs are added whatever UNTIL and COUNT say.

     A static weighted cost (research R-3) is checked first. Raw (instant, type, observance index) onsets are collected under the raw-onset cap. A definition with no onset at all is an error.
  2. **Sort** all onsets globally by instant; nothing is pruned before this. Group equal instants: identical tuples collapse to one, and different tuples are an error. Tied earliest onsets must also agree on `from`.
  3. **Prune** transitions whose tuple equals the one in force.
  4. **Profile** (D-C):
     - every offset is within ±24 h (guaranteed by the hour grammar);
     - every jump, including from type 0 to the first transition, is at most 24 h;
     - consecutive transitions are more than 72 h apart.
  5. **Encode** as TZif v2 (R-1): at most 255 types besides type 0, and at most 255 abbreviation bytes.
- **Result:** `*time.Location` named `tzid`, immutable.

## Parse-local zone table

- `map[string]*time.Location`, keyed by exact TZID, built once per parse after the structural pass and before any property is read.
- It is carried in `parseConfig`, beside `resolver`.
- It is consulted first by `loadTZID`, with `fromResolver = true`, so the parse metadata keeps the TZID.
- It is never shared between parses.

## Errors

Every VTIMEZONE error starts with `VTIMEZONE <tzid>:` (or `VTIMEZONE (line N):` before the TZID is known), then names the property or limit. Structural errors name the BEGIN/END lines involved. Error values are plain `error`; no new exported error type.
