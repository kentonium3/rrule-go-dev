# 21: RDATE values of type PERIOD, and RDATE/EXDATE times in a DST gap or fold

**Public issues:** kentonium3/rrule-go#56 (PERIOD, planned in #34) and kentonium3/rrule-go#58 (gap and fold resolution). Both are in milestone 1.14.0. Kent scheduled #56 on 2026-12-18 (D45) and added #58 as the first work package (D48).

**Mission:** `kitty-specs/rdate-period-01MA556B/`. The spec, plan, research and data model there are authoritative. This brief is the entry point.

## Summary

- **#58:** RDATE, EXDATE and `StrToDates` date-times read in a zone resolve with `time.ParseInLocation`, unlike DTSTART.
  - **Gap:** a time inside a spring-forward gap lands an hour early.
  - **Fold:** a repeated time can resolve to its second occurrence, as in Berlin and Lord Howe.

  RFC 5545 §3.3.5 requires the offset before the gap, and the first occurrence in a fold. The fix resolves these values the way DTSTART does. DATE values keep their current path.
- **#56:** rule-set text accepts `RDATE;VALUE=PERIOD` (an explicit end or a duration). Each period's start is an occurrence. `Set.String()` writes periods back with their start and end instants preserved. Invalid periods are rejected in both modes. No exported API is added.

## Conditions and likelihood

- **#58:** needs a zoned or floating RDATE or EXDATE at a local time in a gap or fold: about one hour, on one or two days a year. The likely case is an EXDATE cancelling the DST-day instance of an early-morning series, which today fails to remove it.
- **#56:** any calendar text with a PERIOD RDATE loses the whole set today.

## Acceptance

See the spec's FR-001 to FR-009, NFR-001 to NFR-003 and SC-001 to SC-003. The golden baseline is v1.13.0. The allowed differences are listed in research R-8a.

## Review record

Codex reviewed the plan five times on 2026-12-18 and gave GO in round 5. The implementer is Claude Opus 5.5. Codex reviews each work package before merge.
