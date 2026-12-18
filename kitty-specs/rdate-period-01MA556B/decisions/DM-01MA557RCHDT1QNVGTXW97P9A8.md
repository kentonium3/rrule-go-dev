# Decision Moment `01MA557RCHDT1QNVGTXW97P9A8`

- **Mission:** `rdate-period-01MA556B`
- **Origin flow:** `specify`
- **Slot key:** `specify.api.surface`
- **Input key:** `api_surface`
- **Status:** `resolved`
- **Created:** `2026-12-18T18:04:42.769069+00:00`
- **Resolved:** `2026-12-18T18:04:52.692188+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Does PERIOD support need any exported API, or are periods kept privately so String() writes them back, with existing RDATE accessors returning period starts?

## Options

- No new exported API
- Export a Period type and accessors
- Other

## Final answer

No new exported API. Lead decision: AGENTS.md rule 3 requires a plan justification for any exported addition, and no caller has asked to read period ends. Periods are kept with the set's private parse metadata so String() writes them back; GetRDate and the iterators return each period's start like any other RDATE. A later issue can add accessors if a user needs the ends.

## Rationale

_(none)_

## Change log

- `2026-12-18T18:04:42.769069+00:00` - opened
- `2026-12-18T18:04:52.692188+00:00` - resolved (final_answer="No new exported API. Lead decision: AGENTS.md rule 3 requires a plan justification for any exported addition, and no caller has asked to read period ends. Periods are kept with the set's private parse metadata so String() writes them back; GetRDate and the iterators return each period's start like any other RDATE. A later issue can add accessors if a user needs the ends.")
