# Decision Moment `01MA88YA2972FDYXFS6FSWS31S`

- **Mission:** `vtimezone-01MA87CM`
- **Origin flow:** `plan`
- **Slot key:** `plan.horizon.last-utc-day`
- **Input key:** `last_utc_day`
- **Status:** `resolved`
- **Created:** `2026-12-19T23:07:10.793210+00:00`
- **Resolved:** `2026-12-20T00:23:26.313547+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Last UTC day of 9999: support onsets at local year 10000 that govern it (compiler-only 400-year shift, no iterator change), or end compiled zones' supported range at 9999-12-31 00:00 UTC?

## Options

- Support it with the 400-year shift
- End the range at 9999-12-31 00:00 UTC
- Other

## Final answer

Kent 2026-12-19: compiled zones' supported range ends at 9999-12-31 00:00 UTC; last offset stays in force after; documented.

## Rationale

_(none)_

## Change log

- `2026-12-19T23:07:10.793210+00:00` - opened
- `2026-12-20T00:23:26.313547+00:00` - resolved (final_answer="Kent 2026-12-19: compiled zones' supported range ends at 9999-12-31 00:00 UTC; last offset stays in force after; documented.")
