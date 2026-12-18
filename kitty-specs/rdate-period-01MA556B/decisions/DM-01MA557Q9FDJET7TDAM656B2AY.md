# Decision Moment `01MA557Q9FDJET7TDAM656B2AY`

- **Mission:** `rdate-period-01MA556B`
- **Origin flow:** `specify`
- **Slot key:** `specify.validation.invalid-period`
- **Input key:** `invalid_period`
- **Status:** `resolved`
- **Created:** `2026-12-18T18:04:41.647174+00:00`
- **Resolved:** `2026-12-18T18:04:51.464724+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

A period whose end is not after its start, or whose duration is not positive, violates RFC 5545 §3.3.9. Reject it in both default and Lenient parsing, or accept it in Lenient?

## Options

- Reject in both modes
- Accept start in Lenient
- Other

## Final answer

Reject in both modes. Lead decision (Kent delegated requirement calls to the lead, 2026-12-16): the Lenient contract covers what v1.10.0 accepted, and v1.10.0 rejected every PERIOD value, so no stored rule depends on an invalid period being accepted. RFC 5545 §3.3.9: the start MUST be before the end, and the duration is positive.

## Rationale

_(none)_

## Change log

- `2026-12-18T18:04:41.647174+00:00` - opened
- `2026-12-18T18:04:51.464724+00:00` - resolved (final_answer="Reject in both modes. Lead decision (Kent delegated requirement calls to the lead, 2026-12-16): the Lenient contract covers what v1.10.0 accepted, and v1.10.0 rejected every PERIOD value, so no stored rule depends on an invalid period being accepted. RFC 5545 §3.3.9: the start MUST be before the end, and the duration is positive.")
