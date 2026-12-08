# 11: Publish the feature comparison

Vehicle: kitty-light (Kent chose option (a), 2026-12-08). The change adds tooling and documentation only; library code is untouched.

## Goal

Visitors to `kentonium3/rrule-go` can see one comparison of recurrence features with three columns: RFC 5545, python-dateutil and rrule-go. Each rrule-go gap names the milestone that covers it. The comparison serves as the roadmap's feature view.

It appears in two forms, generated from one data file:

1. `docs/features.md`, a markdown table GitHub renders for every visitor. The README and ROADMAP link to it.
2. An interactive page on GitHub Pages (`https://kentonium3.github.io/rrule-go/`). It has coverage tallies and filters for "rrule-go gaps" and "RFC gaps only".

## Design

- **Source of truth:** `docs/features.json`. It holds a version header (the libraries and versions compared, and the date the rows were checked) and an ordered list of sections. Each row has:
  - the feature name and an optional detail;
  - `kind`: one of `rfc` (the RFC requires or allows it), `rfc-other` (removed, undefined, or in another RFC), `extension` (an rrule-go or dateutil extension), or `api` (library API outside the RFC);
  - the RFC text;
  - a `{status, note}` pair for each library. Status is `yes`, `partial`, `no` or `na`;
  - `planned`: a milestone key from the header (`1.12.0`, `1.13.0`, `2.0.0`), `exploratory`, or `none`.

  The kind is stored explicitly rather than inferred from the RFC text, which the prototype did with a regex.
- **Generator:** `tools/features`, a Go program that uses only the standard library and builds with Go 1.16, like `tools/changelog`.
  - `go run ./tools/features generate` writes `docs/features.md`.
  - `go run ./tools/features check` fails if the data is invalid or `docs/features.md` is stale.
  - `go run ./tools/features html -o DIR` writes `DIR/index.html`. The HTML is built in CI and not committed, so only one generated file can drift.
- **Validation** (in `check` and `generate`):
  - known statuses, kinds and milestone keys, with every milestone defined in the header;
  - no duplicate feature names, and no empty section;
  - a rrule-go `no` or `partial` must have `planned` set, and `none` counts as set;
  - a rrule-go `yes` must not have `planned`.
- **HTML:** rendered with `html/template`, so every value is escaped. The page is self-contained, with no external fonts, scripts or requests. All rows are in the HTML, so it reads fully without JavaScript. A small inline script adds the filters. Tallies are computed in Go.
- **Markdown:** one table per section, with columns Feature | RFC 5545 | python-dateutil | rrule-go | Planned. Status is spelled out in words ("Yes", "Partial", "No", "n/a") followed by the note. There are no emoji. Planned milestones link to the public milestone pages. A header states the versions compared and the check date, and links to the Pages copy.
- **CI:**
  - `.github/workflows/changelog.yml` gains a `go test ./tools/features` step and a `go run ./tools/features check` step. That is the existing docs-tooling job, and Go 1.16 checks the build floor.
  - The new `.github/workflows/pages.yml` runs on pushes to `main` that touch `docs/features.json` or `tools/features/**`, and on `workflow_dispatch`. It builds the HTML and deploys it with `actions/upload-pages-artifact@v5` and `actions/deploy-pages@v5`. `actions/configure-pages` is not needed, because the page uses no base path. It needs `pages: write` and `id-token: write`, and runs only when `github.repository == 'kentonium3/rrule-go'`, so the dev repository never deploys.
- **Runbook:** `docs/runbooks/features.md` explains when to update the data: any release that changes a row, and any roadmap change. It also says how to re-check the dateutil column and how to regenerate. The prototype's probe scripts are summarized as a reproducible procedure, not committed as evidence.

## Changes from the post-plan review (Codex, 2026-12-08)

The review is recorded in `docs/validation/feature-matrix-post-plan-review.md`. Codex found 12 issues and gave the verdict "proceed with changes". Each is resolved as follows:

1. **Deploy guard.** Deployment runs only when `github.repository == 'kentonium3/rrule-go'` and `github.ref == 'refs/heads/main'`, through the `github-pages` environment.
2. **Setup and permissions.** The runbook states the one-time setup: Settings → Pages → Source: GitHub Actions. The build job has `contents: read`. The deploy job adds `pages: write` and `id-token: write`, depends on the build, and declares the environment URL.
3. **Validate before deploying.** The Pages build job runs `go test ./tools/features` and `check` before it builds and uploads. Deploys are serialized with `concurrency: pages` and `cancel-in-progress: false`.
4. **Markdown escaping.**
   - Validation rejects line breaks in any field.
   - The markdown writer escapes `\ | < > & * _ [ ] ` + "`" + ` #`, so data is always plain text.
   - Milestone links are built from validated keys.
   - Both formats are tested with adversarial text.
5. **Tally definitions.**
   - A *gap* is a row where rrule-go is `no` or `partial`; an *RFC gap* is a gap with `kind: rfc`.
   - Tallies count listed features by status, for `rfc` rows and for all other rows. They are labelled as counts of listed features, not a conformance percentage.
   - `na` is shown as its own segment and is not counted as supported.
6. **Evidence.**
   - The probe programs are committed as `tools/features/probe/probe.go` (`//go:build ignore`, following the repro convention) and `probe.py`, beside the tool, so they ship with the public port. The public repository has no `docs/repro`. The runbook gives exact commands and package versions.
   - A row whose conclusion comes from reading source rather than running code carries `basis: source`, which is rendered visibly.
   - `na` means "not applicable" only.
7. **Strict loader.** One loader serves every command. It:
   - rejects unknown fields and trailing data;
   - requires nonblank, trimmed names and header fields, and a `YYYY-MM-DD` check date;
   - enforces the planning truth table: rrule-go `yes` or `na` forbids `planned`, and `no` or `partial` requires it.
8. **Planning notes.** An optional `planNote` (for example "design decision pending") keeps the prototype's "(design)" distinction. `exploratory` and `none` get explained labels.
9. **Staleness.** The check compares the committed markdown byte for byte against a deterministic regeneration, with no timestamps and no map iteration. Tests change a rendered field.
10. **Triggers and build check.** The Pages path filter includes `.github/workflows/pages.yml`. The existing Go 1.16 job also runs `html -o` into a temporary directory. The commands follow `tools/changelog`'s `run(args, stdout, stderr)` pattern, using only APIs available in Go 1.16.
11. **Drift.**
   - The narrative summary is generated from the data: gaps grouped by milestone, and the rows where rrule-go goes further than dateutil. No prose is maintained separately.
   - The release step in `docs/runbooks/changelog-flow.md` gains a matrix review.
   - The header names the compared release, so unreleased dev work is not implied.
12. **No-JavaScript and accessibility.**
   - Go emits the mobile cell labels (`data-l`).
   - Table headers stay in place for screen readers.
   - Filter controls start `hidden` and are shown by the script.
   - An empty filter result shows a message.
   - The page makes no external requests: no preconnect links, CSS `url()`, `src` or stylesheet links to other hosts.

## Content rules

- Rows were checked on 2026-12-08 against python-dateutil 4.0.0 and rrule-go v1.11.1 with the committed probes. Rule-behaviour rows ran the same input through both libraries. API rows called the dateutil API, or confirmed that rrule-go has no such identifier in `go doc -all`. Rows concluded from source carry `basis: source`.
- Statements about dateutil are neutral and reproducible: behaviour, version and input, with no judgement. For example: "A quoted TZID is dropped; times are returned without a zone (dateutil 4.0.0)."
- Public copy (the markdown, page text, README and ROADMAP links) needs Kent's exact-copy sign-off before the public port (AGENTS.md hard rule 1).

## Acceptance

1. `go test ./tools/features` covers:
   - validation, with each rule red on a bad fixture;
   - markdown and HTML rendering;
   - escaping, where a `<script>` in a note comes out inert;
   - stale detection.
2. `go run ./tools/features check` passes on the committed files. It fails after any change to a rendered field in `docs/features.json` until the markdown is regenerated, and it ignores whitespace-only JSON edits.
3. The HTML builds under Go 1.16 and has no external URLs except links: no `src=` or stylesheet `href` to another host.
4. The table content matches the reviewed prototype, row for row. Any wording change is listed in the PR.
5. `go vet ./...`, `gofmt -l .` and `go test ./...` pass. The library is unchanged.
6. Reviews: a post-plan review of this note, then pre-merge reviews by Codex and a different-model Claude reviewer.

## Out of scope

Automated verification of the matrix against live library behaviour, a docs-site framework (doc-kitty was considered and judged too heavy, D13), and a CHANGELOG entry: the library itself does not change.
