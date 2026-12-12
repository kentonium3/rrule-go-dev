# Decision Moment `01M9KTC2YJ2KP6BBBQBX7X6379`

- **Mission:** `calendar-text-interop-01M9KNSV`
- **Origin flow:** `plan`
- **Slot key:** `plan.parsing.lf-folding`
- **Input key:** `lf_folding`
- **Status:** `resolved`
- **Created:** `2026-12-12T00:27:44.978781+00:00`
- **Resolved:** `2026-12-12T02:26:42.166759+00:00`
- **Resolved by:** `Kent Gale`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

D24: unfold a line break followed by a space or tab: (a) every line break, in both modes, as RFC 5545 3.1 does; an indented line that rrule-go ignores (unknown property, EXRULE) then joins the line before it, which is a second named Lenient exception; (b) CRLF always, LF only when the next line does not start with a property name; (c) CRLF only?

## Options

- a
- b
- c
- Other

## Final answer

a

## Rationale

An LF or CR line break followed by a space or tab is a fold, in both modes (R-2).

## Change log

- `2026-12-12T00:27:44.978781+00:00` - opened
- `2026-12-12T02:26:42.166759+00:00` - resolved (final_answer="a")
