# Decision Moment `01MA88Y8YRVTAWZY1WTCH9RK28`

- **Mission:** `vtimezone-01MA87CM`
- **Origin flow:** `plan`
- **Slot key:** `plan.limits.unfold-budget`
- **Input key:** `unfold_budget`
- **Status:** `resolved`
- **Created:** `2026-12-19T23:07:09.656305+00:00`
- **Resolved:** `2026-12-20T00:23:25.202644+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

NFR-002 absolute bounds vs unfolding: measure VTIMEZONE bounds as allocation beyond the v1.14.0 zone-free baseline (unfolding stays linear in input, as today), or add a pre-unfold scan that rejects oversized VTIMEZONE blocks before unfolding?

## Options

- Measure beyond the zone-free baseline
- Add a pre-unfold scan
- Other

## Final answer

Kent 2026-12-19: measure NFR-002 beyond the v1.14.0 zone-free baseline; input size is the caller's to bound; no pre-unfold scan.

## Rationale

_(none)_

## Change log

- `2026-12-19T23:07:09.656305+00:00` - opened
- `2026-12-20T00:23:25.202644+00:00` - resolved (final_answer="Kent 2026-12-19: measure NFR-002 beyond the v1.14.0 zone-free baseline; input size is the caller's to bound; no pre-unfold scan.")
