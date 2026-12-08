# Feature comparison

`docs/features.json` is the source of the feature comparison. Two outputs come from it:

- `docs/features.md`: generated and committed. CI fails if it is stale.
- The GitHub Pages site (`https://kentonium3.github.io/rrule-go/`): built by `.github/workflows/pages.yml` on public `main` and never committed.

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
- `tools/features/` (including `probe/`);
- `.github/workflows/pages.yml`;
- the three feature steps in `.github/workflows/changelog.yml`;
- the link in `docs/README.md`, and links in the public README and ROADMAP.
