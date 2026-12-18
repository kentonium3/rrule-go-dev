# 22: A roadmap page on the project site

**Requested by Kent, 2026-12-18:** give the roadmap a "pretty" page like the feature comparison, link it from the README as the comparison is, and list it in the public README's Documentation section.

**Vehicle:** kitty-light, chosen by the lead on 2026-12-18. The change is tooling and docs only, in one seam: `tools/features` and its Pages workflow. Its tests can fail before the change, and both review checkpoints run with Codex. No library code changes.

## Design (revised after Codex post-plan review 1, 2026-12-18)

The first design moved the roadmap into JSON. Codex rejected it (NO-GO) for four reasons:

- the existing links could not be kept;
- relative links would break on Pages;
- the link-security contract was underspecified;
- the release runbooks edit the Markdown.

This design keeps **ROADMAP.md as the hand-written source** and renders it.

1. **Source:** `ROADMAP.md` stays where it is, edited by hand as today. Dev gains a copy, so the tool and its tests run in both repositories. The public port carries it like any other shared doc.
2. **Renderer:** `go run ./tools/features html -o _site` also writes `_site/roadmap.html` from `ROADMAP.md`, using a strict Markdown subset parsed into tokens. The HTML writer renders only those tokens, through `html/template`, so every text and attribute value is escaped.
   - **Supported blocks:** `#`, `##` and `###` headings; paragraphs; `-` lists, one level deep; pipe tables with a header row; and `---` rules.
   - **Supported inline:** `**bold**`, `` `code` ``, `[label](url)` (a label may contain code, as in ``[`relativedelta`](url)``), and backslash escapes.
   - **Anything else fails `check`,** naming the line. That includes raw HTML, images, nested lists, blockquotes, fenced code and reference links. The roadmap uses none of them today.
3. **Links:** one validator, used at render time and by `check`.
   - **Absolute links** must be `https`, with no userinfo, no port, and a host on this list: `github.com` (path under `/kentonium3/rrule-go/` or `/dateutil/dateutil`), `dateutil.readthedocs.io`, `www.rfc-editor.org`, and `kentonium3.github.io` (path under `/rrule-go/`).
   - **Repository links** are relative paths with no scheme, no `//`, no backslash, no control or percent-encoded characters, and no `..` segment. Each must name a file that exists in the repository, with an optional `#fragment` of `[A-Za-z0-9._-]`. In HTML they are rewritten to `https://github.com/kentonium3/rrule-go/blob/main/<path>`. The Markdown keeps them relative.
   - **Paths, for both kinds:** the destination is parsed once. Backslashes, control characters and `.` or `..` path segments are rejected. Prefixes match whole path segments: `/dateutil/dateutil` matches that path or anything under `/dateutil/dateutil/`, but not `/dateutil/dateutil-evil`. The renderer emits the same parsed value it validated, with no later unescaping. Source-derived values stay ordinary strings, never `template.HTML` or `template.URL`.
   - **Every other destination fails:** `javascript:`, `data:`, `http:`, `//host`, `https://user@host`, a look-alike host such as `github.com.evil.example`, encoded traversal, and quotes or HTML in a URL.
4. **The page:** the comparison page's visual language, light and dark, with no JavaScript.
   - The "Milestones" table renders as cards, one per row. Each card keeps all four source columns (version with its milestone link, theme, planned content, status) as written; the renderer adds nothing and drops nothing.
   - Each card also lists the comparison rows `docs/features.json` plans for that milestone, linked to the comparison page by row anchor. The comparison page gains a stable `id` on each row, derived from the feature name and checked for uniqueness.
   - The other sections render as styled prose.
   - Both pages get a two-item nav: Feature comparison, Roadmap.
5. **Consistency check:** `check` fails if a milestone in `docs/features.json` (key and number) has no row in ROADMAP.md's Milestones table with the same version and `milestone/<number>` link, or if a row links a milestone number that `docs/features.json` gives a different key. The milestone title wording may differ. The comparison's 1.16.0 title stays "RSCALE and SKIP, on request", and the roadmap's theme column stays as written.
6. **Links in docs:**
   - The public README's Roadmap section links the page, with ROADMAP.md as the plain-text copy, mirroring the comparison.
   - The Documentation list gains "[Roadmap](https://kentonium3.github.io/rrule-go/roadmap.html) ([plain text](ROADMAP.md)): milestones, design-first items and how work is chosen".
   - `docs/README.md` links both pages. ROADMAP.md's intro links the page.
7. **Workflow and runbooks:**
   - `pages.yml` adds `ROADMAP.md` to its trigger paths.
   - `docs/runbooks/changelog-flow.md` (pre-tag checks and reconciliation) and `docs/runbooks/features.md` add a step: run `go run ./tools/features check` after editing ROADMAP.md, and reconcile ROADMAP.md between dev and public.

**Post-plan review record:** Codex, 2026-12-18. Round 1: NO-GO (JSON design). Round 2: NO-GO on three points (exact section names, the status column, and absolute-path normalization), all folded in above.

## Acceptance

Each item names its test. Tests fail before the change, except where noted.

- **Tokenizer and renderer** (`TestRoadmapRender`):
  - the current public ROADMAP.md renders with no error;
  - the rendered page has one card per Milestones row (1.14.0, 1.15.0, 1.16.0), each linking `milestone/8`, `milestone/9` and `milestone/10`;
  - every source heading renders as a section with its exact text, including "Needs design before scheduling", "Feedback" and "Released";
  - the "Not planned:" paragraph keeps its bold label;
  - the Exploratory table keeps every row;
  - each card shows its status ("Next", "Planned, design first", "When users ask for it"), and a fixture with a changed status shows the page follows the source;
  - literal `<script>`, quotes and `&` inside code, and inside code in a link label, render as text;
  - `docs/features.md` is rewritten to its `blob/main` URL;
  - the ``[`relativedelta`](…)`` label renders code inside the link.
- **Link validator** (`TestRoadmapLinks`):
  - accepts every link in the current ROADMAP.md;
  - rejects the negative fixtures in design item 3, plus `https://github.com/kentonium3/rrule-go/../../other/project`, `https://github.com/dateutil/dateutil-evil`, a missing repository file and a bad fragment;
  - checks that the renderer never emits an `href` that the validator rejected.
- **Unsupported Markdown** (`TestRoadmapUnsupported`): raw HTML, an image, a nested list and a fenced block each fail with the line number.
- **Consistency** (`TestRoadmapMilestones`): a features milestone missing from the table fails, a mismatched number fails, and the current files pass.
- **Comparison page:** row ids are unique, each card's comparison links resolve to an existing id, and the page is otherwise unchanged except for the nav (existing tests pass).
- **Command level:** `check` fails on each error class above, with a specific diagnostic and exit code. The red result must be that diagnostic, not a missing file or an undefined helper. Command fixtures gain matching roadmap data. `html -o` writes both pages. `TestCommittedFiles` reads ROADMAP.md from the repository root.
- **Manual check:** the page shows no horizontal scroll at 360 px wide, in light and dark. Screenshots are recorded in the PR.
- **Standard checks:** `go test ./tools/features`, `go vet`, `gofmt`, and Go 1.16.15.

## Not in scope

- Moving the roadmap into structured data. Revisit only if hand-editing the Markdown becomes error-prone.
- Pulling issue lists from GitHub at build time.
- Release notes, which stay in CHANGELOG.md and GitHub releases.
