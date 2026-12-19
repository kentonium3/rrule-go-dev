# Data model: Start queries near their window

No exported type changes. These are the private entities and the invariants the mission relies on.

## E-1 rIterator (private, existing)

| Field group | Carried across periods? | Rebuilt from the cursor when positioned |
|---|---|---|
| cursor (year, month, day, hour, minute, second, weekday) | set by `position` | yes |
| year tables (`iterInfo`), filled by `rebuild(year, month)` | no | yes, built once after positioning |
| sub-daily timeset and the `filtered` flag | no | yes |
| v1.12.2 expansion state, BYSETPOS scratch, caches | no | yes |
| `count` (COUNT) | **yes** | never positioned: E1 |
| `pending` (Erratum 4271 gap instants) | **yes** | before x by Lemma 1, so it can only affect values before x |
| `last` (de-duplication instant) | **yes** | before x, as for `pending` |
| `finished` / UNTIL / exhaustion (`attempts`) | **yes** | finishing early implies UNTIL < x, so neither walk has values at or after x |

Invariants 1 to 5 of plan.md go in the `rIterator` doc comment.

## E-2 Eligibility inputs (computed per query, not stored)

| Input | Source | Rule |
|---|---|---|
| x | query argument | `after` for `Between`; `dt` for `After`, `AfterN` and `Contains` |
| W | `[Jan 1 of DTSTART's civil year − 2 days, x + 2 days]` | offset range |
| minOffset(W) | `offsetFloor(loc, W)` | exact, or unknown (falls back) |
| T | `x − max(0, −minOffset(W))` | must be in a year ≤ 9999 |
| k | the largest grid period ≥ 1 with civil start ≤ T, aligned to INTERVAL | else falls back |

## E-3 Set merge state (private, existing)

The RDATE list, the rule iterators and the EXDATE pointers are unchanged. Positioning replaces only the rule iterator. S1 is checked once per query before it is used.
