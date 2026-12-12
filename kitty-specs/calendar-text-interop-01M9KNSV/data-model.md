# Data model: calendar-text interoperability

## Entities

### Content line (unexported)

| Field | Meaning |
|---|---|
| `name` | property name, upper-cased |
| `params` | ordered list of parameters, each a name (upper-cased) and a value (unquoted, case kept) |
| `value` | text after the first colon outside quotes |
| `raw` | the logical line as read after unfolding, used in error messages |

Invariants:
- `name` is non-empty and contains no `=`, `;` or `:`.
- `params` keeps every parameter in order, repeats included, and is processed as today: the last
  TZID wins, and each VALUE is checked (R-4; review 2, finding 4).

### parsedTime (existing, unexported; gains one field)

| Field | Change |
|---|---|
| `form` | unchanged: DATE, UTC, floating or TZID |
| `nominal`, `location`, `snapshot` | unchanged |
| `hasTZID` | **new**: a TZID parameter was read, whether Go or the resolver supplied the zone (review 2, finding 1) |
| `tzid` | **new**: the TZID text as read, set only when the resolver supplied the location |

The output rule for RDATE and EXDATE entries with valid metadata:

| Entry | Written as |
|---|---|
| DATE, `hasTZID` false | `;VALUE=DATE:YYYYMMDD` (new) |
| DATE, `hasTZID` true, Go-loaded zone | as today: `timeToRFCDatetimeStr`, a midnight date-time in that zone |
| DATE, `hasTZID` true, resolver zone | `;TZID=<tzid>:YYYYMMDDT000000`, the name as read, quoted if needed (new) |
| DATE-TIME, resolver zone | `;TZID=<tzid>:<local time>`, quoted if needed (new) |
| anything else, or no or invalid metadata | as today: `timeToRFCDatetimeStr` |

DTSTART follows the same rule for resolver zones and is otherwise unchanged.

The DATE classification is shared with D25's matching. An EXDATE counts as DATE only when it is
DATE with `hasTZID` false, the only case written back as DATE, so matching survives the round trip
(review 2, finding 2).

### Set (existing; gains two unexported fields)

| Field | Change |
|---|---|
| `rdateParsed []*parsedTime` | **new**, parallel to `rdate`: an entry is nil when the value came from a public setter |
| `exdateParsed []*parsedTime` | **new**, parallel to `exdate` |

Invariant: either the slice is nil, meaning every entry is nil, or its length equals that of its
partner. Every mutator keeps them aligned:
- `RDate` and `ExDate` append nil;
- `SetRDates` and `SetExDates` reset to nil;
- the parser appends metadata.

`Recurrence()` uses an entry only when `parsedTime.valid(t)` holds for the stored time.
`Iterator()` reads the times only. Under D25 (b) (resolved 2026-12-12) it also reads which EXDATEs are DATE, from a copy
taken at iterator creation, as v1.11.1 copies the slices.

### RRule (existing; gains one unexported field)

| Field | Change |
|---|---|
| `bysecond` | unchanged meaning; 60 is never stored here |
| `byhour`, `byminute`, `bysecond` | when the parsed start is DATE, built as if the options had none (R-8). This step comes first |
| `empty bool` | **new**: true when the BYSECOND left **after** the R-8 step is non-empty and only 60. Iterators end at once. So a DATE start with `BYSECOND=60` gives the dates, not nothing (review 2, finding 3) |

`OrigOptions` keeps every part as given, including 60 and the ignored time parts, so `String()`
writes them back.

## Transformations

1. **Parse** (both modes, in order):
   1. unfold and split;
   2. read each line;
   3. DTSTART, which may come from the shared start;
   4. RRULE parts, upper-cased;
   5. the existing checks: syntax, then, by mode, ranges and conformance;
   6. `NewRRule`, whose evaluation copies leave out the time parts when the start is DATE (R-8).
2. **TZID**: `LoadLocation`, then the resolver, then an error (E-1 to E-4).
3. **Print**: DTSTART, then RRULE as today, then each RDATE and each EXDATE. Exactly two kinds
   of entry change, each only when its metadata is valid:
   - DATE read without a TZID, written `;VALUE=DATE:YYYYMMDD`;
   - a resolver-supplied TZID, written with the name as read, quoted if needed.

   Everything else is written as today (R-6).

## Error catalogue (new or changed messages)

| ID | When | Text |
|---|---|---|
| E-1 | an unknown zone and no resolver | unchanged: Go's `unknown time zone <name>` inside today's wrapping |
| E-2 | `VALUE` is neither DATE nor DATE-TIME | `<PROP>: unsupported VALUE=<value>` |
| E-3 | the resolver fails | `TZID "<name>": <LoadLocation error>; resolver: <resolver error>` |
| E-4 | the resolver returns a nil location | `TZID "<name>": resolver returned no location` |
| E-6 | an unterminated quoted value | `<PROP>: unterminated quoted parameter value` |

E-2, E-3, E-4 and E-6 are new failure texts for input v1.11.1 already rejected with other text, or newly
detected. Because v1.11.1 rejected that input, the golden comparison checks these error texts
only in their own new rows. Rows v1.11.1 rejected and that are still rejected keep their exact
text unless `overrides.json` lists them.
