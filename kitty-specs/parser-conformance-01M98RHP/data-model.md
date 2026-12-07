# Data model: conformance checks and messages

Entities are parse-time only; no stored data changes.

## Rule parts

The RECUR parts the parser knows: FREQ, INTERVAL, COUNT, UNTIL, WKST, BYSETPOS, BYMONTH,
BYMONTHDAY, BYYEARDAY, BYWEEKNO, BYDAY, BYHOUR, BYMINUTE, BYSECOND, plus the extensions BYEASTER
and inline DTSTART. "Another BY part" (check 10) means any BY part other than BYSETPOS, including
BYEASTER, because BYEASTER selects days.

## Check catalogue (default parsing only; order per research R-6)

Messages use the part and value exactly as written in the rule text. Every message ends with
`(RFC 5545 section 3.3.10)` and the error wraps `ErrNonConformingRule`. Run order (research R-6):
existing errors first; then, under the default, the RFC value ranges (`NewRRule`'s ranges and
messages, except that BYSECOND allows 60; no sentinel); then check 1, check 0, checks 2–10.

Value grammar used by check 0 (leading zeros allowed; COUNT and INTERVAL are left to checks 2
and 3): `BYSECOND`, `BYMINUTE`, `BYHOUR`, `BYMONTH` 1–2 digits, no sign; `BYMONTHDAY`, `BYWEEKNO` optional
sign and 1–2 digits; `BYYEARDAY`, `BYSETPOS` optional sign and 1–3 digits; `BYDAY` items follow
`[[plus / minus] ordwk] weekday`: an optional number of 1–2 digits, not zero, which may carry a
sign, then a weekday (`MO`, `1MO`, `01MO`, `+1MO`, `-1MO` are all valid); `WKST` a weekday only. Positive controls that
must stay accepted: `COUNT=01`, `INTERVAL=01`, `BYMONTH=01`, `BYDAY=1MO`, `BYDAY=01MO`, `BYDAY=+01MO`,
`BYSETPOS=-001`, `COUNT=2;FREQ=DAILY`, and `BYSECOND=60` through the options parser.

| # | Condition | Example input | Message |
|---|---|---|---|
| 0 | a value breaks the part's grammar (research R-1 item 13) | `BYHOUR=+9`, `BYDAY=0MO`, `WKST=1MO` | `BYHOUR=+9 is not a valid BYHOUR value; write a number from 0 to 23 without a sign` · `BYDAY=0MO is not a valid weekday; a weekday number must be 1 to 53 or -1 to -53, or omitted` · `WKST=1MO is not a valid WKST value; WKST takes a weekday without a number, such as MO` |
| 1 | a part appears twice | `FREQ=DAILY;FREQ=WEEKLY` | `FREQ appears more than once (FREQ=DAILY, then FREQ=WEEKLY); each rule part may appear only once` |
| 2 | COUNT not digits only, or < 1 | `COUNT=0` | `COUNT=0 is not allowed; COUNT must be a whole number of 1 or more, because DTSTART counts as the first occurrence` |
| 3 | INTERVAL not digits only, or 0 (negative keeps its existing error) | `INTERVAL=0` | `INTERVAL=0 is not allowed; INTERVAL must be a whole number of 1 or more` |
| 4 | COUNT and UNTIL both present | `COUNT=3;UNTIL=…` | `COUNT=3 and UNTIL=20270201T000000Z cannot both be used; end the rule either after a number of occurrences (COUNT) or at a time (UNTIL)` |
| 5 | BYWEEKNO, FREQ not YEARLY | `FREQ=MONTHLY;BYWEEKNO=2` | `BYWEEKNO=2 cannot be used with FREQ=MONTHLY; BYWEEKNO only works with FREQ=YEARLY` |
| 6 | BYYEARDAY with DAILY, WEEKLY, MONTHLY | `FREQ=MONTHLY;BYYEARDAY=10` | `BYYEARDAY=10 cannot be used with FREQ=MONTHLY; use it with FREQ=YEARLY, HOURLY, MINUTELY or SECONDLY` |
| 7 | BYMONTHDAY with WEEKLY | `FREQ=WEEKLY;BYMONTHDAY=5` | `BYMONTHDAY=5 cannot be used with FREQ=WEEKLY; choose another frequency, or use BYDAY to pick weekdays` |
| 8 | numbered BYDAY, FREQ not MONTHLY/YEARLY | `FREQ=DAILY;BYDAY=1MO` | `BYDAY=1MO uses a numbered weekday (1MO), which needs FREQ=MONTHLY or FREQ=YEARLY; with FREQ=DAILY write the weekday without a number (MO)` |
| 9 | numbered BYDAY, YEARLY with BYWEEKNO | `FREQ=YEARLY;BYWEEKNO=2;BYDAY=1MO` | `BYDAY=1MO uses a numbered weekday (1MO), which cannot be combined with BYWEEKNO; write the weekday without a number (MO)` |
| 10 | BYSETPOS without another BY part | `FREQ=MONTHLY;BYSETPOS=1` | `BYSETPOS=1 needs another BY rule part, such as BYDAY or BYMONTHDAY, to choose from` |

*Correction (2026-12-07, from the post-merge review):* the implementation refines two check-0
messages above, and `forbiddenForms` in `str_conformance_test.go` pins the exact text, which is
authoritative. Grammar messages state the digit count (`BYHOUR=+9 is not a valid BYHOUR value;
write a number from 0 to 23 without a sign, using one or two digits`), and the BYDAY message names
the item and the width (`BYDAY=0MO is not a valid weekday (0MO); a weekday number must be 1 to 53
or -1 to -53, using one or two digits, or omitted`). Lists with several items name the offending one.

*Correction (2026-12-07, from the post-merge review):* the implementation refines two check-0
messages above, and `forbiddenForms` in `str_conformance_test.go` pins the exact text, which is
authoritative. Grammar messages state the digit count (`BYHOUR=+9 is not a valid BYHOUR value;
write a number from 0 to 23 without a sign, using one or two digits`), and the BYDAY message names
the item and the width (`BYDAY=0MO is not a valid weekday (0MO); a weekday number must be 1 to 53
or -1 to -53, using one or two digits, or omitted`). Lists with several items name the offending one.

Substitutions (analysis F7): `<PART>=<value>` is the whole part exactly as written (for BYDAY,
the whole list, e.g. `BYDAY=MO,1TU`); the parenthesised item is the first offending list item as
written (e.g. `1TU`, `+01TU`); the weekday suggested is that item's two-letter weekday code. In
checks 1 and 4, values are as written. Check 11 (time parts with a DATE DTSTART) was withdrawn
at analysis; see research R-1 item 10.

## Lenient mode

Checks 0–10 and the added range validation are skipped. The #25 set-error form applies in both
modes. Every other parse step and every `NewRRule` validation is the same
in both modes.

## Set errors (#25)

`invalid RRULE line "<line as given>": <cause>`, wrapping the cause.
