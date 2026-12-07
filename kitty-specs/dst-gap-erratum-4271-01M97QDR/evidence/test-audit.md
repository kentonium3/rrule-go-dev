# T007 Existing-test expectation audit

Date 2026-12-07. Implementer Claude Opus 5.5 (`claude-opus-5-5`).

After D-1 to D-4, `go test ./...` failed in exactly these pre-existing tests. Every one encodes
v1.9.0's skip of a nonexistent local time. Each new value was derived by hand from RFC 5545
§3.3.5 (pre-gap offset) and Erratum 4271, then confirmed by the independent oracle
(`rrule_dst_oracle_test.go`) on the parsed equivalent of the rule. No value was copied from the
new implementation's output.

| Test | Old expectation (v1.9.0) | New expectation | Reason |
|---|---|---|---|
| `TestDSTSydney/DailyGap` | 09-30T16:30Z, 10-02T15:30Z, 10-03T15:30Z | 09-30T16:30Z, **10-01T16:30Z**, 10-02T15:30Z | Sydney 2022-10-02 02:30 does not exist: +10 gives 10-01T16:30Z (03:30 AEDT); it counts, so COUNT=3 ends a day earlier |
| `TestDSTAllFrequencies/{YEARLY,MONTHLY,WEEKLY,DAILY}Gap` | third value 2023-10-01 / 10-31 / 10-07 / 10-03 | 09-30T16:30Z, **10-01T16:30Z**, 10-02T15:30Z for all four | The same gap instance is now the second result; the third is 10-03 02:30 AEDT. The sub-daily gap cases are unchanged (02:30 collides with 03:30) |
| `TestDSTPublicQueries` (all subtests) | shared sequence as DailyGap old | shared sequence as DailyGap new | Same rule. `After`/`Before`/`Between`/`Set`/`Until±1s` now see the shifted instant; the test logic is unchanged |
| `TestDSTEveryFrequencyEveryZone/NYGap/{YEARLY,MONTHLY,WEEKLY,DAILY}` | 03-11T07:15Z, 03-13T06:15Z | 03-11T07:15Z, **03-12T07:15Z** | NY 2023-03-12 02:15 → 03:15 EDT |
| `TestDSTEveryFrequencyEveryZone/SydneyGap/{coarse}` | 09-30T16:15Z, 10-02T15:15Z | 09-30T16:15Z, **10-01T16:15Z** | Sydney 2022-10-02 02:15 → 03:15 AEDT |
| `TestDSTEveryFrequencyEveryZone/LordHoweGap/{coarse}` | 09-29T15:45Z, 10-01T15:15Z | 09-29T15:45Z, **09-30T15:45Z** | Lord Howe 2023-10-01 02:15 → +10:30 → 02:45 +11 |
| `TestDSTEveryFrequencyEveryZone/LordHoweGap/{HOURLY,MINUTELY,SECONDLY}` | 09-30T14:45Z, 09-30T16:15Z | 09-30T14:45Z, **09-30T15:45Z** | 02:15 → 02:45 +11, earlier than the nominal 03:15; the 30-minute gap does not collide with the next hour |
| `TestDSTGapAnchorPeriodControls/FilteredResolvedDayRetainsAnchor` | 12-30T19:00Z, 2012-01-29T19:00Z, 01-29T20:00Z | 12-30T19:00Z, **12-30T20:00Z**, 2012-01-29T19:00Z | Apia skipped 2011-12-30. With BYMONTHDAY=30 both 09:00 and 10:00 exist (shifted) and December 31 is not selected, so nothing absorbs them: December has two positions |
| `TestUntilGolden` row `gap` (**not in the plan's list**) | 03-07, 03-09, 03-10 (02:30 local) | 03-07, **03-08T03:30-04:00**, 03-09, 03-10 | NY DAILY 02:30 from 2026-03-07, UNTIL +72 h. The 2026-03-08 gap instance is before UNTIL. Category (a). The plan's audit missed this golden test; its fixture comment cited the uncorrected §3.3.10 |

Unchanged by design, and passing unmodified: `TestDSTAuthoritativeLaterFold`,
`TestDSTGapAnchorCrossDayRanks`, `LaterDailyPeriodKeepsNormalRanks`, the NY and Sydney sub-daily gap
cases, every fall-back, UTC and floating case, and the `TestUntilGolden` rows `apia` and
`sao-paulo`. Their gap instances (2011-12-30 00:00 → 10:00Z; 2018-11-04 00:00 → 03:00Z) shift past
UNTIL = DTSTART + 23:59:59 (09:59:59Z; 02:59:59Z), so UNTIL excludes them: the spec edge case
"UNTIL compares the shifted instant".

## Oracle confirmation (parsed equivalents)

```text
AGREES | TestDSTSydney/DailyGap + TestDSTPublicQueries | oracle 2022-09-30T16:30:00Z 2022-10-01T16:30:00Z 2022-10-02T15:30:00Z
AGREES | TestDSTAllFrequencies/YEARLYGap | oracle 2022-09-30T16:30:00Z 2022-10-01T16:30:00Z 2022-10-02T15:30:00Z
AGREES | TestDSTAllFrequencies/MONTHLYGap | oracle 2022-09-30T16:30:00Z 2022-10-01T16:30:00Z 2022-10-02T15:30:00Z
AGREES | TestDSTAllFrequencies/WEEKLYGap | oracle 2022-09-30T16:30:00Z 2022-10-01T16:30:00Z 2022-10-02T15:30:00Z
AGREES | TestDSTAllFrequencies/DAILYGap | oracle 2022-09-30T16:30:00Z 2022-10-01T16:30:00Z 2022-10-02T15:30:00Z
AGREES | TestDSTGapAnchorPeriodControls/FilteredResolvedDayRetainsAnchor | oracle 2011-12-30T19:00:00Z 2011-12-30T20:00:00Z 2012-01-29T19:00:00Z
AGREES | TestUntilGolden/gap | oracle 2026-03-07T07:30:00Z 2026-03-08T07:30:00Z 2026-03-09T06:30:00Z 2026-03-10T06:30:00Z
AGREES | TestUntilGolden/apia (unchanged) | oracle 2011-12-29T10:00:00Z
AGREES | TestUntilGolden/sao-paulo (unchanged) | oracle 2018-11-03T03:00:00Z
AGREES | TestDSTEveryFrequencyEveryZone/NYGap/YEARLY | oracle 2023-03-11T07:15:00Z 2023-03-12T07:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/NYGap/MONTHLY | oracle 2023-03-11T07:15:00Z 2023-03-12T07:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/NYGap/WEEKLY | oracle 2023-03-11T07:15:00Z 2023-03-12T07:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/NYGap/DAILY | oracle 2023-03-11T07:15:00Z 2023-03-12T07:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/NYGap/HOURLY | oracle 2023-03-12T06:15:00Z 2023-03-12T07:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/NYGap/MINUTELY | oracle 2023-03-12T06:15:00Z 2023-03-12T07:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/NYGap/SECONDLY | oracle 2023-03-12T06:15:00Z 2023-03-12T07:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/SydneyGap/YEARLY | oracle 2022-09-30T16:15:00Z 2022-10-01T16:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/SydneyGap/MONTHLY | oracle 2022-09-30T16:15:00Z 2022-10-01T16:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/SydneyGap/WEEKLY | oracle 2022-09-30T16:15:00Z 2022-10-01T16:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/SydneyGap/DAILY | oracle 2022-09-30T16:15:00Z 2022-10-01T16:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/SydneyGap/HOURLY | oracle 2022-10-01T15:15:00Z 2022-10-01T16:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/SydneyGap/MINUTELY | oracle 2022-10-01T15:15:00Z 2022-10-01T16:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/SydneyGap/SECONDLY | oracle 2022-10-01T15:15:00Z 2022-10-01T16:15:00Z
AGREES | TestDSTEveryFrequencyEveryZone/LordHoweGap/YEARLY | oracle 2023-09-29T15:45:00Z 2023-09-30T15:45:00Z
AGREES | TestDSTEveryFrequencyEveryZone/LordHoweGap/MONTHLY | oracle 2023-09-29T15:45:00Z 2023-09-30T15:45:00Z
AGREES | TestDSTEveryFrequencyEveryZone/LordHoweGap/WEEKLY | oracle 2023-09-29T15:45:00Z 2023-09-30T15:45:00Z
AGREES | TestDSTEveryFrequencyEveryZone/LordHoweGap/DAILY | oracle 2023-09-29T15:45:00Z 2023-09-30T15:45:00Z
AGREES | TestDSTEveryFrequencyEveryZone/LordHoweGap/HOURLY | oracle 2023-09-30T14:45:00Z 2023-09-30T15:45:00Z
AGREES | TestDSTEveryFrequencyEveryZone/LordHoweGap/MINUTELY | oracle 2023-09-30T14:45:00Z 2023-09-30T15:45:00Z
AGREES | TestDSTEveryFrequencyEveryZone/LordHoweGap/SECONDLY | oracle 2023-09-30T14:45:00Z 2023-09-30T15:45:00Z
```
