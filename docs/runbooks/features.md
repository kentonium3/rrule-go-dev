# Feature comparison

`docs/features.json` is the source of the feature comparison. Two outputs come from it:

- `docs/features.md`: generated and committed. CI fails if it is stale.
- The GitHub Pages site (`https://kentonium3.github.io/rrule-go/`): built by `.github/workflows/pages.yml` on public `main` and never committed.

The same tool renders the hand-written `ROADMAP.md` as the site's second page, `roadmap.html`. ROADMAP.md stays the source: edit it by hand, never the page. Each row of its Milestones table becomes a card that lists the comparison rows planned for that milestone.

## When to update

- A release changes a row. Review the data before tagging, as `changelog-flow.md` says.
- The roadmap moves a gap to another milestone, or adds or removes a milestone. Milestone keys, numbers and titles live in the data's `milestones` list.
- python-dateutil releases a version that changes a row.

Edit the JSON, then:

```sh
go run ./tools/features generate   # rewrite docs/features.md
go run ./tools/features check      # validate and confirm it is current
go test ./tools/features
go run ./tools/features html -o /path/to/scratch   # optional local preview
```

Change `compared.checked` only after re-running both probes in [tools/features/probe](../../tools/features/probe/README.md). Change `compared.rrulego` only to a released version: the comparison describes what users can install, not unreleased work on dev.

## Roadmap page

After editing ROADMAP.md, run `go run ./tools/features check`. It fails, naming the line, when:

- the file uses Markdown outside the supported subset. Supported: `#`, `##` and `###` headings, paragraphs, `-` lists one level deep, pipe tables with a header and a `---` separator row, `---` rules, `**bold**`, `` `code` ``, `[label](url)` and backslash escapes. Raw HTML, images, nested lists, blockquotes, fenced code, reference links, single `*` or `_` emphasis, `~`, character references and bare URLs are rejected; escape a literal character with `\`.
- a link is not allowed. Absolute links must be `https`, with no userinfo, port or query, to `github.com` (under `/kentonium3/rrule-go` or `/dateutil/dateutil`), `dateutil.readthedocs.io`, `www.rfc-editor.org` or `kentonium3.github.io` (under `/rrule-go`). Relative links must name a file in the repository, with no `..`, `%` or backslash; the page rewrites them to their `blob/main` URL.
- the Milestones table does not match `docs/features.json`. Its header must be `Milestone | Theme | Planned content | Status`, each Milestone cell a single `[X.Y.Z](https://github.com/kentonium3/rrule-go/milestone/N)` link, and every milestone in the data needs a row with the same version and number. Titles may differ.

Comparison rows have stable anchors on the page, `#f-` plus the feature name in lower case with other characters as hyphens. The loader rejects two features that give the same anchor. Renaming a feature changes its anchor.

## Data rules

The loader rejects anything else.

| Field | Meaning |
| --- | --- |
| `kind` | `rfc`: RFC 5545 requires or allows it. `rfc-other`: removed, undefined, or from another RFC. `extension`: a non-RFC rule part. `api`: library API outside the RFC. |
| `status` | `yes`, `partial`, `no`, `na` (not applicable) |
| `basis` | `source` when a conclusion was read from source rather than run. It is shown on the page. |
| `planned` | Required when rrule-go is `no` or `partial`, and forbidden otherwise. A milestone key, `exploratory` (listed on the roadmap, not scheduled) or `none`. |
| `planNote` | Optional, such as "design decision pending". |

A *gap* is a row where rrule-go is `no` or `partial`; an *RFC gap* is a gap with `kind: rfc`. Tallies count listed features by status. They are not a conformance percentage.

Statements about python-dateutil describe its behaviour for a stated input and version. Keep them neutral and reproducible, and give both libraries the same input.

Text fields are plain text: the loader rejects line breaks and URLs, and the markdown writer escapes markdown syntax. `encoding/json` matches keys case-insensitively and keeps the last of duplicate keys; review JSON diffs for those.

## Pages setup (once, public repository)

Settings → Pages → Build and deployment → Source: **GitHub Actions**. The `github-pages` environment is created on the first deployment. Restrict it to `main` under Settings → Environments. The workflow deploys only from `main` of `kentonium3/rrule-go`, after the tests and `check` pass. Deploys are serialized.

## Public port

Port these files together, and confirm the public copies match dev:

- `docs/features.json` and `docs/features.md`;
- `ROADMAP.md`, which the public repository owns: reconcile it between dev and public, so both copies match after either changes, and run `go run ./tools/features check` in both;
- `tools/features/` (including `probe/`);
- `.github/workflows/pages.yml`;
- the three feature steps in `.github/workflows/changelog.yml`;
- the links in `docs/README.md`, and links in the public README and ROADMAP.
