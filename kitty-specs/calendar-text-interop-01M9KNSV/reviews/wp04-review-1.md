# WP04 review 1

- Reviewer: codex:gpt-6.1-sol (Codex CLI, read-only sandbox), 2026-12-12
- Implementer: claude-opus-5-5
- Range: e6b6c80627fc..958ca9ab6160
- Follow-up: cdd8ca1 applies finding 1 (two BYSETPOS boundary cases) and finding 2 (comments) before approval.

VERDICT: APPROVE

1. **minor — str_rfcrules_test.go:95:** Missing BYSETPOS boundary regressions. With DATE start `20260101`, test `FREQ=HOURLY;COUNT=2;BYSETPOS=1;BYMINUTE=30` (expect 00:00, 01:00) and `FREQ=DAILY;BYSETPOS=2;BYHOUR=9,10;UNTIL=20260103` (expect none). Code inspection supports both outcomes, but existing ±1 DAILY cases do not protect selection outside the remaining singleton set. Add both in strict and Lenient modes.

2. **nit — rrule.go:314:** The comment still says `NewRRule allows 59`. Input `ROption{Bysecond: []int{60}}` is now accepted. Update the comment to describe the shared 0–60 range and intentionally preserved error text.

No blocker or major found. Recorded test deviations match the requirements. Tests could not be rerun because the read-only sandbox rejected temporary cache creation.