# Decision Moment `01M97QWP32QK3GBFT2HNVMPYD4`

- **Mission:** `dst-gap-erratum-4271-01M97QDR`
- **Origin flow:** `plan`
- **Slot key:** `plan.architecture.shifted-instance-ordering`
- **Input key:** `shifted_instance_ordering`
- **Status:** `resolved`
- **Created:** `2026-12-07T07:53:29.954465+00:00`
- **Resolved:** `2026-12-07T07:57:04.930053+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Shifted gap instances can resolve later than the next nominal candidates (e.g. Lord Howe 30-min gap with MINUTELY;INTERVAL=20, or a midnight gap shifting into the next day), and emit() drops anything not after the last instant. How should the iterator restore chronological order?

## Options

- Small pending buffer of shifted instants, flushed in instant order before any later instant is emitted (spans periods)
- Re-sort only within each frequency period (does not fix cross-period cases)
- Other

## Final answer

Small pending buffer of shifted instants, flushed in instant order before any later instant is emitted (spans periods)

## Rationale

_(none)_

## Change log

- `2026-12-07T07:53:29.954465+00:00` - opened
- `2026-12-07T07:57:04.930053+00:00` - resolved (final_answer="Small pending buffer of shifted instants, flushed in instant order before any later instant is emitted (spans periods)")
