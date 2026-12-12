# Decision Moment `01M9KNTBV3HVGQQADJ73DCNM42`

- **Mission:** `calendar-text-interop-01M9KNSV`
- **Origin flow:** `specify`
- **Slot key:** `specify.scope.lenient-date-time-parts`
- **Input key:** `lenient_date_time_parts`
- **Status:** `resolved`
- **Created:** `2026-12-11T23:08:09.955447+00:00`
- **Resolved:** `2026-12-12T00:22:52.980562+00:00`
- **Resolved by:** `Kent Gale`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

D19: Lenient and a DATE DTSTART with BYHOUR/BYMINUTE/BYSECOND: (a) ignore the time parts per RFC, as a named exception to the Vikunja Lenient agreement; (b) keep today's output in Lenient; (c) defer the Lenient change to 2.0.0?

## Options

- a
- b
- c
- Other

## Final answer

a

## Rationale

Kent, 2026-12-12, together with D23 (D17 switched to (b): ignore BYHOUR/BYMINUTE/BYSECOND with a DATE DTSTART in both modes, per RFC 5545 3.3.10). Lenient's output for that form changes as a named exception to the Vikunja Lenient agreement; the Vikunja lead reports no Vikunja evaluation changes and has no objection.

## Change log

- `2026-12-11T23:08:09.955447+00:00` - opened
- `2026-12-12T00:22:52.980562+00:00` - resolved (final_answer="a")
