# Decision Moment `01M9KTC48H57KHTJAD87BHMHC3`

- **Mission:** `calendar-text-interop-01M9KNSV`
- **Origin flow:** `plan`
- **Slot key:** `plan.sets.date-exdate-timed-start`
- **Input key:** `date_exdate_timed_start`
- **Status:** `resolved`
- **Created:** `2026-12-12T00:27:46.321956+00:00`
- **Resolved:** `2026-12-12T02:26:43.535580+00:00`
- **Resolved by:** `Kent Gale`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

D25: a VALUE=DATE EXDATE in a set whose DTSTART is a DATE-TIME: (a) keep exact-instant matching (it excludes nothing unless an occurrence is at midnight), as today and python-dateutil; (b) exclude every occurrence on that calendar date in the occurrence's zone, as libical and ical.js do; a third named Lenient exception?

## Options

- a
- b
- Other

## Final answer

b

## Rationale

A DATE EXDATE without TZID excludes every occurrence on that civil date in the occurrence's zone, as libical and ical.js do (R-7).

## Change log

- `2026-12-12T00:27:46.321956+00:00` - opened
- `2026-12-12T02:26:43.535580+00:00` - resolved (final_answer="b")
