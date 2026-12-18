# Data model: RDATE values of type PERIOD

## E-1 parsedTime (private, existing)

| Field | Type | Meaning |
|-------|------|---------|
| form, hasTZID | timeForm (uint8), bool | Existing. Now declared next to each other, so both fit in one word |
| nominal, location, snapshot, tzid | existing | How the value was written (unchanged) |
| **period** | *periodEnd | New. Nil unless the value was read from `RDATE;VALUE=PERIOD` |

`unsafe.Sizeof(parsedTime{})` doesn't grow: 112 bytes on 64-bit platforms. The test asserts it only on 64-bit, where the size was measured (`unsafe.Sizeof(uintptr(0)) == 8`); on 386 it logs the size. The allocation benchmarks remain the real NFR-001 check.

**periodEnd** (new, private, immutable after parsing)

| Field | Type | Meaning |
|-------|------|---------|
| end | time.Time | The resolved end instant, for an explicit end |
| endUTC | bool | The explicit end was written in UTC (`Z`) |
| duration | string | For a duration end: its text, upper-cased with its sign kept (`PT1H`, `+P1D`); empty for an explicit end |

**Invariants**

- `period != nil` only for RDATE values parsed from rule-set text. EXDATE values and `StrToDates` results never carry it.
- `duration != ""` marks a duration end. Otherwise `end` holds the explicit end, which may legitimately be Go's zero time (`00010101T000000Z`). Code never tests `end.IsZero()`.
- `period` is used only while `valid(t)` holds for the stored time:
  - **Instant or location changed:** if code stores a different instant or location at that index, the value is written as in v1.13.0.
  - **Equal time stored again:** if code writes back an equal time in the same location, the period is kept. Tests pin this down.
  - **`SetRDates`:** clears all metadata.
  - **`RDate`:** appends nil metadata and keeps the existing periods.
- Descriptors are immutable after parsing, so `Set.Clone` shares the pointers.
- `affectsOutput()` is true when `period != nil`.

## E-2 Period value (lexical, not a Go type)

- **Explicit-end form:** `<start>/<end>`.
- **Duration form:** `<start>/<dur-value>`.
- `start`: DATE-TIME (15 or 16 characters), never DATE.

**Validation, in order**

1. The value contains exactly one `/`. Otherwise: `RDATE: bad period "<value>"`.
2. The start parses as a DATE-TIME in the property location. A DATE is rejected.
3. The end is checked:
   - It begins with `P`, `+P` or `-P`: it must match the §3.3.6 grammar, carry no `-` sign, and have a non-zero component.
   - Otherwise it must parse as a DATE-TIME in the same location (or UTC with `Z`), resolved like any RDATE value (see research R-5), and be strictly after the start by instant.
4. If any VALUE parameter is PERIOD, the property has exactly one VALUE parameter (FR-008).
5. Any failure is an error that names RDATE (wrapped like E-2 and E-6 errors today). It is returned in both modes.

## E-3 Output line

`RDATE;VALUE=PERIOD`, then the start as written for a DATE-TIME RDATE (`;TZID=…:<local>` or `:<utc>`), then `/`, then the end:

- an explicit end in UTC with `Z`, when the end was read in UTC or the start is written in UTC;
- otherwise the end's local digits in the start's written location;
- or the duration text.

One line per value, in RDATE order, as today.
