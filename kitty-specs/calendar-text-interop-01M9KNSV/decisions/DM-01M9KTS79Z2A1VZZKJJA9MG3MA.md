# Decision Moment `01M9KTS79Z2A1VZZKJJA9MG3MA`

- **Mission:** `calendar-text-interop-01M9KNSV`
- **Origin flow:** `plan`
- **Slot key:** `plan.api.parser-unkeyed-literals`
- **Input key:** `parser_unkeyed_literals`
- **Status:** `resolved`
- **Created:** `2026-12-12T00:34:55.423747+00:00`
- **Resolved:** `2026-12-12T02:26:44.914538+00:00`
- **Resolved by:** `Kent Gale`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

D26: adding the Resolver field to Parser stops unkeyed literals such as rrule.Parser{true} from compiling (keyed Parser{Lenient: true} is unaffected). (a) accept, as Go's compatibility promise does for added struct fields, documented in the changelog; (b) keep Parser unchanged and add a separate wrapping type for the resolver?

## Options

- a
- b
- Other

## Final answer

a

## Rationale

Accept that unkeyed Parser{true} literals stop compiling; Go's compatibility promise allows added struct fields. Changelog entry with keyed migration (R-5).

## Change log

- `2026-12-12T00:34:55.423747+00:00` - opened
- `2026-12-12T02:26:44.914538+00:00` - resolved (final_answer="a")
