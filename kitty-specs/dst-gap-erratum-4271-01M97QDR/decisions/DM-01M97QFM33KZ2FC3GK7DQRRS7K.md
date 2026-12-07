# Decision Moment `01M97QFM33KZ2FC3GK7DQRRS7K`

- **Mission:** `dst-gap-erratum-4271-01M97QDR`
- **Origin flow:** `specify`
- **Slot key:** `specify.rules.bysetpos-gap-collision`
- **Input key:** `bysetpos_gap_collision`
- **Status:** `resolved`
- **Created:** `2026-12-07T07:46:21.923195+00:00`
- **Resolved:** `2026-12-07T07:49:08.842751+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

When a gap instance shifts onto an instant the same period already produces (e.g. BYHOUR=2,3;BYMINUTE=30 on a spring-forward day gives 03:30 twice), does BYSETPOS rank the period's instances after duplicates are removed, or before?

## Options

- Dedupe first, then rank (BYSETPOS=2 finds no second instance that day)
- Rank first, then dedupe the final set (BYSETPOS=2 yields 03:30)
- Other

## Final answer

Dedupe first, then rank (BYSETPOS=2 finds no second instance that day)

## Rationale

_(none)_

## Change log

- `2026-12-07T07:46:21.923195+00:00` - opened
- `2026-12-07T07:49:08.842751+00:00` - resolved (final_answer="Dedupe first, then rank (BYSETPOS=2 finds no second instance that day)")
