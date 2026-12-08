# Pre-merge review: feature comparison (branch docs/feature-matrix)

Implementer: Claude Opus 5.5. Reviewers, 2026-12-08, both with read-only access:
- Codex CLI (OpenAI), with file links made repository-relative here;
- Claude Fable 5.2, a different model from the implementer.

Both verdicts: approve with changes.

## Disposition

| Finding | Source | Disposition |
| --- | --- | --- |
| VTIMEZONE: dateutil parses it with `tz.tzical` | Codex 1 | Fixed: dateutil `yes`, with a `vtimezone` probe |
| UNTIL: dateutil checks UTC against floating | Codex 2, Fable 2 | Fixed: `partial`, two probes added |
| The TZID resolver is `tzids`; names containing spaces fail | Codex 3, Fable 1 | Fixed: `partial`, probes use `tzids` and an otherwise unknown zone |
| EXDATE as DATE was probed with mismatched input | Codex 4, Fable 3 | Fixed: both probes use a DATE DTSTART; the note now says "read as midnight" |
| BYSECOND=60 fails at iteration, not parsing | Codex 5, Fable 10 | Fixed: parsing and iteration probed separately in both programs |
| DST gap claim not shown by the probe | Codex 6 | Fixed: the probes print UTC instants. dateutil's daily instants match the erratum, but HOURLY returns 07:00 UTC twice; the row now says exactly that |
| Markdown escaping misses `~ $ @ :` and autolinks | Codex 7, Fable 5 | Fixed: those characters are escaped and URLs are rejected, with tests. GH-n and SHA autolinks remain possible and are documented in the runbook |
| Probe mapping promised checks the programs lacked | Codex 8, Fable 10 | Fixed: added `all frequencies`, `interval until`, `wkst`, `between` and `crlf only` to Go, and replaced the Python `year0` stub with a real call |
| Impossible check dates pass | Codex 9, Fable 6 | Fixed: `time.Parse`, with a test |
| "Partial or wrong" is not neutral | Fable 4 | Fixed: "Partial" everywhere |
| Validation rules without a failing test | Fable 7 | Fixed: each rule now has a fixture that fails |
| Loader leniency: duplicate milestone numbers, unused milestones, key case | Fable 8 | Duplicate numbers and unused milestones are now rejected; key case and duplicate keys are documented in the runbook |
| Table semantics on mobile; no row headers, caption or focusable scroller | Fable 9 | Fixed: explicit ARIA roles, a `th scope=row` for each feature, a table label, and a focusable labelled scroll region |
| "Each gap names the milestone" is not true for exploratory or none | Fable 11 | Fixed copy |
| `kind` is not visible in the markdown | Fable 12 | Declined: a kind change shows in the JSON diff under review, and adding a column would widen an already wide table |
| Path filter omits go.mod; no eol=lf | Fable 13 | Fixed: go.mod added to the filter; `.gitattributes` sets `eol=lf` for the data and markdown |
| Floored percentages | Fable 14 | Fixed: exact percentages |

## Codex report

1. **Major — [docs/features.json:260](docs/features.json:260): Incorrect VTIMEZONE support claim.** dateutil provides `tz.tzical`, which parses VTIMEZONE definitions. The probe README also incorrectly says neither API has a parser. **Fix:** describe support through `tz.tzical`, distinguish it from direct `rrulestr` ingestion, and add a probe. [dateutil documentation](https://dateutil.readthedocs.io/en/stable/tz.html#dateutil.tz.tzical)

2. **Major — [docs/features.json:135](docs/features.json:135): “UNTIL type matches DTSTART” overstates dateutil’s deficiency.** dateutil rejects timezone-aware/naive mismatches; the committed probe only tests DATE versus DATE-TIME. This also produces a misleading generated “goes further” claim. **Fix:** mark support partial, describe the unchecked DATE distinction, and probe both cases. [dateutil source](https://dateutil.readthedocs.io/en/stable/_modules/dateutil/rrule.html#rrule)

3. **Minor — [docs/features.json:248](docs/features.json:248): Wrong TZID resolver argument.** TZID resolution uses `tzids`, whereas `tzinfos` handles names inside parsed date strings. The `EST` probe can resolve through the default resolver without demonstrating the supplied mapping. **Fix:** use an otherwise unknown TZID and pass `tzids={...}`; correct the note. [API documentation](https://dateutil.readthedocs.io/en/stable/rrule.html#dateutil.rrule.rrulestr)

4. **Minor — [docs/features.json:291](docs/features.json:291): EXDATE conclusion comes from mismatched input.** The Python probe combines a DATE-TIME DTSTART at 09:00 with a DATE EXDATE parsed at midnight. Failure to exclude that occurrence does not establish that DATE exclusions exclude nothing. **Fix:** probe a DATE DTSTART with a DATE EXDATE and qualify the note. [dateutil parsing source](https://dateutil.readthedocs.io/en/stable/_modules/dateutil/rrule.html)

5. **Minor — [docs/features.json:93](docs/features.json:93): Parsing and iteration failures are conflated.** For the committed MINUTELY example, dateutil accepts BYSECOND=60 during construction; iteration fails when constructing a Python time. The probe wraps both phases in one call. **Fix:** separate parsing from iteration and describe the actual failure stage. [dateutil source](https://dateutil.readthedocs.io/en/stable/_modules/dateutil/rrule.html)

6. **Minor — [docs/features.json:219](docs/features.json:219): The DST explanation does not demonstrate the stated violation.** Erratum 4271 explicitly interprets nonexistent wall times using the preceding offset. Merely returning “02:30” therefore does not establish incorrect behavior. **Fix:** have the probes print offsets and UTC instants, then describe the offset discrepancy.

7. **Minor — [tools/features/markdown.go:18](tools/features/markdown.go:18): Markdown escaping misses strikethrough.** Valid data containing `~~text~~` renders as struck text on GitHub, violating the plain-text rendering contract. **Fix:** escape `~` and add an adversarial rendering case.

8. **Minor — [tools/features/probe/README.md:22](tools/features/probe/README.md:22): The evidence mapping promises checks the programs lack.** `secondly` does not exercise all seven frequencies; the Go program has no `between`, `wkst`, or standalone `crlf only` probe referenced by the mapping. **Fix:** add corresponding successful cases in both programs or narrow the documented verification claims.

9. **Minor — [tools/features/data.go:108](tools/features/data.go:108): Impossible check dates pass validation.** Values such as `2026-99-99` satisfy the regex and appear as authoritative check dates. **Fix:** validate with `time.Parse("2006-01-02", c.Checked)` and add invalid-calendar-date fixtures.

All three permitted Go commands were attempted but blocked because the read-only sandbox prevents creating `/tmp/go-build…`. No files were edited.

**Verdict: approve with changes.**
## Claude Fable 5.2 report (summary)

The disposition table above lists all 14 findings (Fable 1 to 14). Its checks found the HTML escaping, no-JavaScript rendering, determinism, command handling, deploy guard, permissions, concurrency and triggers correct. It confirmed every other dateutil and rrule-go row against the probe output.

## Cycle 2 (Codex, fix commit only)

Verdict: approve with changes. The six corrected dateutil rows match the probes, and the other fixes check out. One minor regression: section headers had changed to `scope="colgroup"`. Fixed by restoring `scope="rowgroup"` with `role="rowheader"`.
