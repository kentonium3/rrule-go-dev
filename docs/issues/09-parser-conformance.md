# 09: Reject rule forms RFC 5545 forbids, with a lenient option

GitHub issues: kentonium3/rrule-go#15 (public, P2) and kentonium3/rrule-go#25 (public). Milestone
1.11.0. Decided by Kent 2026-12-07: **reject by default, with an explicit lenient opt-out.**

**Normative rule:** RFC 5545 §3.3.10 (RECUR), with its verified errata.

## The defect

`StrToROption`, `StrToRRule` and the set parsers accept, then evaluate, rule forms that §3.3.10
forbids. Measured on v1.10.0 (DTSTART `20270101T000000Z`, one year of output):

| Rule | §3.3.10 | v1.10.0 |
|---|---|---|
| `FREQ=DAILY;FREQ=WEEKLY` | each rule part at most once | runs WEEKLY; `String()` drops DAILY |
| `FREQ=DAILY;INTERVAL=2;INTERVAL=3` | each rule part at most once | runs INTERVAL=3 |
| `FREQ=DAILY;COUNT=3;UNTIL=20270201T000000Z` | COUNT and UNTIL MUST NOT both occur | both kept; 3 results |
| `FREQ=DAILY;INTERVAL=0` | INTERVAL is a positive integer | read as 1; `String()` drops it |
| `FREQ=MONTHLY;BYWEEKNO=2` | BYWEEKNO only with YEARLY | 7 results, all in week 2 |
| `FREQ=MONTHLY;BYYEARDAY=10` | BYYEARDAY not with DAILY, WEEKLY or MONTHLY | 1 result |
| `FREQ=WEEKLY;BYMONTHDAY=5` | BYMONTHDAY not with WEEKLY | 12 results, one a month |
| `FREQ=DAILY;BYDAY=1MO` | numbered BYDAY only with MONTHLY or YEARLY | runs every Monday |
| `FREQ=YEARLY;BYWEEKNO=2;BYDAY=1MO` | no numbered BYDAY with YEARLY and BYWEEKNO | 0 results |
| `FREQ=MONTHLY;BYSETPOS=1` | BYSETPOS only with another BYxxx part | runs monthly |

Two further findings from the same probe, for the plan to rule on:

- `COUNT=0` is accepted and dropped: the rule becomes unbounded (366 results in a year), and
  `String()` omits it. The grammar is `count = 1*DIGIT`, so the RFC text must be checked before
  deciding whether 0 is forbidden, means no instances, or is out of scope.
- `INTERVAL=-1` is already rejected (`interval must be greater than 0`); keep it rejected.

The first two rows are the serious case: the rule silently means something other than what its
author wrote. The rest ask for evaluation the RFC leaves undefined.

**#25.** When an RRULE line in a set fails validation, `StrToRRuleSet`, `StrSliceToRRuleSet` and
`StrSliceToRRuleSetInLoc` return `NewRRule failed: <nil>`: `str.go` formats the nil rule instead
of the error. Expected: the cause is included and wrapped, so `errors.Unwrap` returns it.

## The decision (Kent, 2026-12-07)

- **Default: reject.** Each forbidden form returns an error that names the rule part and the reason.
- **Lenient opt-out:** an explicit way for applications that store rules (Vikunja, for example)
  to load existing data and migrate it. It adds an exported identifier, so the release is v1.11.0,
  and the plan must justify the API shape.

## Questions the plan must settle

1. **The opt-out's shape.** A parse option, a `…Lenient` function family, or something else. It
   must cover every parse entry point: `StrToROption`, `StrToROptionInLocation`, `StrToRRule`,
   `StrToRRuleSet`, `StrSliceToRRuleSet`, `StrSliceToRRuleSetInLoc`. Go 1.16, no new dependencies,
   existing signatures unchanged.
2. **What lenient still rejects.** Whether the contradictory forms (a repeated rule part, COUNT
   with UNTIL, INTERVAL=0) stay rejected even in lenient mode, with lenient accepting only the
   undefined combinations. Under lenient, each accepted form must behave exactly as v1.10.0 does.
3. **`NewRRule` and `ROption`.** In a struct, `Interval: 0` and `Count: 0` mean "not set", so the
   struct path cannot tell them from forbidden input. State which checks, if any, also apply to
   `NewRRule` (for example the BY-part/FREQ combinations), and justify any behaviour change there
   against RRULE-001.
4. **EXRULE and repeated RRULE lines in sets.** These are already documented limits (EXRULE is
   ignored; the last RRULE wins). Decide whether they are in scope; the default is no.
5. **`COUNT=0`**, as above.
6. **Errors.** Wording that names the part, and whether to add a sentinel or typed error; any
   exported error is an API addition and needs the same justification.

## Acceptance

- Every row above, under default parsing, is a named regression test that fails on v1.10.0 first
  and then returns an error. Under the lenient option, each accepted row reproduces v1.10.0's
  occurrences and `String()` exactly.
- A fuzz or table test over the RECUR parts confirms that every rule which parses without error
  under the default is a rule §3.3.10 permits.
- **Golden comparison against v1.10.0:** every rule that v1.10.0 accepts and §3.3.10 permits gives
  byte-identical occurrences and `String()` output. The only differences allowed are rejections of
  forbidden forms. List each one.
- #25: set parsing reports and wraps the cause; a test fails on v1.10.0 first.
- The changelog lists every newly rejected form, with the lenient option as the migration path.
- Vikunja stores user rules. Its maintainers are told of the change before release; that is
  coordination, not a gate on this mission.

## After the mission

The mission ends with a PR to `main` in this repository. Porting to `kentonium3/rrule-go` follows
`docs/runbooks/changelog-flow.md` and needs Kent's sign-off on the exact copy.
