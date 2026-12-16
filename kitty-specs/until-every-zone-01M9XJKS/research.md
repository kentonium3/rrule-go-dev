# Research: UNTIL early stop in every time zone

## R-1 Is `frontier()` a valid lower bound?

- **Decision**: yes, for every location whose UTC offset stays within ±24 hours and changes at most
  once in any 72 hours. That covers every zone in the IANA database (measured, below) and every
  `time.FixedZone`. Use it for the stop.
- **Proof.** Write w(t) for the wall clock at instant t (t plus its offset) and S for the period's
  civil start. Let T* be the earliest instant with w(T*) ≥ S. Every candidate the period or a later
  one offers is at or after T*:
  - a valid clock W ≥ S resolves to an instant t with w(t) = W ≥ S (`resolve` checks the wall it
    returns), so t ≥ T*. That includes the first instant of a repeated hour, and an explicit DTSTART,
    whose wall is its anchor.
  - a clock W ≥ S in a gap resolves to W − before, which is after the transition instant T. Since
    w(T) is the gap's end wall, above W ≥ S, T ≥ T*.

  It remains to show `frontier()` = S − max(before, after) ≤ T*. From w(T*) ≥ S we get
  T* ≥ S − off(T*). With |offset| < 24 h, T* lies within one day of S, inside the profile's window
  (from one day before the day's midnight to two days after). With at most one change in any
  72 hours, the only offsets in force in that window are the window's two end offsets, `before` and
  `after`, so off(T*) ≤ max(before, after). This argument needs no civil distance between days, so
  it covers sub-daily periods, where consecutive starts are seconds apart.
- **The conditions are tzdata properties, not permanent guarantees.** A local scan of tzdata 2026f (554 zones,
  1800 to 2100 at 15-minute steps; `docs/repro/15-until-every-zone/tzscan`) gives offsets from
  −15:56:08 (Asia/Manila) to +15:13:42 (America/Metlakatla). The largest single change is 24:00:00
  (Pacific/Saipan, 1844). The closest two offset changes are 344,400 s (3.99 days) apart: Africa/Freetown, −01:00 to −00:40 on 1939-09-01 and back on 1939-09-05 (scan: 344,700 s at its 15-minute step). Next come 601,200 s (6.96 days; America/Recife and others in 2000, Asia/Hebron's rules in 2040). *Corrected 2026-12-15 after the WP01 review:* this note first gave 601,200 s and dismissed Codex's Freetown figure as a change of abbreviation or DST flag only; it is a real offset change, missed because the scan ignored changes before 1970. Both are well above 72 hours. A pair of changes closer than the
  15-minute step would escape the scan. The same conditions already underlie `newCivilDay`'s profile, which
  drives candidate resolution and the release of gap instants, so a location that broke them would
  already be mis-resolved today. A caller-built location that breaks them is a known limit
  (AGENTS.md guardrail 5).
- **The history that kept the stop UTC-only** (issue 03, 2026-10-25): before v1.10.0 a candidate's
  instant came from `time.Date` normalization. Around a transition at local midnight (America/Sao_Paulo
  before 2019) it could normalize to an instant before the period's civil start. `resolve` no longer
  normalizes that way. The tests and the differential check Sao_Paulo's pre-2019 midnight transitions
  and Apia's skip directly.
- **Alternatives considered**: a per-location constant (S − 26 h): simpler, but it stops later and
  needs an offset bound that a `FixedZone` breaks. Computing the whole location's maximum offset:
  Go has no API for it.

## R-2 Which locations reach the iterator?

- **Decision**: no location needs the old path.
- **Rationale**: the iterator reads DTSTART's location, its authoritative instant (`r.dtstart`), the
  nominal anchor (`r.anchor`, from the parsed civil fields when the text was parsed) and the UNTIL
  instant (`r.until`). Floating and DATE DTSTART are evaluated in the parser's default location (the
  caller's location for the `InLoc` forms and `Parser` with a location). A DATE DTSTART also clears
  the time BY parts, but that only changes which candidates exist, not how they resolve. A
  skipped-day DTSTART (Apia, 2011-12-30) has an anchor on the skipped date and a shifted instant;
  R-1 covers it as a gap clock. `time.UTC` takes `newCivilDay`'s short path (offset 0).
  `time.LoadLocation("UTC")` returns `time.UTC` itself (Go's documented behaviour), so it is a
  control and not a distinct location. `time.FixedZone`, including `FixedZone("UTC", 0)`, has one
  offset, so `before == after` and the bound is exact for any offset.
- **Alternatives considered**: keeping the old path for non-IANA locations: unnecessary given the
  above.

## R-3 The prefilter margin

- **Decision**: build the profile only once the civil start, read as UTC, is later than
  UNTIL − 2 days.
- **Rationale**: before that, the bound cannot exceed UNTIL for any offset down to −48 h. The IANA
  extremes are under 16 hours from UTC. Skipping only delays the stop, so the margin affects time, never output. Iteration
  before UNTIL therefore costs one integer comparison per period (`civilKey` against
  `RRule.untilKey`) and no `time.Date` or `Zone()` calls. *As built, 2026-12-15:* the first draft
  used a `time.Date` per period; benchmarks showed its cost, and the integer key replaced it.

## R-4 Comparator baseline

- **Decision**: run `docs/repro/12-calendar-text-interop` against v1.11.1 with its overrides, as for
  v1.12.2, and prove v1.12.2 byte-identity with the new differential.
- **Rationale**: the comparator's overrides list rows that changed on purpose after v1.11.1; with
  v1.12.2 as baseline those rows would fail as "identical to baseline".
