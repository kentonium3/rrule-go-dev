# WP01 review 1

- Implementer: `claude-opus-5-5` (implementer-ivan), commit `56275a6`.
- Reviewer: Codex (`gpt-6.1-sol`), read-only, different vendor, 2026-12-07.
- Final answer unedited; dispositions are added in a later commit.

---

VERDICT: REJECT

No production-code defect found. Required validation and public documentation need these corrections:

1. **Minor — `CHANGELOG.md:18`: The year-2000 guarantee is false as written.** It includes BYEASTER immediately after mentioning it, but Easter does not repeat every 2000 years: year-0 Easter is April 9; year-2000 Easter is April 23. Zoned rules also fall outside this oracle. D6 defines the comparison as a test technique. **Fix:** describe restored year-0 iteration directly; remove the general year-2000 guarantee.

2. **Minor — `docs/repro/10-crashes-and-races/corpus-year0.json:57`: The year-1 control actually exercises 2026.** Its DTSTART is Go’s exact zero instant. The unchanged 09 driver detects `IsZero()` and substitutes `20260105T100000`. Thus the claimed year-1 golden coverage is absent. **Fix:** use a nonzero instant in year 1, such as `00010101T000001Z`, and regenerate evidence.

3. **Minor — `docs/repro/10-crashes-and-races/main.go:267`: The “unlisted year-0” sensitivity check mutates year 400.** The mutation is real and detected, but does not establish the specifically required year-0 check. **Fix:** doctor the unlisted `y0-daily` row and regenerate evidence.

4. **Minor — `kitty-specs/crashes-and-races-01M99E0V/evidence/wp01/README.md:10`: The impossibility claim overlooks a cheap unit-level red test.** The public UTC hourly path plausibly cannot produce duplicate candidates, so its passing baseline result is expected. However, a package-level test can call `rIterator.emit` twice with the zero instant and assert that only one occurrence consumes COUNT. The old sentinel accepts both. **Fix:** add that focused regression and baseline evidence; qualify the claim as concerning public UTC iteration.

5. **Minor — `docs/limitations.md:20`: “Unbounded” misstates ignored UNTIL behavior.** `buildRRule` substitutes DTSTART plus the maximum duration, approximately 292 years, while iteration also retains its year-9999 ceiling. **Fix:** say the supplied UNTIL is ignored and the default horizon applies.

Checks found clean:

- `built` fixes first-use initialization for year 0; subsequent rebuild behavior remains unchanged. No additional iteration initialization sentinel was found.
- Both `haveLast` replacements preserve behavior when the previous instant is nonzero. The `rruleset.go` edit stays within R-8.
- Saturday, leap-year, Easter, negative Easter-offset, and checked month-end expectations are correct. The 293-occurrence default-horizon assertion is correct.
- Reference comparisons translate UNTIL, exclude BYEASTER, compare lengths and dates, and guard against predominantly empty references.
- Fuzz translation, constructor agreement, bounded evaluation and positive controls are sound.
- Golden comparison enforces unchanged fields and independently specified expected occurrences; all seven mutations are substantive. The 09 driver is unchanged.
- Exported API and Go 1.16 compatibility remain intact. Build constraints, formatting, diff checks and public-hygiene inspection were clean.
- Committed evidence reports passing test, race, vet, minimum-Go and fuzz gates. Independent execution was blocked: `go test ./...` could not create its temporary build directory in the read-only sandbox. No files were changed.
---

## Dispositions (2026-12-07)

All five findings were accepted and fixed in the commit that follows this record. No library code changed.

1. `CHANGELOG.md`: the year-2000 sentence was removed; the entry now says that every frequency starts at DTSTART in year 0 and includes the year-0 occurrences.
2. `corpus-year0.json`: `ctl-y1-monthly` now starts at `00010101T000001Z`, so it really exercises year 1. Before, the driver replaced the zero instant with its default DTSTART.
3. `main.go`: the unlisted-row doctoring now changes `y0-daily`; the README was updated to match.
4. New `TestEmitZeroInstantOnce` calls `rIterator.emit` with the zero instant twice. It is red on v1.11.0 ("total 2, remaining 2, count left 3"; `evidence/wp01/red-v1110.txt`) and green now. The evidence README now limits the "cannot be made red" claim to public UTC iteration.
5. `docs/limitations.md`: an ignored UNTIL now says the default horizon applies, not that the rule is unbounded.

Gates and the golden comparison were rerun: all exit 0; RESULT: PASS, 7 of 7 doctorings detected.
