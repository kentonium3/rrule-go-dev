# Decision Moment `01M9KP2P79KH8FB0KXCENP5Y07`

- **Mission:** `calendar-text-interop-01M9KNSV`
- **Origin flow:** `plan`
- **Slot key:** `plan.api.tzid-resolver-shape`
- **Input key:** `tzid_resolver_shape`
- **Status:** `resolved`
- **Created:** `2026-12-11T23:12:42.729903+00:00`
- **Resolved:** `2026-12-11T23:14:47.168018+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

D22: shape of the TZID resolver: (a) an interface-typed field on Parser (TZIDResolver with a func adapter), keeping Parser comparable; (b) a func-typed field on Parser, simplest but makes Parser values non-comparable, a compile break for any caller that compares them; (c) a method returning a configured parser

## Options

- a
- b
- c
- Other

## Final answer

a: interface-typed Resolver field on Parser (TZIDResolver, TZIDResolverFunc adapter); Kent 2026-12-11

## Rationale

_(none)_

## Change log

- `2026-12-11T23:12:42.729903+00:00` - opened
- `2026-12-11T23:14:47.168018+00:00` - resolved (final_answer="a: interface-typed Resolver field on Parser (TZIDResolver, TZIDResolverFunc adapter); Kent 2026-12-11")
