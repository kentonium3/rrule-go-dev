# Data Model: Copy or revise without sharing state

No new types. The mission classifies every reference-typed field of the three existing types by
how `Clone` treats it. The structural guard test holds this table and fails on any field missing
from it.

## RRule

| Field | Kind | Clone |
|-------|------|-------|
| `OrigOptions`, `Options` | `ROption` value | copied by value, then its slices copied (see ROption) |
| `bysetpos`, `bymonth`, `bymonthday`, `bynmonthday`, `byyearday`, `byweekno`, `byweekday`, `byhour`, `byminute`, `bysecond`, `byeaster` | `[]int` | new copy |
| `bynweekday` | `[]Weekday` | new copy |
| `timeset` | `[]time.Time` | new copy |
| `freq`, `interval`, `wkst`, `count`, `untilKey`, `empty`, `anchor` (`civilFields`) | values | copied by value |
| `dtstart`, `until` | `time.Time` (holds an immutable `*time.Location`) | copied by value |

## ROption

| Field | Kind | Clone |
|-------|------|-------|
| `Bysetpos`, `Bymonth`, `Bymonthday`, `Byyearday`, `Byweekno`, `Byhour`, `Byminute`, `Bysecond`, `Byeaster` | `[]int` | new copy |
| `Byweekday` | `[]Weekday` | new copy |
| `parse` | `*parseMetadata` | shared: never mutated after creation (research R-1) |
| `Freq`, `Interval`, `Wkst`, `Count`, `Dtstart`, `Until` | values | copied by value |

## Set

| Field | Kind | Clone |
|-------|------|-------|
| `rrule` | `*RRule` | `rrule.Clone()`; nil stays nil |
| `rdate`, `exdate` | `[]time.Time` | new copy |
| `rdateParsed`, `exdateParsed` | `[]*parsedTime` | new slice; entries shared (immutable) |
| `parsedStart` | `*parsedTime` | shared (immutable) |
| `dtstart` | `time.Time` | copied by value |

## Copy rules

- nil stays nil; an empty non-nil slice stays empty non-nil.
- A copy's capacity equals its length, so `append` on either side allocates instead of writing
  into the other's storage.
- Invariant kept: `rdateParsed` is nil or as long as `rdate` (likewise for EXDATE).

## Lifecycle

A clone is a snapshot. Afterwards original and clone evolve separately through the existing
setters and `NewRRule`; there is no link between them.
