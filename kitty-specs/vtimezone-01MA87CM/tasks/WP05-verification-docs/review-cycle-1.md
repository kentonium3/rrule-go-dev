---
affected_files: []
cycle_number: 1
mission_slug: vtimezone-01MA87CM
reproduction_command: spec-kitty agent tasks move-task WP05 --to approved --mission vtimezone-01MA87CM --agent codex
reviewed_at: '2026-12-20T04:17:32Z'
reviewer_agent: codex
wp_id: WP05
---

Approved by codex: approval:WP05

WP05 review: APPROVE (2026-12-20).
Implementer: Claude Opus 5.5 (subagent, 0851911..9aea0d7; lead follow-up 16096ea). Reviewer: Codex (OpenAI, codex exec read-only), 2026-12-20. Different vendor.

No blocking findings. Three minor issues remain:

1. **Minor — missing UTC-named PERIOD coverage.** [driver/main.go:249](docs/repro/25-vtimezone/driver/main.go#L249) restricts PERIOD cases to the three punctuated names, omitting the nonzero-offset `UTC` case required by T026/R-7. Add a baseline-compatible floating PERIOD parsed with `StrSliceToRRuleSetInLoc` and `time.FixedZone("UTC", 3600)`, asserting unchanged UTC conversion.

2. **Minor — error-prefix documentation is incomplete.** [limitations.md:206](docs/limitations.md#L206) and [usage.md:302](docs/usage.md#L302) promise `VTIMEZONE <tzid>:` for limit errors. Component-count and byte limits instead return `VTIMEZONE (line N):`, as shown at [vtimezone.go:164](vtimezone.go#L164) and [vtimezone.go:286](vtimezone.go#L286). Document both forms.

3. **Minor — feature comparison contradicts its stated baseline.** [features.md:7](docs/features.md#L7) says changes after v1.14.0 are excluded, while [features.md:59](docs/features.md#L59) marks v1.15.0 functionality supported. Distinguish candidate support from the released comparison, retaining the released-version authority.

The oracle generation and boundary comparisons are substantive; type-0 semantics are intentionally covered separately by the reference tests. Comparator expectations and doctored-output checks are meaningful. I found no new public-repository hygiene violations.

Validation: the existing candidate test binary passed the oracle—598 zones, 30,458 transitions, zero mismatches—and both fuzz seed suites. I inspected the recorded benchmark/gate evidence; I did not rebuild or repeat the 60-second fuzz campaigns under the read-only constraint. No files edited.

APPROVE

Minor 1: comparator 25 adds writer-utc-plus1-period and its reread (floating PERIOD read in FixedZone("UTC", 3600)); both unchanged from v1.14.0; 80 rows, PASS (16096ea). Minor 2: limitations.md and usage.md document the VTIMEZONE (line N): prefix for errors before the TZID is read (16096ea). Minor 3: no change in this WP. As in the 1.14.0 cycle (release reconciliation 115a043), the release step moves features.json compared.rrulego to the released version.

Known items for the lead after consolidation: tools/features TestRoadmapMilestones/mismatched_number hard-codes milestone 1.15.0 (rebase on 1.16.0, precedent 61527f8); NFR-003 parse geomean +4.49% from the one-line slice escaping in str.go strToROption (fix and re-measure).

Implementer evidence: oracle 598 zones, 30,458 changes, 0 mismatches (mutation 45,316); FuzzVTimezone 1.45M execs, FuzzComponents 2.37M execs, 60 s each, mutation proof; comparator 12 strict vs v1.14.0 0 differences, established PASS; dateutil differences classified (generic fromutc, pre-first-onset, X- property, Apia timedelta); Go 1.16.15 full go test passes except tools/features as above; race, vet, gofmt, 386 pass.
