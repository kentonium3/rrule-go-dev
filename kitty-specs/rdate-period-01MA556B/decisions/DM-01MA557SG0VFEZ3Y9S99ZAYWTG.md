# Decision Moment `01MA557SG0VFEZ3Y9S99ZAYWTG`

- **Mission:** `rdate-period-01MA556B`
- **Origin flow:** `specify`
- **Slot key:** `specify.scope.other-entry-points`
- **Input key:** `other_entry_points`
- **Status:** `resolved`
- **Created:** `2026-12-18T18:04:43.904734+00:00`
- **Resolved:** `2026-12-18T18:04:53.867525+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Which entry points accept PERIOD: only RDATE lines in rule-set text, or also StrToDates, StrToDatesInLoc and EXDATE?

## Options

- RDATE in set text only
- Also StrToDates
- Other

## Final answer

RDATE in set text only. Lead decision: RFC 5545 allows PERIOD only for RDATE (EXDATE takes DATE-TIME or DATE), and StrToDates and StrToDatesInLoc return bare times for RDATE and EXDATE alike, so they could not keep an end and would let a PERIOD EXDATE through. They keep rejecting PERIOD, as does EXDATE.

## Rationale

_(none)_

## Change log

- `2026-12-18T18:04:43.904734+00:00` - opened
- `2026-12-18T18:04:53.867525+00:00` - resolved (final_answer="RDATE in set text only. Lead decision: RFC 5545 allows PERIOD only for RDATE (EXDATE takes DATE-TIME or DATE), and StrToDates and StrToDatesInLoc return bare times for RDATE and EXDATE alike, so they could not keep an end and would let a PERIOD EXDATE through. They keep rejecting PERIOD, as does EXDATE.")
