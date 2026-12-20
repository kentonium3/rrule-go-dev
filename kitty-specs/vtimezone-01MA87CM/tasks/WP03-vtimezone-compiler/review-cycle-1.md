---
affected_files: []
cycle_number: 1
mission_slug: vtimezone-01MA87CM
reproduction_command:
reviewed_at: '2026-12-20T02:26:25Z'
reviewer_agent: codex
wp_id: WP03
---

WP03 review 1: REJECT (2026-12-20).
Implementer: Claude Opus 5.5 (subagent, 3e6bec0, 94372e2). Reviewer: Codex (OpenAI, codex exec read-only), 2026-12-20. Different vendor.

1. **Major — accepted input exceeds the parse allocation bound.** [vtimezone.go:752](vtimezone.go:752) charges only one static unit for this finite observance:

   ```text
   BEGIN:STANDARD
   DTSTART:20250101T000000
   TZOFFSETFROM:+0000
   TZOFFSETTO:+0100
   RRULE:FREQ=YEARLY;UNTIL=20250101T000000Z
   END:STANDARD
   ```

   Supply 64 uniquely named zones, each containing 1,000 identical copies. All configured limits pass: static cost and raw onsets total 64,000, and equivalent ties collapse. However, every iterator allocates a 365-entry dayset at [rrule.go:1642](rrule.go:1642). On amd64, those allocations alone total **373,760,000 bytes**, exceeding NFR-002’s **256 MB per parse**, before other allocations. This is a source-derived lower bound, not a measured benchmark. Add aggregate allocation accounting and this regression fixture. The reported 167 MB `parse-rdates-39` figure itself satisfies the bound.

2. **Major — `ParseVTimezone` accepts additional components forbidden by its contract.** The whitelist at [vtimezone.go:103](vtimezone.go:103) allows STANDARD, DAYLIGHT and VCALENDAR regardless of their parent. Appending `BEGIN:STANDARD\nEND:STANDARD` to an otherwise valid bare VTIMEZONE succeeds: `splitComponents` skips it, and this check permits it. Extra nested VCALENDAR components similarly escape rejection. Validate placement, not merely component names, and add contract tests.

3. **Minor — malformed fractional DATE-TIME values are accepted and truncated.** [vtimezone.go:534](vtimezone.go:534) delegates directly to `time.Parse`, which accepts fractional seconds even when the layout omits them. Thus `DTSTART:20250101T000000.5` and fractional RDATE values pass; `civilFromTime` then discards their fractions. FR-006 requires RFC DATE-TIME syntax. Check the exact length and digit structure before parsing.

4. **Minor — the reference evaluator mishandles supported zero instants.** At [vtimezone_test.go:232](vtimezone_test.go:232), a zero DTSTART reaches `NewRRule`’s “now” sentinel, while an explicitly zero UNTIL is replaced by year 9999. Consequently, this oracle cannot reliably verify those accepted inputs when reused by WP05 fuzzing. It also retains escaped TZNAME text without decoding. Extend its independent handling and exercise these cases through `checkRef`.

No files changed. Formatting and diff-whitespace checks passed. Tests, benchmarks and mutation checks could not be independently executed: `go test ./...` failed creating `/tmp/go-build…` under the read-only sandbox.

**REJECT**
