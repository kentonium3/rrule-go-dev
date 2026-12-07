# Research: Parser conformance (public #15, #25)

Mission `parser-conformance-01M98RHP`. Decisions below were made autonomously, preferring the
more durable option at each fork, and are recorded with their rationale. Revised after post-plan
review 1 (`reviews/post-plan-review-1.md`). Measurements are against public v1.10.0 (`kentonium3/rrule-go@v1.10.0`) through
the Go module proxy, 2026-12-07.

## R-0 Measured baseline

| Input (DTSTART `20270101T000000Z` unless shown) | v1.10.0 |
|---|---|
| The ten forms in #15 | all accepted (see brief 09 for each result) |
| `FREQ=DAILY;COUNT=0` | accepted; COUNT dropped; unbounded (366 results in a year) |
| `FREQ=DAILY;COUNT=-1` | accepted; `NewRRule` clamps to 0; unbounded; `String()` keeps `COUNT=-1` |
| `DTSTART;VALUE=DATE:20270101` + `FREQ=DAILY;BYHOUR=9;COUNT=2` | accepted; yields 09:00 UTC |
| `FREQ=DAILY;WKST=MO;WKST=SU` | accepted; last value wins |
| `FREQ=DAILY;INTERVAL=-1` | rejected: `interval must be greater than 0` |
| `FREQ=MONTHLY;BYSETPOS=0;BYMONTHDAY=1` | rejected: bysetpos range |
| inline `DTSTART=` conflicting with a DTSTART line | rejected: `DTSTART conflicts with shared DTSTART` |
| `freq=daily` (lowercase) | rejected: `unknown RRULE property: freq` |
| set with `RRULE:FREQ=DAILY;BYMONTH=13` | `NewRRule failed: <nil>` (#25) |

## R-1 The complete §3.3.10 prohibition list

Re-reading RFC 5545 §3.3.10 (with verified errata; none of the errata in scope changes these
rules) for every MUST/MUST NOT on the rule's own parts:

1. Each rule part MUST NOT occur more than once. → repeated part (#15 rows 1–2).
2. UNTIL and COUNT MUST NOT occur in the same recur. → #15 row 3.
3. INTERVAL is a positive integer; grammar `interval = 1*DIGIT`. → `INTERVAL=0` (#15 row 4).
4. BYWEEKNO MUST NOT be used when FREQ is not YEARLY. → #15 row 5.
5. BYYEARDAY MUST NOT be specified when FREQ is DAILY, WEEKLY or MONTHLY. → #15 row 6.
6. BYMONTHDAY MUST NOT be specified when FREQ is WEEKLY. → #15 row 7.
7. BYDAY MUST NOT be specified with a numeric value when FREQ is not MONTHLY or YEARLY. → row 8.
8. BYDAY MUST NOT be specified with a numeric value with FREQ=YEARLY when BYWEEKNO is present. → row 9.
9. BYSETPOS MUST only be used in conjunction with another BYxxx rule part. → row 10.
10. BYSECOND, BYMINUTE and BYHOUR MUST NOT be specified when DTSTART has a DATE value type.
    **Not adopted (withdrawn 2026-12-07 at analysis).** The same paragraph continues: "These rule
    parts MUST be ignored in RECUR value that violate the above requirement". The RFC prescribes
    the reader's behaviour, and it is to ignore the parts, not to reject the rule; rejecting would
    contradict the RFC. Ignoring them would change what such rules evaluate to (v1.10.0 honours
    them, e.g. 09:00 UTC), a silent evaluation change outside #15 and outside Kent's decisions for
    this mission. v1.10.0's behaviour is kept in both modes and recorded as a known limitation;
    whether to implement "ignore" is a separate decision.
11. COUNT: grammar `count = 1*DIGIT`, and §3.3.10 says "The DTSTART property value always counts
    as the first occurrence." → see R-4.
12. The UNTIL value type MUST match DTSTART's: already enforced since v1.9.0; unchanged.

13. **The value grammar of each part** (review 1, finding 1; FR-011). COUNT and INTERVAL are
    excluded from this check: their form and value are checked together by R-4, so each has one
    message. `v1.10.0` reads numbers with
    `strconv.Atoi`, so it accepts forms the RECUR grammar does not: `BYHOUR=+9`, `BYHOUR=009`,
    `BYMONTH=+1`, `BYDAY=0MO` (`ordwk` is 1 to 53), and an ordinal in WKST (`WKST=1MO`; WKST is a
    bare `weekday`). The grammar is: `count`/`interval` `1*DIGIT`; `seconds`, `minutes`, `hour`,
    `monthnum` `1*2DIGIT` unsigned; `ordmoday`, `ordwk` `[plus/minus] 1*2DIGIT`; `ordyrday` and
    BYSETPOS `[plus/minus] 1*3DIGIT`; `weekdaynum` `[[plus/minus] ordwk] weekday`. Leading zeros are
    permitted (`COUNT=01`, `BYMONTH=01`, `BYDAY=+01MO` are valid and stay accepted). BYEASTER is a
    non-RFC extension and keeps its current parsing.

**FREQ position.** §3.3.10 requires producers to put FREQ first for compatibility with older
applications, and also says rule parts are not ordered. That is a requirement on writers, not a
reason for a reader to reject; `COUNT=2;FREQ=DAILY` stays accepted, with a positive control
(review 1, finding 7).

**Value ranges in the options parser** (review 1, finding 2). `StrToROption` and
`StrToROptionInLocation` never call `NewRRule`, so `StrToROption("FREQ=YEARLY;BYMONTH=13")`
succeeds in v1.10.0. Under the default, the text parser now applies the RFC's value ranges, using
`NewRRule`'s message text. These are `NewRRule`'s ranges except one (review 2, finding 1): the RFC
allows `BYSECOND=60` (a leap second), which `NewRRule` rejects. The text parser follows the RFC,
so `StrToROption("FREQ=MINUTELY;BYSECOND=60")` keeps succeeding; building an RRule from it keeps
failing in `NewRRule`, an existing limitation recorded in `docs/limitations.md` and unchanged by
this mission. The lenient parser and `NewRRule` are unchanged.

## R-2 Shape of the lenient opt-out → a `Parser` value with a `Lenient` field

**Decision.** Add `type Parser struct { Lenient bool }` with four methods that mirror the six
existing parse functions: `ROption(rfcString string, loc *time.Location)`, `RRule(rfcString string)`,
`RRuleSet(s string)` and `RRuleSetFromLines(ss []string, defaultLoc *time.Location)`. The zero value
is the default (strict) parser, so `rrule.Parser{}.RRule(s)` behaves exactly like `StrToRRule(s)`.
The existing functions keep their signatures and become the strict default.

**Rationale.**
- It covers every text entry point (FR-006) with four methods instead of six new top-level
  functions, and keeps one place to add future parsing options.
- It follows standard-library precedent for the same need: `encoding/csv.Reader.LazyQuotes` (a
  boolean that relaxes RFC 4180 parsing) and `encoding/json.Decoder.DisallowUnknownFields`.
- The public roadmap's Priority 2 items "calendar-text interoperability" and "caller-provided TZID
  resolution" are parser options; a struct can take them later as fields without new functions.
  That is extensibility the roadmap already plans, not speculative machinery.
- It is a value with no hidden state: safe to copy and to use concurrently.

**Alternatives rejected.**
- *Variadic options on the existing functions* (`StrToRRule(s string, opts ...ParseOption)`):
  breaks source compatibility for any caller that stores the function in a typed variable
  (`var parse func(string) (*rrule.RRule, error) = rrule.StrToRRule`), violating C-001.
- *A `…Lenient` function family*: six new top-level functions, and a seventh family each time an
  option is added.
- *A package-level switch*: global mutable state, unsafe with concurrent callers and libraries.

## R-3 Error design → messages with the part, value and reason, wrapping one exported sentinel

**Decision.** Each new rejection returns an error whose message names the rule part with its value
as written, the part or frequency that makes it forbidden, and what is allowed instead, for
example: `BYMONTHDAY=5 cannot be used with FREQ=WEEKLY; choose another frequency, or use BYDAY to
pick weekdays (RFC 5545 section 3.3.10)`. These errors wrap the exported sentinel
`ErrNonConformingRule`.

**What the sentinel means** (review 1, finding 8). `ErrNonConformingRule` marks exactly the checks
this release adds, which are the checks `Parser{Lenient: true}` skips. Errors v1.10.0 already
raised keep their text and do not match it. The sentinel identifies the kind of fault reported,
the first one found; it promises nothing about whether `Parser{Lenient: true}` accepts the same
text (review 2, finding 2; review 3, finding 1). Two examples: in a set, a later invalid RDATE
still fails leniently; and `FREQ=MINUTELY;BYSECOND=60;COUNT=0` reports COUNT under the default,
while lenient `RRule` then fails in `NewRRule`, which limits seconds to 59. Callers that fall
back must handle a lenient error, as the quickstart shows. The R-1 range validation in the options
parser keeps `NewRRule`'s existing text and does not match the sentinel (analysis F5): a stored
text such as `FREQ=YEARLY;BYMONTH=13` that an application loaded with `StrToROption` in v1.10.0
fails under the default without the sentinel, and still loads with `Parser{Lenient: true}`. Such
a rule could never be built into an RRule, so the docs tell callers of the options functions to
fall back on any error if they must load every stored text. Wrapping the sentinel there instead
would report the sentinel for text the lenient RRule path also rejects.

**Alternatives rejected.** Plain errors only (forces callers to match strings); an exported
`ConformanceError` struct (more surface than any known use needs; can be added later without
breaking the sentinel).

## R-4 COUNT=0 and negative COUNT → rejected under the default

**Decision.** Under default parsing, COUNT must be written as digits only and be at least 1;
`COUNT=0`, `COUNT=00`, `COUNT=-1` and `COUNT=+3` are rejected, and `COUNT=01` is accepted. INTERVAL
likewise must be digits and at least 1: `INTERVAL=0` and `INTERVAL=+2` are rejected with the new
message; `INTERVAL=-1` keeps its existing error (`interval must be greater than 0`), because the
range validation runs first (R-6). Lenient parsing keeps v1.10.0's handling.

**Rationale.** `count = 1*DIGIT` excludes signs, and §3.3.10 says DTSTART "always counts as the
first occurrence", so a recurrence bounded at zero occurrences contradicts the RFC. Evaluating
COUNT=0 as zero instances (FR-009's other option) would invent semantics the RFC rules out;
rejecting it tells the developer immediately. Both satisfy FR-009 ("never silently unbounded");
rejection is the one the RFC supports.

## R-5 The options path (`NewRRule`) is unchanged

**Decision.** No new check in `NewRRule` or `ROption`. Forbidden combinations built in code keep
v1.10.0 behaviour; `docs/limitations.md` says so.

**Rationale.** C-004: in a struct, zero means "not set", so `Interval: 0` and `Count: 0` cannot be
told from forbidden input, and rejecting BY-part combinations there would change behaviour for
callers outside this mission's scope (#15 is about parsing text). Validating code-built options is
a separate decision for a later mission, recorded here as a known limit.

## R-6 Where the checks run, and their order

**Decision.** In the shared text parser (`strToROption`), which every entry point already uses,
including RRULE lines in sets. Order:

1. The scan, as today: unknown parts, empty values and unparsable values fail immediately with
   their existing messages. Repeated parts are recorded, not yet reported; the last value is kept,
   as in v1.10.0.
2. Existing post-scan checks, unchanged: FREQ present; UNTIL parsed and its form matched to DTSTART.
3. Default only: the range validation `NewRRule` performs, with its existing messages.
4. Default only, each wrapping `ErrNonConformingRule`, in this order: repeated part; value grammar
   (R-1 item 13, parts in the order written); COUNT and INTERVAL values; COUNT with UNTIL; the
   FREQ/BY combinations in §3.3.10 order; BYSETPOS without another BY part.

The first failure is returned.

**Rationale.** One implementation serves FR-006 by construction. Running the checks v1.10.0's
parser already makes before any new one means a text that fails one of those is reported with its
existing error, not the sentinel. A fixed order gives deterministic
messages for rules with several faults, and the ordering is tested with empty values, malformed
numbers, repeated parts and range errors together.

**EXRULE.** The set parser validates EXRULE's DTSTART/UNTIL by building a synthetic
`FREQ=DAILY` rule. That path always parses leniently, so EXRULE behaviour is unchanged (C-005).

## R-7 Rule sets report the failing line and wrap the cause (#25)

**Decision.** A failure in an RRULE line returns `invalid RRULE line "RRULE:…": <cause>` with
`%w`, so `errors.Unwrap` gives the cause and `errors.Is(err, ErrNonConformingRule)` still works
through it. The existing `StrToROption failed:` / `NewRRule failed:` prefixes are replaced by this
one form for RRULE lines, **in both modes**: #25 is a defect in the message, not a conformance
check, so lenient parsing gets the fix too. This is the one place lenient output differs from
v1.10.0, and it differs only in error text for input both versions reject; the golden comparison
classifies these rows explicitly (R-8).

**Rationale.** Including the line identifies which rule failed (FR-008). `%w` is available since
Go 1.13, within the Go 1.16 minimum.

## R-8 Verification strategy

- **Red first:** every default-rejection and #25 test fails on v1.10.0 before the change.
- **Lenient equality:** a table test records v1.10.0's measured occurrences and `String()` for
  every forbidden form and checks the lenient parser reproduces them.
- **Golden comparison** (NFR-001): a new comparator in `docs/repro/09-parser-conformance/` runs the
  existing golden driver against v1.10.0 and against the change, plus a lenient variant of the
  driver against the change, over the existing 997-row corpora and a new conformance corpus
  (review 1, findings 3 and 4). Rules:
  - a row accepted by v1.10.0 and not marked `expect_reject` must be byte-identical in both modes
    (string, occurrences, exhaustion);
  - a row marked `expect_reject` must be byte-identical in lenient mode and, under the default,
    must fail with `errors.Is(err, ErrNonConformingRule)` true and a message containing the
    expected part and value, checked as two separate fields;
  - a row rejected by v1.10.0 must still be rejected in both modes; its error text must be
    identical unless the row is an RRULE-line failure in a set, where it must equal
    `invalid RRULE line "<line>": ` followed by the row's `expected_cause`, a cause written into
    the corpus by hand from the effective shared DTSTART and location (review 2, finding 3), not
    taken from any candidate output;
  - inherited corpora are never edited; an existing row that is a forbidden form is marked
    `expect_reject` in an overlay file in `docs/repro/09-parser-conformance/`;
  - every `expect_reject` row must be accepted by v1.10.0, so an unchanged parser cannot pass; the
    candidate drivers record `errors.Is(err, ErrNonConformingRule)` as a separate field, checked
    apart from the message (review 2, finding 6);
  - any other difference fails.
  - *Clarification (2026-12-07, from WP02 verification):* R-3 names two inputs v1.10.0 already
    rejected whose error legitimately changes under the default, because a new check now fires
    first: a COUNT fault before NewRRule's BYSECOND=60 error, and a forbidden RRULE line before a
    later invalid RDATE. The golden corpus leaves them out, since the rule above would fail them;
    `TestMixedFaults` in `parser_test.go` pins both, in both modes.
  Accepted rows are compared beyond the driver's first 16 values: the conformance corpus records
  up to 400 occurrences or exhaustion, so a COUNT regression late in a series is caught. Set rows
  without a DTSTART are parsed as written, so the no-DTSTART branch stays covered, and the parse
  result is recorded first; only then is evaluation anchored with `Set.DTStart` to a fixed time
  (never `time.Now()`) (review 2, finding 5). The corpus covers floating, DATE and UTC UNTIL in such
  fragments, and every DTSTART path: shared DTSTART before and after the RRULE, matching and
  conflicting inline DTSTART, repeated inline DTSTART, bare and `VALUE=DATE` starts, fragments
  without DTSTART, overwritten RRULE lines and EXRULE time-part validation. Doctored outputs prove
  the comparator detects each kind of difference, including a changed wrapped cause (corrupted
  identically in both candidate outputs), a cleared sentinel flag and a changed exhaustion flag.
- **Fuzzing** (NFR-002): `FuzzParseConformance` builds rule text from rule-part tokens and checks,
  against an independent predicate written in the test, that a rule the default parser accepts
  conforms, that every sentinel rejection is a non-conforming rule, that the lenient parser never
  returns the sentinel, and that when both parse they give the same rule.
- **Benchmarks** (NFR-003): a new `BenchmarkParse` over representative rules and a set, run on
  both trees, interleaved.

## R-9 Known workflow-tool issues

Open spec-kitty issues on the surfaces this mission uses: spec-kitty/spec-kitty#7909 (mission
creation switches to a `kitty/mission-*` branch; seen again at create, and planning proceeds on
that branch, which consolidates into `fix/parser-conformance`), spec-kitty/spec-kitty#6851 (the
pre-review gate inspects nothing for a single-branch code WP; expected at review, so the mission
runs its own gates) and spec-kitty/spec-kitty#7907 (absolute paths in review records; expected).

## Acceptance evidence outside the matrix (2026-12-07)

The acceptance matrix covers FR-001 to FR-010 only: its scaffold has no NFR or SC rows, and
FR-011 and FR-012, added after task finalization, cannot be recorded in it (`Unknown criterion`).
Their evidence is recorded here instead; the matrix is incomplete for them.

- **FR-011** (value grammar), pass: catalogue check 0 rows in `str_conformance_test.go`
  (`TestDefaultParsingRejectsForbiddenForms`: signs, widths, zero ordinals, WKST), 18 check-0 rows in
  the golden corpus, and `FuzzParseConformance`'s independent grammar predicate.
- **FR-012** (options ranges), pass: `parser_test.go` `TestOptionsParsingChecksRanges` (BYMONTH=13,
  BYHOUR=24, BYMONTHDAY=0, BYDAY=54MO, INTERVAL=-1, BYSECOND -1 and 61 with v1.10.0's text;
  BYSECOND=60 accepted), and the golden row `options-bysecond-60` (options-only action).
- **NFR-001**, pass: golden comparator, 1159 rows, 0 failures, 7 of 7 sensitivity doctorings
  detected (`evidence/wp02/comparator-after-review.txt`).
- **NFR-002**, pass: FuzzParseConformance 60 s, 0 failures (`evidence/wp02/fuzz-60s.txt`,
  `evidence/wp01-cycle2/fuzz.txt`); race detector clean (`evidence/wp01-cycle2/gates.txt`).
- **NFR-003**, pass: interleaved medians against v1.10.0, default path -3.4% to +9.3%, fewer
  allocations in every case (`evidence/wp01-cycle2/bench-summary.txt`); the first measurement failed
  and led to WP01 cycle 2.
- **SC-001**, pass: all ten #15 forms and COUNT=0 in the catalogue with exact messages.
- **SC-002**, pass: `TestLenientParsingEqualsV110`; comparator lenient variant.
- **SC-003**, pass: comparator, 0 unexplained differences under default, 0 under lenient.
- **SC-004**, pass: `TestSetRRuleLineErrorNamesLineAndWrapsCause`, `TestSetLineErrorsInLenientMode`,
  and the 39 set-line cause rows in the golden corpora.
