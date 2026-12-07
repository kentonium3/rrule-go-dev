# rrule-go project charter

RFC 5545 is normative in all cases. Preserve exported API signatures; change
behavior only as required by the RFC within issue acceptance scope, or to prevent
accepted input panics or hangs. Prove other occurrences and String() output
byte-identical to the released v1.9.0 with the golden comparison (Kent, 2026-12-07;
before v1.9.0 the baseline was v1.8.3 plus contributor fix 76c646d). Prefer small root-cause
fixes, no new dependencies, and state findings' conditions and likelihood.
Go 1.16 remains the minimum. An exported addition requires plan justification
and a minor release. Record RFC corrections and changes in spec and release notes.

The current mission covers public kentonium3/rrule-go issue #14 (Kent,
2026-12-07): follow verified RFC 5545 Erratum 4271. An instance at a nonexistent
local time is interpreted per section 3.3.5 (the offset before the gap) and is
counted, for every frequency; only invalid dates are ignored. This reverses the
skip behavior released in v1.9.0. One mission, one work package, target v1.10.0;
the release notes state the behavior change plainly. Brief:
docs/issues/08-dst-gap-erratum.md. Arc: specify, plan, independent post-plan
review, tasks, analyze, implement/review, accept, consolidate and integrated
final review. Vikunja adoption is separate.
Released in v1.9.0 (approved by Kent 2026-10-25): private ROption parse
metadata; signatures and keyed callers remain, but external positional ROption
literals break and migrate to keyed literals.

Regression tests must fail before fixes. Validate with tests, race tests, vet,
gofmt, 60 seconds of FuzzIterate and the v1.9.0 golden comparison. Each work
package requires different implementer and reviewer models; record both and
the date. Same-model checks are degraded.

The maintained library is kentonium3/rrule-go, which alone carries release tags,
issues and contributions. This development repository kentonium3/rrule-go-dev is
public since 2026-11-17 (private history is kept in a private archive) and holds
Spec Kitty records and development docs only; never commit content from private
systems or other private repositories here. Never push upstream. Public posting,
pushes to the library repo, PRs, tags and releases require Kent's approval of
exact copy. Messages require explicit authorization.
Preserve the MIT license and README modified-copy notice.

Use the autonomous D-3 fault protocol: preserve evidence before mutation,
diagnose, validate and record safe recovery. Stop on unsafe failures or genuine
scope decisions. Use scoped Conventional Commits, no issue-closing keywords,
no force-push or stash. Develop on scoped branches against main. Kent authorizes
merging the separate charter PR first, then delivery of the implementation as a
PR to main that must not be merged.

The runtime authority is charter.yaml. Supporting rules are AGENTS.md,
docs/CONTEXT.md and relevant issue briefs. Kent authorizes policy changes and
exceptions; keep this companion synchronized with the structured charter.
