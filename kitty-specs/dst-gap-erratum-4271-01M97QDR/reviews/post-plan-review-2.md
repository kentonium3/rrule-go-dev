# Post-plan review 2: Codex re-review of the revised plan

- **Date**: 2026-12-07
- **Plan author**: Claude Opus 5.5 (`claude-opus-5-5`)
- **Reviewer**: Codex CLI 0.171.0, model `gpt-6.1-sol` (different vendor), read-only, prompt on stdin
- **Input**: plan at commit `d693545`
- **Verdict**: do not approve yet. Review 1's findings 4 and 6 are resolved, 1 and 5 partially
  resolved, and 2 is resolved for anchor preservation. One new major finding.

## Dispositions

| # | Severity | Finding | Disposition |
|---|---|---|---|
| 1 | partial | The frontier must use the actual next generated period (after INTERVAL and WKST, truncated for sub-daily), and its proof must rest on the profile's sampled window | Accepted: plan D-2 defines `S` exactly and replaces the proof; test T-10 |
| 2 | major | `FilteredResolvedDayRetainsAnchor` legitimately changes; the "tests unchanged" promise was wrong | Accepted: promise removed; existing-test expectation audit added |
| 3 | major | The D-3 segment rule misses ordinary cross-midnight gaps (America/Nuuk 2024-03-30 23:30 shifted equals 03-31 00:30) | Accepted: merge every selected same-period day whose resolved range overlaps; test T-11 |
| 4 | resolved | Termination contract adequate; the diagram contradicted it | Diagram corrected |
| 5 | major | The oracle sorted only per period, so it cannot check cross-period ordering (Lord Howe `MINUTELY;INTERVAL=20;COUNT=2`) | Accepted: the oracle collects to a horizon, sorts globally, then applies COUNT and UNTIL |
| 6 | resolved | Sampling must reach exhaustion where it matters | Clarified in the golden procedure |
| 7 | major | Other existing tests that encode the skip must change (listed) | Accepted: expectation audit table; each new expectation is confirmed by the oracle, not copied from output |

Codex's expected values in findings 2 and 7 are a derivation; the implementer re-derives them with
the oracle before changing any test.
