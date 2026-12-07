<!-- T009 evidence. Date 2026-12-07. Baseline: `git archive 21cc96e` (library files byte-identical to public v1.9.0). Candidate: library at a45c01f; comparator revised after WP01 review cycles 1 to 4. go1.25.14. Command: `go run ./docs/repro/08-dst-gap/main.go -baseline-tree <export> -work <scratch>`; exit status 0. -->

Acceptance (plan, Golden comparison, strengthened after review cycle 2): `String()`, error and exhaustion are
byte-equal in all 997 rows. 931 rows are identical, including every row with no spring-forward gap in its span
and every corpus-gap control. Each of the 66 changed rows is exactly the independent reference oracle's
expansion of its fixture ("oracle:" lines below), and each differing occurrence carries an explanatory label:
(a) a gap instance now included, (b) a COUNT, sample-window, EXDATE or BYSETPOS consequence of (a) in the same
row; (c) none occurred. All eleven sensitivity checks are detected. The `expect_change` marks in `corpus-gap.json`
were set by hand before each run.

# Golden comparison: Erratum 4271 against v1.9.0

- `docs/repro/05-07-backlog/golden/corpus-dst.json`: 811 fixtures
- `docs/repro/05-07-backlog/golden/corpus-forms.json`: 158 fixtures
- `docs/repro/08-dst-gap/corpus-gap.json`: 28 fixtures

rows=997 identical=931 changed-and-explained=66 failed=0

```text
CHANGED matrix-America_New_York-gap-YEARLY--3  `DTSTART;TZID=America/New_York:20230309T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=3;BYMONTHDAY=12`
    + 2023-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2023-03-12 02:15:00; gap 2023-03-12 02:00 to 2023-03-12 03:00
    + 2028-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2028-03-12 02:15:00; gap 2028-03-12 02:00 to 2028-03-12 03:00
    + 2034-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2034-03-12 02:15:00; gap 2034-03-12 02:00 to 2034-03-12 03:00
    - 2039-03-12T07:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    - 2040-03-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    - 2041-03-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-YEARLY--2  `DTSTART;TZID=America/New_York:20230310T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=3;BYMONTHDAY=12`
    + 2023-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2023-03-12 02:15:00; gap 2023-03-12 02:00 to 2023-03-12 03:00
    + 2028-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2028-03-12 02:15:00; gap 2028-03-12 02:00 to 2028-03-12 03:00
    + 2034-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2034-03-12 02:15:00; gap 2034-03-12 02:00 to 2034-03-12 03:00
    - 2039-03-12T07:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    - 2040-03-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    - 2041-03-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-YEARLY--1  `DTSTART;TZID=America/New_York:20230311T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=3;BYMONTHDAY=12`
    + 2023-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2023-03-12 02:15:00; gap 2023-03-12 02:00 to 2023-03-12 03:00
    + 2028-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2028-03-12 02:15:00; gap 2028-03-12 02:00 to 2028-03-12 03:00
    + 2034-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2034-03-12 02:15:00; gap 2034-03-12 02:00 to 2034-03-12 03:00
    - 2039-03-12T07:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    - 2040-03-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    - 2041-03-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-YEARLY-+1  `DTSTART;TZID=America/New_York:20230313T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=3;BYMONTHDAY=12`
    + 2028-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2028-03-12 02:15:00; gap 2028-03-12 02:00 to 2028-03-12 03:00
    + 2034-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2034-03-12 02:15:00; gap 2034-03-12 02:00 to 2034-03-12 03:00
    - 2040-03-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    - 2041-03-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-YEARLY-+2  `DTSTART;TZID=America/New_York:20230314T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=3;BYMONTHDAY=12`
    + 2028-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2028-03-12 02:15:00; gap 2028-03-12 02:00 to 2028-03-12 03:00
    + 2034-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2034-03-12 02:15:00; gap 2034-03-12 02:00 to 2034-03-12 03:00
    - 2040-03-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    - 2041-03-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-YEARLY-+3  `DTSTART;TZID=America/New_York:20230315T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=3;BYMONTHDAY=12`
    + 2028-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2028-03-12 02:15:00; gap 2028-03-12 02:00 to 2028-03-12 03:00
    + 2034-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2034-03-12 02:15:00; gap 2034-03-12 02:00 to 2034-03-12 03:00
    - 2040-03-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    - 2041-03-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-MONTHLY--3  `DTSTART;TZID=America/New_York:20230309T021500 RRULE:FREQ=MONTHLY;COUNT=16;BYMONTHDAY=12`
    + 2023-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2023-03-12 02:15:00; gap 2023-03-12 02:00 to 2023-03-12 03:00
    - 2024-07-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-MONTHLY--2  `DTSTART;TZID=America/New_York:20230310T021500 RRULE:FREQ=MONTHLY;COUNT=16;BYMONTHDAY=12`
    + 2023-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2023-03-12 02:15:00; gap 2023-03-12 02:00 to 2023-03-12 03:00
    - 2024-07-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-MONTHLY--1  `DTSTART;TZID=America/New_York:20230311T021500 RRULE:FREQ=MONTHLY;COUNT=16;BYMONTHDAY=12`
    + 2023-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2023-03-12 02:15:00; gap 2023-03-12 02:00 to 2023-03-12 03:00
    - 2024-07-12T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-WEEKLY--3  `DTSTART;TZID=America/New_York:20230309T021500 RRULE:FREQ=WEEKLY;COUNT=16;BYDAY=SU`
    + 2023-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2023-03-12 02:15:00; gap 2023-03-12 02:00 to 2023-03-12 03:00
    - 2023-07-02T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-WEEKLY--2  `DTSTART;TZID=America/New_York:20230310T021500 RRULE:FREQ=WEEKLY;COUNT=16;BYDAY=SU`
    + 2023-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2023-03-12 02:15:00; gap 2023-03-12 02:00 to 2023-03-12 03:00
    - 2023-07-02T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-WEEKLY--1  `DTSTART;TZID=America/New_York:20230311T021500 RRULE:FREQ=WEEKLY;COUNT=16;BYDAY=SU`
    + 2023-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2023-03-12 02:15:00; gap 2023-03-12 02:00 to 2023-03-12 03:00
    - 2023-07-02T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-DAILY--3  `DTSTART;TZID=America/New_York:20230309T021500 RRULE:FREQ=DAILY;COUNT=16`
    + 2023-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2023-03-12 02:15:00; gap 2023-03-12 02:00 to 2023-03-12 03:00
    - 2023-03-25T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-DAILY--2  `DTSTART;TZID=America/New_York:20230310T021500 RRULE:FREQ=DAILY;COUNT=16`
    + 2023-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2023-03-12 02:15:00; gap 2023-03-12 02:00 to 2023-03-12 03:00
    - 2023-03-26T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-America_New_York-gap-DAILY--1  `DTSTART;TZID=America/New_York:20230311T021500 RRULE:FREQ=DAILY;COUNT=16`
    + 2023-03-12T07:15:00Z (a) gap instance now included: nonexistent local 2023-03-12 02:15:00; gap 2023-03-12 02:00 to 2023-03-12 03:00
    - 2023-03-27T06:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-YEARLY--3  `DTSTART;TZID=Australia/Sydney:20220929T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=10;BYMONTHDAY=2`
    + 2022-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2022-10-02 02:15:00; gap 2022-10-02 02:00 to 2022-10-02 03:00
    + 2033-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2033-10-02 02:15:00; gap 2033-10-02 02:00 to 2033-10-02 03:00
    - 2038-10-01T16:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    - 2040-10-01T16:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-YEARLY--2  `DTSTART;TZID=Australia/Sydney:20220930T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=10;BYMONTHDAY=2`
    + 2022-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2022-10-02 02:15:00; gap 2022-10-02 02:00 to 2022-10-02 03:00
    + 2033-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2033-10-02 02:15:00; gap 2033-10-02 02:00 to 2033-10-02 03:00
    - 2038-10-01T16:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    - 2040-10-01T16:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-YEARLY--1  `DTSTART;TZID=Australia/Sydney:20221001T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=10;BYMONTHDAY=2`
    + 2022-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2022-10-02 02:15:00; gap 2022-10-02 02:00 to 2022-10-02 03:00
    + 2033-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2033-10-02 02:15:00; gap 2033-10-02 02:00 to 2033-10-02 03:00
    - 2038-10-01T16:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    - 2040-10-01T16:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-YEARLY-+1  `DTSTART;TZID=Australia/Sydney:20221003T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=10;BYMONTHDAY=2`
    + 2033-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2033-10-02 02:15:00; gap 2033-10-02 02:00 to 2033-10-02 03:00
    - 2040-10-01T16:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-YEARLY-+2  `DTSTART;TZID=Australia/Sydney:20221004T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=10;BYMONTHDAY=2`
    + 2033-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2033-10-02 02:15:00; gap 2033-10-02 02:00 to 2033-10-02 03:00
    - 2040-10-01T16:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-YEARLY-+3  `DTSTART;TZID=Australia/Sydney:20221005T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=10;BYMONTHDAY=2`
    + 2033-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2033-10-02 02:15:00; gap 2033-10-02 02:00 to 2033-10-02 03:00
    - 2040-10-01T16:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-MONTHLY--3  `DTSTART;TZID=Australia/Sydney:20220929T021500 RRULE:FREQ=MONTHLY;COUNT=16;BYMONTHDAY=2`
    + 2022-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2022-10-02 02:15:00; gap 2022-10-02 02:00 to 2022-10-02 03:00
    - 2024-02-01T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-MONTHLY--2  `DTSTART;TZID=Australia/Sydney:20220930T021500 RRULE:FREQ=MONTHLY;COUNT=16;BYMONTHDAY=2`
    + 2022-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2022-10-02 02:15:00; gap 2022-10-02 02:00 to 2022-10-02 03:00
    - 2024-02-01T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-MONTHLY--1  `DTSTART;TZID=Australia/Sydney:20221001T021500 RRULE:FREQ=MONTHLY;COUNT=16;BYMONTHDAY=2`
    + 2022-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2022-10-02 02:15:00; gap 2022-10-02 02:00 to 2022-10-02 03:00
    - 2024-02-01T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-WEEKLY--3  `DTSTART;TZID=Australia/Sydney:20220929T021500 RRULE:FREQ=WEEKLY;COUNT=16;BYDAY=SU`
    + 2022-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2022-10-02 02:15:00; gap 2022-10-02 02:00 to 2022-10-02 03:00
    - 2023-01-21T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-WEEKLY--2  `DTSTART;TZID=Australia/Sydney:20220930T021500 RRULE:FREQ=WEEKLY;COUNT=16;BYDAY=SU`
    + 2022-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2022-10-02 02:15:00; gap 2022-10-02 02:00 to 2022-10-02 03:00
    - 2023-01-21T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-WEEKLY--1  `DTSTART;TZID=Australia/Sydney:20221001T021500 RRULE:FREQ=WEEKLY;COUNT=16;BYDAY=SU`
    + 2022-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2022-10-02 02:15:00; gap 2022-10-02 02:00 to 2022-10-02 03:00
    - 2023-01-21T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-DAILY--3  `DTSTART;TZID=Australia/Sydney:20220929T021500 RRULE:FREQ=DAILY;COUNT=16`
    + 2022-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2022-10-02 02:15:00; gap 2022-10-02 02:00 to 2022-10-02 03:00
    - 2022-10-14T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-DAILY--2  `DTSTART;TZID=Australia/Sydney:20220930T021500 RRULE:FREQ=DAILY;COUNT=16`
    + 2022-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2022-10-02 02:15:00; gap 2022-10-02 02:00 to 2022-10-02 03:00
    - 2022-10-15T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Sydney-gap-DAILY--1  `DTSTART;TZID=Australia/Sydney:20221001T021500 RRULE:FREQ=DAILY;COUNT=16`
    + 2022-10-01T16:15:00Z (a) gap instance now included: nonexistent local 2022-10-02 02:15:00; gap 2022-10-02 02:00 to 2022-10-02 03:00
    - 2022-10-16T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-YEARLY--3  `DTSTART;TZID=Australia/Lord_Howe:20230928T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=10;BYMONTHDAY=1`
    + 2023-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2023-10-01 02:15:00; gap 2023-10-01 02:00 to 2023-10-01 02:30
    + 2028-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2028-10-01 02:15:00; gap 2028-10-01 02:00 to 2028-10-01 02:30
    + 2034-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2034-10-01 02:15:00; gap 2034-10-01 02:00 to 2034-10-01 02:30
    - 2039-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    - 2040-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    - 2041-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-YEARLY--2  `DTSTART;TZID=Australia/Lord_Howe:20230929T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=10;BYMONTHDAY=1`
    + 2023-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2023-10-01 02:15:00; gap 2023-10-01 02:00 to 2023-10-01 02:30
    + 2028-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2028-10-01 02:15:00; gap 2028-10-01 02:00 to 2028-10-01 02:30
    + 2034-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2034-10-01 02:15:00; gap 2034-10-01 02:00 to 2034-10-01 02:30
    - 2039-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    - 2040-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    - 2041-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-YEARLY--1  `DTSTART;TZID=Australia/Lord_Howe:20230930T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=10;BYMONTHDAY=1`
    + 2023-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2023-10-01 02:15:00; gap 2023-10-01 02:00 to 2023-10-01 02:30
    + 2028-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2028-10-01 02:15:00; gap 2028-10-01 02:00 to 2028-10-01 02:30
    + 2034-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2034-10-01 02:15:00; gap 2034-10-01 02:00 to 2034-10-01 02:30
    - 2039-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    - 2040-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    - 2041-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (3 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-YEARLY-+1  `DTSTART;TZID=Australia/Lord_Howe:20231002T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=10;BYMONTHDAY=1`
    + 2028-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2028-10-01 02:15:00; gap 2028-10-01 02:00 to 2028-10-01 02:30
    + 2034-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2034-10-01 02:15:00; gap 2034-10-01 02:00 to 2034-10-01 02:30
    - 2040-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    - 2041-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-YEARLY-+2  `DTSTART;TZID=Australia/Lord_Howe:20231003T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=10;BYMONTHDAY=1`
    + 2028-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2028-10-01 02:15:00; gap 2028-10-01 02:00 to 2028-10-01 02:30
    + 2034-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2034-10-01 02:15:00; gap 2034-10-01 02:00 to 2034-10-01 02:30
    - 2040-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    - 2041-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-YEARLY-+3  `DTSTART;TZID=Australia/Lord_Howe:20231004T021500 RRULE:FREQ=YEARLY;COUNT=16;BYMONTH=10;BYMONTHDAY=1`
    + 2028-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2028-10-01 02:15:00; gap 2028-10-01 02:00 to 2028-10-01 02:30
    + 2034-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2034-10-01 02:15:00; gap 2034-10-01 02:00 to 2034-10-01 02:30
    - 2040-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    - 2041-09-30T15:45:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-MONTHLY--3  `DTSTART;TZID=Australia/Lord_Howe:20230928T021500 RRULE:FREQ=MONTHLY;COUNT=16;BYMONTHDAY=1`
    + 2023-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2023-10-01 02:15:00; gap 2023-10-01 02:00 to 2023-10-01 02:30
    - 2025-01-31T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-MONTHLY--2  `DTSTART;TZID=Australia/Lord_Howe:20230929T021500 RRULE:FREQ=MONTHLY;COUNT=16;BYMONTHDAY=1`
    + 2023-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2023-10-01 02:15:00; gap 2023-10-01 02:00 to 2023-10-01 02:30
    - 2025-01-31T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-MONTHLY--1  `DTSTART;TZID=Australia/Lord_Howe:20230930T021500 RRULE:FREQ=MONTHLY;COUNT=16;BYMONTHDAY=1`
    + 2023-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2023-10-01 02:15:00; gap 2023-10-01 02:00 to 2023-10-01 02:30
    - 2025-01-31T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-WEEKLY--3  `DTSTART;TZID=Australia/Lord_Howe:20230928T021500 RRULE:FREQ=WEEKLY;COUNT=16;BYDAY=SU`
    + 2023-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2023-10-01 02:15:00; gap 2023-10-01 02:00 to 2023-10-01 02:30
    - 2024-01-20T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-WEEKLY--2  `DTSTART;TZID=Australia/Lord_Howe:20230929T021500 RRULE:FREQ=WEEKLY;COUNT=16;BYDAY=SU`
    + 2023-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2023-10-01 02:15:00; gap 2023-10-01 02:00 to 2023-10-01 02:30
    - 2024-01-20T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-WEEKLY--1  `DTSTART;TZID=Australia/Lord_Howe:20230930T021500 RRULE:FREQ=WEEKLY;COUNT=16;BYDAY=SU`
    + 2023-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2023-10-01 02:15:00; gap 2023-10-01 02:00 to 2023-10-01 02:30
    - 2024-01-20T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-DAILY--3  `DTSTART;TZID=Australia/Lord_Howe:20230928T021500 RRULE:FREQ=DAILY;COUNT=16`
    + 2023-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2023-10-01 02:15:00; gap 2023-10-01 02:00 to 2023-10-01 02:30
    - 2023-10-13T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-DAILY--2  `DTSTART;TZID=Australia/Lord_Howe:20230929T021500 RRULE:FREQ=DAILY;COUNT=16`
    + 2023-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2023-10-01 02:15:00; gap 2023-10-01 02:00 to 2023-10-01 02:30
    - 2023-10-14T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED matrix-Australia_Lord_Howe-gap-DAILY--1  `DTSTART;TZID=Australia/Lord_Howe:20230930T021500 RRULE:FREQ=DAILY;COUNT=16`
    + 2023-09-30T15:45:00Z (a) gap instance now included: nonexistent local 2023-10-01 02:15:00; gap 2023-10-01 02:00 to 2023-10-01 02:30
    - 2023-10-15T15:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED anchor-rank-apia-filter-control  `DTSTART;TZID=Pacific/Apia:20111230T090000 RRULE:FREQ=MONTHLY;COUNT=3;BYSETPOS=1,2;BYMONTHDAY=30;BYHOUR=9,10`
    + 2011-12-30T20:00:00Z (a) gap instance now included: nonexistent local 2011-12-30 10:00:00; gap 2011-12-30 00:00 to 2011-12-31 00:00
    - 2012-01-29T20:00:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-ny-daily-0230-until  `DTSTART;TZID=America/New_York:20270301T023000 RRULE:FREQ=DAILY;UNTIL=20270314T120000Z`
    + 2027-03-14T07:30:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:30:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-ny-daily-0230-count  `DTSTART;TZID=America/New_York:20270310T023000 RRULE:FREQ=DAILY;COUNT=10`
    + 2027-03-14T07:30:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:30:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    - 2027-03-20T06:30:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-ny-weekly-su-0215  `DTSTART;TZID=America/New_York:20270228T021500 RRULE:FREQ=WEEKLY;COUNT=6;BYDAY=SU;BYHOUR=2;BYMINUTE=15`
    + 2027-03-14T07:15:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:15:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    - 2027-04-11T06:15:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-ny-monthly-2su-0230  `DTSTART;TZID=America/New_York:20270110T023000 RRULE:FREQ=MONTHLY;COUNT=6;BYDAY=+2SU;BYHOUR=2;BYMINUTE=30`
    + 2027-03-14T07:30:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:30:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    - 2027-07-11T06:30:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-ny-yearly-bysetpos  `DTSTART;TZID=America/New_York:20260101T023000 RRULE:FREQ=YEARLY;COUNT=4;BYSETPOS=2;BYMONTH=3;BYMONTHDAY=13,14,15;BYHOUR=2;BYMINUTE=30`
    + 2027-03-14T07:30:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:30:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    - 2027-03-15T06:30:00Z (b) BYSETPOS consequence: a gap instance in its period now takes a position
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-ny-minutely-7  `DTSTART;TZID=America/New_York:20270314T015500 RRULE:FREQ=MINUTELY;INTERVAL=7;COUNT=16`
    + 2027-03-14T07:02:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:02:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    + 2027-03-14T07:09:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:09:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    + 2027-03-14T07:16:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:16:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    + 2027-03-14T07:23:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:23:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    + 2027-03-14T07:30:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:30:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    + 2027-03-14T07:37:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:37:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    + 2027-03-14T07:44:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:44:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    + 2027-03-14T07:51:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:51:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    - 2027-03-14T07:54:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (8 added, 0 removed by EXDATE)
    - 2027-03-14T08:01:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (8 added, 0 removed by EXDATE)
    - 2027-03-14T08:08:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (8 added, 0 removed by EXDATE)
    - 2027-03-14T08:15:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (8 added, 0 removed by EXDATE)
    - 2027-03-14T08:22:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (8 added, 0 removed by EXDATE)
    - 2027-03-14T08:29:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (8 added, 0 removed by EXDATE)
    - 2027-03-14T08:36:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (8 added, 0 removed by EXDATE)
    - 2027-03-14T08:43:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (8 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-syd-daily-0230  `DTSTART;TZID=Australia/Sydney:20271001T023000 RRULE:FREQ=DAILY;COUNT=5`
    + 2027-10-02T16:30:00Z (a) gap instance now included: nonexistent local 2027-10-03 02:30:00; gap 2027-10-03 02:00 to 2027-10-03 03:00
    - 2027-10-05T15:30:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-syd-monthly-3rd  `DTSTART;TZID=Australia/Sydney:20270803T020000 RRULE:FREQ=MONTHLY;COUNT=6;BYMONTHDAY=3;BYHOUR=2;BYMINUTE=0,30`
    + 2027-10-02T16:00:00Z (a) gap instance now included: nonexistent local 2027-10-03 02:00:00; gap 2027-10-03 02:00 to 2027-10-03 03:00
    + 2027-10-02T16:30:00Z (a) gap instance now included: nonexistent local 2027-10-03 02:30:00; gap 2027-10-03 02:00 to 2027-10-03 03:00
    - 2027-11-02T15:00:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    - 2027-11-02T15:30:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-lh-daily-0215  `DTSTART;TZID=Australia/Lord_Howe:20271001T021500 RRULE:FREQ=DAILY;COUNT=5`
    + 2027-10-02T15:45:00Z (a) gap instance now included: nonexistent local 2027-10-03 02:15:00; gap 2027-10-03 02:00 to 2027-10-03 02:30
    - 2027-10-05T15:15:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-lh-minutely-20  `DTSTART;TZID=Australia/Lord_Howe:20271003T012000 RRULE:FREQ=MINUTELY;INTERVAL=20;COUNT=10`
    + 2027-10-02T15:30:00Z (a) gap instance now included: nonexistent local 2027-10-03 02:00:00; gap 2027-10-03 02:00 to 2027-10-03 02:30
    + 2027-10-02T15:50:00Z (a) gap instance now included: nonexistent local 2027-10-03 02:20:00; gap 2027-10-03 02:00 to 2027-10-03 02:30
    - 2027-10-02T17:40:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    - 2027-10-02T18:00:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (2 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-scl-daily-0030  `DTSTART;TZID=America/Santiago:20270901T003000 RRULE:FREQ=DAILY;COUNT=8`
    + 2027-09-05T04:30:00Z (a) gap instance now included: nonexistent local 2027-09-05 00:30:00; gap 2027-09-05 00:00 to 2027-09-05 01:00
    - 2027-09-09T03:30:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-scl-weekly-su-0000  `DTSTART;TZID=America/Santiago:20270822T000000 RRULE:FREQ=WEEKLY;COUNT=4;BYDAY=SU`
    + 2027-09-05T04:00:00Z (a) gap instance now included: nonexistent local 2027-09-05 00:00:00; gap 2027-09-05 00:00 to 2027-09-05 01:00
    - 2027-09-19T03:00:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-bei-daily-0000  `DTSTART;TZID=Asia/Beirut:20270325T000000 RRULE:FREQ=DAILY;COUNT=6`
    + 2027-03-27T22:00:00Z (a) gap instance now included: nonexistent local 2027-03-28 00:00:00; gap 2027-03-28 00:00 to 2027-03-28 01:00
    - 2027-03-30T21:00:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-bei-yearly-lastsu  `DTSTART;TZID=Asia/Beirut:20250330T003000 RRULE:FREQ=YEARLY;COUNT=3;BYMONTH=3;BYDAY=-1SU`
    + 2026-03-28T22:30:00Z (a) gap instance now included: nonexistent local 2026-03-29 00:30:00; gap 2026-03-29 00:00 to 2026-03-29 01:00
    + 2027-03-27T22:30:00Z (a) gap instance now included: nonexistent local 2027-03-28 00:30:00; gap 2027-03-28 00:00 to 2027-03-28 01:00
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-apia-hourly-5  `DTSTART;TZID=Pacific/Apia:20111229T120000 RRULE:FREQ=HOURLY;INTERVAL=5;COUNT=16`
    + 2011-12-30T13:00:00Z (a) gap instance now included: nonexistent local 2011-12-30 03:00:00; gap 2011-12-30 00:00 to 2011-12-31 00:00
    + 2011-12-30T18:00:00Z (a) gap instance now included: nonexistent local 2011-12-30 08:00:00; gap 2011-12-30 00:00 to 2011-12-31 00:00
    + 2011-12-30T23:00:00Z (a) gap instance now included: nonexistent local 2011-12-30 13:00:00; gap 2011-12-30 00:00 to 2011-12-31 00:00
    + 2011-12-31T04:00:00Z (a) gap instance now included: nonexistent local 2011-12-30 18:00:00; gap 2011-12-30 00:00 to 2011-12-31 00:00
    + 2011-12-31T09:00:00Z (a) gap instance now included: nonexistent local 2011-12-30 23:00:00; gap 2011-12-30 00:00 to 2011-12-31 00:00
    - 2012-01-01T06:00:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (5 added, 0 removed by EXDATE)
    - 2012-01-01T11:00:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (5 added, 0 removed by EXDATE)
    - 2012-01-01T16:00:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (5 added, 0 removed by EXDATE)
    - 2012-01-01T21:00:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (5 added, 0 removed by EXDATE)
    - 2012-01-02T02:00:00Z (b) sample window (first 16) consequence: a gap instance earlier in the row took a position (5 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-nuuk-daily-2330  `DTSTART;TZID=America/Nuuk:20270325T233000 RRULE:FREQ=DAILY;COUNT=5`
    + 2027-03-28T01:30:00Z (a) gap instance now included: nonexistent local 2027-03-27 23:30:00; gap 2027-03-27 23:00 to 2027-03-28 00:00
    - 2027-03-31T00:30:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-nuuk-daily-bysetpos-last  `DTSTART;TZID=America/Nuuk:20270325T223000 RRULE:FREQ=DAILY;COUNT=4;BYSETPOS=-1;BYHOUR=22,23;BYMINUTE=30`
    + 2027-03-28T01:30:00Z (a) gap instance now included: nonexistent local 2027-03-27 23:30:00; gap 2027-03-27 23:00 to 2027-03-28 00:00
    - 2027-03-28T00:30:00Z (b) BYSETPOS consequence: a gap instance in its period now takes a position
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-set-ny-daily-0230  `DTSTART;TZID=America/New_York:20270310T023000 RRULE:FREQ=DAILY;COUNT=8`
    + 2027-03-14T07:30:00Z (a) gap instance now included: nonexistent local 2027-03-14 02:30:00; gap 2027-03-14 02:00 to 2027-03-14 03:00
    - 2027-03-18T06:30:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (1 added, 0 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-set-ny-exdate-shifted  `DTSTART;TZID=America/New_York:20270310T023000 RRULE:FREQ=DAILY;COUNT=8 EXDATE;TZID=America/New_York:20270314T033000`
    - 2027-03-18T06:30:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (0 added, 1 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
CHANGED gap-set-ny-exdate-unqualified  `DTSTART;TZID=America/New_York:20270310T023000 RRULE:FREQ=DAILY;COUNT=8 EXDATE;TZID=America/New_York:20270314T033000`
    - 2027-03-18T06:30:00Z (b) COUNT consequence: a gap instance earlier in the row took a position (0 added, 1 removed by EXDATE)
    oracle: the row is exactly the RFC 5545 expansion
```

## Sensitivity checks
- non-gap occurrence altered by one minute: failed rows 0 → 1: detected
- String() altered: failed rows 0 → 1: detected
- changing gap row reverted to its baseline value: failed rows 0 → 1: detected
- COUNT row truncated to its first occurrence (review finding 2): failed rows 0 → 1: detected
- BYSETPOS row: ordinary occurrence moved one minute (review finding 3): failed rows 0 → 1: detected
- gap instance moved one minute (review cycle 2, finding 1) [oracle rejects gap-ny-daily-0230-count: true]: failed rows 0 → 1: detected
- wrong-minute value inserted in a BYSETPOS gap year (review cycle 2, finding 2) [oracle rejects gap-ny-yearly-bysetpos: true]: failed rows 0 → 1: detected
- BYSETPOS row loses its final occurrence (review cycle 2, finding 3) [oracle rejects gap-ny-yearly-bysetpos: true]: failed rows 0 → 1: detected
- COUNT row regains the baseline's final occurrence (review cycle 2, finding 3) [oracle rejects gap-ny-daily-0230-count: true]: failed rows 0 → 1: detected
- EXDATE of a time the rule never generates credits a lost occurrence (review cycle 2, finding 4) [oracle rejects gap-ny-exdate-not-generated: true]: failed rows 0 → 1: detected
- unqualified EXDATE: doctored row keeps the excluded gap instant (review cycle 4) [oracle rejects gap-set-ny-exdate-unqualified: true]: failed rows 0 → 1: detected
