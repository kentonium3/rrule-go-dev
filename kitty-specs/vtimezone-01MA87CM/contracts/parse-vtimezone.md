# Contract: ParseVTimezone and parsing with VTIMEZONE components

## New exported function (C-001: the only exported addition)

```go
// ParseVTimezone reads one VTIMEZONE component (RFC 5545 section 3.6.5) and
// returns a location named by its TZID. The text may be wrapped in a
// VCALENDAR, whose own properties (VERSION, PRODID, CALSCALE, METHOD and any
// others) are ignored; it must hold exactly one VTIMEZONE and no other
// component.
func ParseVTimezone(text string) (*time.Location, error)
```

**Justification (AGENTS.md rule 3):** callers who store zones apart from rule text have no other way to build a location from a VTIMEZONE (decision D-A). One function covers it, and it plugs into the existing `Parser.Resolver`.

**Behaviour:**
- **Input:** text is read as content lines (folding, CRLF/LF/CR), as rule text is. A VCALENDAR wrapper's properties are ignored. Another component (VEVENT, or a second VTIMEZONE), or a bare property outside any component, is an error. Contract tests: a normal VERSION/PRODID wrapper, a bare VTIMEZONE, and each error case.
- **Result:** `loc.String()` returns the TZID exactly as read (TEXT-decoded).
- **Errors:** validation and limits are those in data-model.md and research R-3. An error leaves nothing behind.
- **Concurrency:** safe for concurrent use; there is no shared state.
- **Offsets:** each call returns a new location. Locations from equal text give equal offsets, names and DST flags.

**Example (contract test):**

```go
loc, err := rrule.ParseVTimezone(vtz) // TZID:Eastern Standard Time
p := rrule.Parser{Resolver: rrule.TZIDResolverFunc(func(name string) (*time.Location, error) {
	if name == loc.String() {
		return loc, nil
	}
	return nil, fmt.Errorf("unknown zone %q", name)
})}
set, err := p.RRuleSet("DTSTART;TZID=Eastern Standard Time:20250310T090000\nRRULE:FREQ=DAILY;COUNT=3")
```

## Changed parsing behaviour (existing signatures)

Entry points: `StrToROption`, `StrToROptionInLocation`, `StrToRRule`, `StrToRRuleSet`, `StrSliceToRRuleSet`, `StrSliceToRRuleSetInLoc`, `Parser.ROption`, `Parser.RRule`, `Parser.RRuleSet` and `Parser.RRuleSetFromLines`.

| Input | v1.14.0 | v1.15.0 |
|---|---|---|
| No BEGIN or END line | (any) | byte-identical results and errors |
| Set text with a VTIMEZONE | VTIMEZONE lines mixed into the set | set from its own lines, TZID defined by the VTIMEZONE |
| Rule/ROption text with a VTIMEZONE or a wrapper | error | parsed from the candidate component |
| One VEVENT/VCALENDAR wrapper, no VTIMEZONE (set path) | parsed (BEGIN/END ignored) | same result |
| VALARM without recurrence lines (set path) | parsed | same result |
| Unbalanced BEGIN/END, stray END, two candidate components, duplicate TZID | parsed as a mix (set path) | error, both modes |
| A VTIMEZONE that fails validation, limits or the zone profile | (misread) | error, both modes, even if unused |

**Rule/ROption path (clarified 2026-12-20, WP04 review):** the rule entry points keep their one-or-two-property grammar inside the candidate component. A wrapper holding only DTSTART and RRULE parses; one with any other property (UID, SUMMARY and so on) is rejected, as the same lines without the wrapper are. Set parsing ignores such properties.

**TZID resolution order:**
1. a VTIMEZONE in the parsed text;
2. `time.LoadLocation`;
3. `Parser.Resolver`.

Steps 2 and 3 are unchanged for undefined names, including the number and order of Resolver calls.

**Writing:**
- **Name only:** `String()` writes `TZID=<name>`, never a VTIMEZONE.
- **Quoting:** names containing `;`, `:` or `,` are quoted, for parsed values and for locations used in code.
- **UTC:** a DTSTART that has no parse metadata and whose location is named `UTC` is written with `Z` only when its offset is zero; otherwise with `;TZID=`. Other values keep their current UTC conversions, including the fallback for a second-fold instant.
