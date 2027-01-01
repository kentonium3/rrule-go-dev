# AGENTS.md: patched rrule-go

This is Kent Gale's development copy of [teambition/rrule-go](https://github.com/teambition/rrule-go) (MIT). Its first missions fixed bugs that let **accepted** RRULE input crash or hang the iterator. Those fixes are now published as the maintained fork `kentonium3/rrule-go` v1.8.3, and this repo is where further fixes are developed. Upstream looks dormant: the last change to Go code was 2023-01-13.

Read this file, then `docs/CONTEXT.md`, then the issue you are working on in `docs/issues/`.

## Status

- Upstream base: teambition `master` at `e74d163` (2023-04-01). `rrule.go` is byte-identical to tag `v1.8.2` (blob `4a49f3e8`).
- **Updated 2026-10-25.** The upstream author confirmed teambition/rrule-go is no longer maintained, and the embargo ended. Kent published the fixes from missions 1 to 3 as the **public** repo `kentonium3/rrule-go`: tag `v1.8.3` on branch `main` (named `release` until 2026-10-25; protected: PRs and green CI only, no bypass), with the same library code as this repo's `main` (then named `master`) at `f0711ce`. Vikunja PR #3071 depends on it. teambition/rrule-go#72 points users at it.
- **Updated 2026-11-17. This repo is public** (`kentonium3/rrule-go-dev`), republished as a single-commit snapshot. It carries `kitty-specs/`, `.kittify/`, `docs/` and this file, which the library repo does not; the library repo gets code-only patch series (see `docs/runbooks/teambition-backlog.md`). The history, issues and PRs from before 2026-11-17 are in the private archive `kentonium3/rrule-go-dev-archive`.
- Remotes: `origin` is `kentonium3/rrule-go-dev` (public). Add teambition as `upstream` only when needed, fetch-only with push URL `no_push`; the current clone has none (checked 2026-12-07). There is no remote for the library repo here, on purpose.
- Tracking: **the library repo `kentonium3/rrule-go` is the only live issue tracker; issues are turned off here.** Numbers below that name this repo refer to the private archive `kentonium3/rrule-go-dev-archive`. Historically there were **two issue trackers, and the numbers collide.** This repo's #4, #5 and #6 mirror `docs/issues/01-03` (done). The public repo's #5 and #6 are current mission work (`docs/issues/05-06`); #7 is inherited contributor baseline76c646d. Always write the repo name with the number, and never put a closing keyword (`Fixes #5`) in a commit here.

## Hard rules

1. **Never push to `upstream` or the public `kentonium3/rrule-go`, open or comment on a PR or issue there or on teambition/rrule-go, or post anywhere public** without Kent's sign-off on the exact copy.
2. **This repo is public: keep private material out.** Never commit content from private systems or other private repositories: session or chat IDs, coordination-bus traffic, internal issue registers, other projects' private branch or issue references, or absolute home-directory paths. Issues are turned off here; send issues and contributions to `kentonium3/rrule-go`.
3. **Keep the exported API source-compatible:** existing types, functions, methods and their signatures. **RFC 5545 is normative in all cases** (Kent, 2026-10-25). Behaviour may change only where it breaks the RFC today, or where input panics or hangs, as an issue brief's acceptance defines. Any other rule must give byte-identical occurrences and `String()` output, proven by a golden comparison against the latest public release, v1.15.0 (baseline updated 2026-12-31 after its release; the v1.15.0 mission used v1.14.0; the v1.14.0 missions and patch used v1.13.0; the v1.13.0 missions used v1.12.2; the v1.12.2 security patch used v1.12.1; the v1.12.1 patch used v1.12.0, through the v1.11.1 comparator with v1.12.0's overrides; the calendar-text mission used v1.11.1; the #27/#28 mission used v1.11.0; the #15/#25 mission used v1.10.0; the #14 mission used v1.9.0, and earlier missions v1.8.3 plus inherited contributor fix 76c646d). Kent explicitly approved private ROption metadata and targetv1.9.0: existing signatures/keyed callers remain, but external positional ROption literals break and require keyed migration. Adding an exported identifier needs a plan justification and means a minor release.
4. **Keep `LICENSE`** (MIT, Teambition). Add a short NOTICE in the README saying this is a modified copy.
5. **Design guardrails (Kent's standing rule):**
   - Fix realistic failure modes. Do not build mechanisms for exotic cases.
   - Every finding states its chain of conditions and how likely it is.
   - Anything that can crash or hang a service on accepted input is in scope. Rare cosmetic oddities are known limits.
   - Prefer the smallest fix at the root cause over new machinery.
6. **No silent workarounds of spec-kitty faults (Kent, 2026-12-31, kentonium3/kg-automation#1285).** Capture the exact command, output and state before any workaround touches it, diagnose the cause, check the workaround register and upstream, then apply a safe workaround (one you work out yourself counts), record it, and continue. A safe workaround loses no work, leaves the mission recoverable, never bypasses a review, CI, acceptance or merge gate, never records a verdict that was not earned, and never circumvents a permission denial or guard. Stop for Kent only on material loss of work. Upstream drafts are parked for Kent's review in kg-automation's `docs/diagnostics/spec-kitty-drafts/`, never posted directly. The rule is `kentonium3/kg-automation` `.agents/rules/cross-repo-standing-rules.md` § "Spec-kitty workflow faults".
7. **Implementer and reviewer must be different models.** Record which model implemented and which reviewed each work package, with the date. A review by the implementing model is a degraded check; say so in the review record.

## Setup: kittify, then run missions

The machine's spec-kitty is the open-kitty release `v4.0.0rc9` at `5876f31f3` (Python CLI, uv tool install from the open-kitty package index, installed 2026-12-17 on all three machines; on release day the tag identifies the build, and the program lead verified it file by file). The v1.13.0 missions ran on `0f655dced`, earlier missions on `538f41cfc` and before that `1a0c8b467`. The v1.14.0 and v1.15.0 missions ran on `5876f31f3`. Identify the build by SHA, not by version string. Prefix spec-kitty commands with `SPEC_KITTY_NO_UPGRADE_CHECK=1`.

```bash
cd ~/repos/rrule-go
git switch -c kittify
SPEC_KITTY_NO_UPGRADE_CHECK=1 spec-kitty init --ai codex --non-interactive
# Charter: run the charter interview and keep it small: a Go library, a test-first
# discipline, no new dependencies, API compatibility.
```

In a `single_branch` mission, every file outside `kitty-specs/<mission>/` and `.kittify/` (for example an issue brief under `docs/issues/`) must land on the target branch before the work packages start. `spec-kitty consolidate` refuses a commit on the mission branch that no work package's review window covers (`LANE_MOVED_AFTER_APPROVAL`; measured on `538f41cfc`, 2026-12-08).

Commit the kittified scaffolding on `kittify`, merge it to `main` when Kent agrees, then create missions with `$spec-kitty-specify`. The arc is specify → plan → tasks → analyze → implement/review → accept → consolidate.

### Installed-build configuration notes

Measured on build `1a0c8b467`; rechecked on `538f41cfc` on 2026-12-07 where noted. `.kittify/charter/activation.yaml` owns activation lists;
putting them in `charter.yaml` does not configure the active ledger. Explicitly
set `languages: [go]` in `.kittify/config.yaml`; the interview language recognizer
does not infer Go from prose. Project rules use `directives: {directives: [...]}`
in the schema-version `2.0.0` charter. Validate the charter model and runtime rule
loading as well as CLI generation: generation alone does not prove valid policy.
The acceptance-test-first tactic references Python/TypeScript mutation toolguides;
these are correctly scope-filtered for Go and do not require adding those tools.
On `538f41cfc` (2026-12-07): `charter generate` still leaves the authored sections
byte-identical and stages `charter.md`/`charter.yaml` itself; `charter context` merges the
`RRULE-*` directives and reports `stack=go`. `charter validate` takes a path and checks
doctrine artifacts (`spec-kitty charter validate .kittify/charter`), not `charter.yaml`.


### Missions so far

This list is history. Current scope: 1.x is in maintenance (bug and denial-of-service fixes only), and 2.x milestones in ROADMAP.md start only when Kent opens them, each as a full mission (Kent, 2026-12-21).

1. **Iterator panics** (`docs/issues/01-iterator-panics.md`, issue #4). Three panics on input that `StrToRRule`/`NewRRule` accept: a BYDAY ordinal outside the month, a BYEASTER offset outside the year mask, and INTERVAL overflow. Include a fuzz test over the BY* domains and INTERVAL.
2. **Unreachable sub-daily BY-list hang** (`docs/issues/02-unreachable-byset-hang.md`, issue #5). HOURLY, MINUTELY and SECONDLY rules whose BYHOUR/BYMINUTE/BYSECOND can't be reached at the INTERVAL loop forever, even with UNTIL set.
3. *(Optional, Kent decides)* **UNTIL does not stop a never-matching scan** (`docs/issues/03-until-scan.md`, issue #6). This is a performance limit, not a crash.
4. **Adoption in Vikunja** (`docs/issues/04-vikunja-adoption.md`). Done 2026-10-25: Vikunja PR #3071 uses v1.8.3 through a `replace`.
5. **Teambition backlog** (`docs/runbooks/teambition-backlog.md`). Done; released in v1.9.0. One mission covering public issues kentonium3/rrule-go#5 (sub-daily DST, P1) and #6 (floating UNTIL, P2), one WP each. Contributor#7 fix76c646d is inherited baseline, not assessed or extended. Kent approved private ROption parse metadata with external positional-literal break and targetv1.9.0; keyed callers/signatures remain. Briefs: `docs/issues/05-07`. Teambition PRs #66 and #68 are prior art with probed defects; reuse ideas, don't trust them.
6. **DST gap per Erratum 4271** (`docs/issues/08-dst-gap-erratum.md`, public kentonium3/rrule-go#14). Done; released in v1.10.0 on 2026-12-07 (Kent chose this rule on 2026-12-07). An instance at a nonexistent local time is interpreted per RFC 5545 §3.3.5 and counted, reversing v1.9.0's skip. One WP; target v1.10.0; golden baseline v1.9.0.
7. **Parser conformance** (`docs/issues/09-parser-conformance.md`, public kentonium3/rrule-go#15 and #25). Done; released in v1.11.0 on 2026-12-07. Reject the rule forms RFC 5545 §3.3.10 forbids by default, with an explicit lenient opt-out for stored rules; set parsing reports the cause of an invalid RRULE. Golden baseline v1.10.0.
8. **Crashes and races** (`docs/issues/10-crashes-and-races.md`, public kentonium3/rrule-go#27 and #28). Done; released in v1.11.1 on 2026-12-07. A year-0 DTSTART iterates for every frequency (MONTHLY and WEEKLY panicked, YEARLY skipped year 0), and iterating one `Set` or `RRule` concurrently is race-free. Golden baseline v1.11.0.
9. **Calendar-text interoperability** (`docs/issues/12-calendar-text-interop.md`, public milestone 1.12.0). Done; released in v1.12.0 on 2026-12-12. Rule and set text is read as RFC 5545 content lines, `Parser.Resolver` maps TZIDs Go cannot load, DATE RDATE/EXDATE stay DATE, and DATE-DTSTART time parts and `BYSECOND=60` follow the RFC in both modes. Golden baseline v1.11.1.
10. **ASCII-only case folding and RRULE without a colon** (`docs/issues/13-ascii-case-fold.md`, found by the Vikunja maintainers' v1.12.0 upgrade review). Done; released in v1.12.1 on 2026-12-12 as a kitty-light patch (Kent approved it and chose the no-colon rule on 2026-12-12). Names and values fold ASCII letters only. Single-rule text whose RRULE line has no colon fails with `wrong format` again, as in v1.11.1. Default set parsing rejects such a line as non-conforming; Lenient keeps the earlier reading. Golden baseline v1.12.0.
11. **Period buffering** (`docs/issues/14-period-buffer.md`, security advisory GHSA-3v97-p5xq-873w). Done; released in v1.12.2 on 2026-12-15 as a kitty-light patch (Kent approved the vehicle as an explicit exception to the security rung on 2026-12-15). One `Next` no longer builds a whole period of a dense rule. Developed privately and landed through the advisory's temporary fork; the brief records the CI and ruleset steps that needs. Golden baseline v1.12.1.
12. **Everyday queries, safe copies and stopping an evaluation** (outcome `docs/outcomes/v1.13.0.md`; briefs `docs/issues/15` to `19`; public milestone 1.13.0). Done; released in v1.13.0 on 2026-12-16. Four full missions (M1 #38 cancellation, M2 #46 UNTIL in every zone, M3 #42 to #44 AfterN/Count/Contains, M4 #45 Clone), community fix #48 (rrule-go#49), and a kitty-light patch for CodeRabbit's release-review findings (brief 19). Golden baseline v1.12.2.
13. **RDATE periods, gap and fold times, and queries near their window** (briefs `docs/issues/21`, `23` and `24`; public milestone 1.14.0). Done; released in v1.14.0 on 2026-12-19. Two full missions (`rdate-period`: #58 gap/fold resolution and #56 RDATE VALUE=PERIOD; `between-near-window`: #41 positioned Between/After/AfterN/Contains, 154× to 3,150× faster at 20 years with identical results) and a kitty-light patch for #61 (BYEASTER before year 0). Golden baseline v1.13.0.
14. **VTIMEZONE** (brief `docs/issues/25-vtimezone.md`; public milestone 1.15.0, #64). Done; released in v1.15.0 on 2026-12-20. Calendar text is read by component and VTIMEZONE definitions resolve their TZIDs (RFC 5545 section 3.6.5); one exported addition, `ParseVTimezone`. This completed RFC 5545 support. Golden baseline v1.14.0.

## Working conventions

- **Changelog.** User-facing changes include a consumer-focused entry in root
  `CHANGELOG.md` under Unreleased, or explain why none is needed. Use public issue
  links and migration instructions; keep private mission IDs/evidence out of the
  candidate public notes. Run `go run ./tools/changelog check`. The dev → public
  handoff and release reconciliation are in
  `docs/runbooks/changelog-flow.md`. Private implementation is not proof of public
  availability; public tags remain the released-version authority.
- **Tests.** Plain Go: `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .`. Fuzz with `go test -run=^$ -fuzz=FuzzX -fuzztime=60s`. A new test must fail on the unfixed code first (red, then green).
- **Reproductions.** `docs/repro/*/main.go` are `//go:build ignore` programs that import this module, so they run against the local code: `go run ./docs/repro/01-iterator-panics/main.go`. `out-v1.8.2.txt` beside each shows the unfixed output. `02-unreachable-byset-hang` times each case out at 10 s.
- **Go version.** `go.mod` says `go 1.16`. Kent authorizes a minimum-version increase if needed for fuzzing; choose and justify the version during mission planning. The machine has Go 1.27 through mise.
- **Commits.** Conventional Commits, scoped `git add`, never force-push, never `git stash`.


<!-- spec-kitty:orientation -->
**Spec Kitty v4.0.0rc9** - project: rrule-go (healthy)

Two usage patterns:
- **Full mission** (spec -> plan -> tasks -> implement -> review -> merge):
  trigger: "spec out", "create a mission", "write a spec", "plan this"
  -> run `/spec-kitty.specify` (slash-command agents), `$spec-kitty-specify` (codex), `/skill:spec-kitty-specify` (pi) or `/spec-kitty-specify` (antigravity, letta, vibe)
- **Lightweight dispatch** (ad-hoc fix, question, or advice - no mission created):
  trigger: "hey spec kitty", "use spec kitty to", "spec kitty <anything>"
  -> **ALWAYS run `spec-kitty dispatch "<request verbatim>"` - do NOT answer directly.**
  If you know the right profile, pass it to skip routing:
  `spec-kitty dispatch "<request verbatim>" --profile <profile-id>`
  Reason: `spec-kitty dispatch` loads governance context, routes the request,
  and opens the Op. Skipping it produces ungoverned, untracked responses.
  After finishing the work, close the Op with the command printed in the capsule
  (`spec-kitty profile-invocation complete --invocation-id <id> --outcome <done|failed|abandoned>`).
<!-- /spec-kitty:orientation -->
