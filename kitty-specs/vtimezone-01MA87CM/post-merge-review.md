# Post-merge review: VTIMEZONE definitions (milestone 1.15.0)

Reviewer: Codex (OpenAI, `codex exec`, read-only sandbox), 2026-12-20. Implementer of
the work packages and of the fixes below: Claude Opus 5.5. Different vendors.

Scope: the complete diff of `feat/vtimezone` against `main` after `spec-kitty
consolidate` (squash 5e4a736), plus two lead follow-ups found by WP05: be6fc95
(tools/features test rebased on the 1.16.0 row) and 99fb721 (one-line rule text kept
off the heap; parse geomean against v1.14.0 −0.98%, was +4.49%).

| Round | Verdict | Findings | Fixes |
|---|---|---|---|
| 1 | REJECT | Major: a huge component name was upper-cased and quoted before any size limit; VTIMEZONEs were all collected before the count limit. Minor: features comparison named v1.14.0 while marking VTIMEZONE supported; usage.md described the compiled-UTC limit backwards. | 13e62e9 (component names over 8 KiB rejected before copying; 65th VTIMEZONE rejected as read), d5616a3 (docs) |
| 2 | REJECT | Major: many short delimiters inside a VTIMEZONE were each folded before the 256 KiB limit. Minor: ParseVTimezone quoted a whole bare property in its error. | 6c60ac6 (size limits applied as a VTIMEZONE's lines are read; 64-byte excerpt) |
| 3 | REJECT | Major: every delimiter's component name was copied to upper case, outside VTIMEZONEs too. | 33cf0bc (names matched in place with an ASCII-only fold) |
| 4 | REJECT | Major: every VCALENDAR property was split, copying its name, to look for rule properties. | 9038a2d (rule names matched in place) |
| 5 | APPROVE | Full allocation audit of the component pass, readComponents, ParseVTimezone's placement pass and the compile path: every allocation is bounded by a limit or proportional to what v1.14.0 spends on the same text. | — |

Each fix has a test that failed on the code before it. After the last fix: `go test ./...`
and `go vet` on Go 1.27.3, `go test` on Go 1.16.15, `GOARCH=386 go test`, FuzzComponents
30 s, comparator 25 (PASS) and comparator 12 strict against v1.14.0 with `-expect none`
(PASS) all pass.
