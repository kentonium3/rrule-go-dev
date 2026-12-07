# Research: DST gap instances per RFC 5545 Erratum 4271

All findings measured or read on 2026-12-07.

## R-1 Normative text

- **Decision**: An instance at a nonexistent local time resolves with the pre-gap UTC offset and is
  counted. Invalid dates are still ignored. Duplicates are ignored.
- **Rationale**: Erratum 4271 (Technical; reported 2015-02-12; verified 2015-02-17,
  <https://www.rfc-editor.org/errata/eid4271>) splits §3.3.10's ignore rule. Invalid dates stay
  ignored and uncounted; nonexistent local times are "handled as specified in Section 3.3.5".
  §3.3.5 FORM #3 (page 34): "interpreted using the UTC offset before the gap in local times"; a
  repeated time "refers to the first occurrence". §3.3.10 page 45 already says a computed start
  time that "does not exist, or occurs more than once" is interpreted as an explicit DATE-TIME.
  §3.8.5.3 (pages 122–123): "Duplicate instances are ignored." The same sentence appears in
  §3.8.5.1 and §3.8.5.2.
- **Alternatives considered**: Keep the v1.9.0 skip, which follows the uncorrected §3.3.10.
  Rejected by Kent on 2026-12-07.

## R-2 What v1.9.0 does (measured on this repository's `main`, which matches `v1.9.0`)

| Rule (America/New_York unless stated) | v1.9.0 |
|---|---|
| DAILY;COUNT=3 from 2027-03-13 02:30 | 03-13 02:30 EST, 03-15 02:30 EDT, 03-16 02:30 EDT |
| WEEKLY;COUNT=2 from 2027-03-07 02:30 | 03-07 02:30 EST, 03-21 02:30 EDT |
| MONTHLY;COUNT=2 from 2027-02-14 02:30 | 02-14 02:30 EST, 04-14 02:30 EDT |
| DAILY;COUNT=3 from 2027-03-13 09:00 | 03-13, 03-14, 03-15 at 09:00 (unchanged by this mission) |
| DAILY;BYHOUR=2,3;BYMINUTE=30;BYSETPOS=1;COUNT=3 from 03-13 | 03-13 02:30 EST, 03-14 03:30 EDT, 03-15 02:30 EDT |
| HOURLY;COUNT=4 from 2027-03-14 00:00 | 00:00, 01:00 EST, 03:00, 04:00 EDT |
| Sydney DAILY;COUNT=3 from 2022-10-01 02:30 | 10-01 02:30 AEST, 10-03 02:30 AEDT, 10-04 02:30 AEDT |

The library files on public tag `v1.9.0` (`b3ed0f4`) are byte-identical to this repository's
`main` for `rrule.go`, `rruleset.go`, `str.go`, `util.go` and `civil_time.go` (sha256 compared).

## R-3 Where v1.9.0 decides "gap ⇒ skip"

- `civilDay.resolve` (`civil_time.go`) returns `ok=false` when neither the pre- nor the post-change
  offset reproduces the wall clock, which happens only inside the gap.
- `civilCandidate` passes that through; `generate` drops `!ok` candidates in both paths.
- `dayRanks` removes gap clocks from the rank space as holes, keeping only an explicit DTSTART
  "anchor" (`anchorCollision` decides whether the anchor is already represented).
- `civilFields.explicit` already resolves a gap DTSTART with the pre-gap offset:
  `time.Unix(utc − before)`.
- `emit` drops any instant not strictly after the last emitted one. This was safe while gap
  candidates were dropped, because every remaining candidate resolved in nominal order.
- **Decision**: Change resolution at its source (D-1). Delete `anchorCollision` and the `dayRanks`
  anchor branch, which period-wide deduplication replaces. Keep the `civilCandidate` shortcut,
  which also keeps an explicit later-fold DTSTART authoritative (D-4, revised after post-plan
  review 1).

## R-4 python-dateutil 4.0.0 (Python 3.13, isolated environment)

| Case | dateutil |
|---|---|
| NY DAILY;COUNT=3 from 03-13 02:30 | 03-13 02:30 EST; 03-14 "02:30 EST" (nonexistent wall time) = 07:30Z = 03:30 EDT; 03-15 02:30 EDT. Shifted and counted. |
| NY HOURLY;COUNT=5 from 03-14 00:00 | 07:00Z appears twice (02:00 shifted, then 03:00): duplicates are **not** removed and both count |
| NY BYHOUR=2,3;BYMINUTE=30;BYSETPOS=2 | 03-14 yields 03:30 EDT: ranks before removing duplicates |
| Lord Howe HOURLY;COUNT=5 from 2027-10-03 00:00 | 00:00, 01:00 (+10:30), 02:00→15:30Z = 02:30 (+11), 03:00, 04:00 (+11) |
| Lord Howe MINUTELY;INTERVAL=20;COUNT=5 from 02:00 | 15:30Z, 15:50Z, 15:40Z, …: **out of order** |

- **Decision**: Match dateutil on shift-and-count. Depart from it where it contradicts §3.8.5.3
  (duplicates) or produces non-ascending output (ordering). BYSETPOS follows Kent's option A, not
  dateutil.

## R-5 Ordering hazard and its fix

- **Decision**: Use a pending buffer of shifted instants, released in instant order before any
  later instant, at each period's release frontier, and drained only when generation is exhausted
  (Kent, DM-01M97QWP32QK3GBFT2HNVMPYD4; frontier and termination contract added after post-plan
  reviews 1 and 2).
- **Rationale**: A shifted instance is later than its nominal clock by the gap length. Any nominal
  candidate in the next gap-length window that the shift does not mirror comes out of order. One-hour
  gaps with whole-hour structure hide this (the shifted run equals the next hour's run, so the
  duplicates are absorbed). Lord Howe's 30-minute gap, `MINUTELY`/`SECONDLY` intervals that do not
  divide the gap, and mixed BYMINUTE lists expose it. Re-sorting per period does not fix sub-daily
  rules, whose periods are shorter than the gap.
- **Alternatives considered**: Re-sorting per period (rejected: it misses the cross-period cases).
  Sorting all output (rejected: unbounded memory, and it breaks lazy iteration).
- **Midnight gaps in Go's zone data** (measured with go1.25.14): America/Santiago gap after
  2027-09-04 23:59:59 (−4h → −3h); Asia/Beirut after 2027-03-27 23:59:59 (+2h → +3h); Lord Howe
  after 2027-10-03 01:59:59 (+10:30 → +11). America/Havana and America/Asuncion showed no 2027
  gap in this zone data, so they are not used.

## R-6 Workflow note: mission branch at create (D-3 record)

`spec-kitty agent mission create … --start-branch fix/dst-gap-erratum-4271` on build
`spec-kitty/spec-kitty@538f41cfc` created `fix/dst-gap-erratum-4271` at `main`. It then switched
the checkout to `kitty/mission-dst-gap-erratum-4271-01M97QDR` and reported that branch as the
workflow start. This is the open upstream spec-kitty/spec-kitty#7909, and persistence on this
build was recorded there. Recovery, per the registry workaround: plan on the `kitty/mission-*`
branch, which consolidates into `fix/dst-gap-erratum-4271`. Nothing was moved by hand. Separately,
`charter context --include directive:<id>` cannot fetch `charter.yaml` directives
(spec-kitty/spec-kitty#8018). The directive text is read from `--json` instead.
