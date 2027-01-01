# rrule-go project charter

RFC 5545 is normative in all cases. Preserve exported API signatures; change
behavior only as required by the RFC within issue acceptance scope, or to prevent
accepted input panics or hangs. Prove other occurrences and String() output
byte-identical to the latest public release, v1.14.0, with the golden comparison
(baseline updated 2026-12-19 after its release; earlier releases each used the
release before them, back to v1.9.0, and before that v1.8.3 plus contributor fix 76c646d). Prefer small root-cause
fixes, no new dependencies, and state findings' conditions and likelihood.
Go 1.16 remains the minimum. An exported addition requires plan justification
and a minor release. Record RFC corrections and changes in spec and release notes.

The current scope is milestone 1.15.0 (Kent, 2026-12-19; public #64): one
minor release and the last RFC 5545 gap, after which development pauses with
denial-of-service fixes still in scope. Its mission, vtimezone, reads VTIMEZONE
definitions (RFC 5545 section 3.6.5) and reads calendar text by component, per
docs/issues/25-vtimezone.md and Kent's decisions D-A to D-E, adding one exported
identifier, ParseVTimezone. Text with no BEGIN or END line stays byte-identical
to v1.14.0; only the brief's compatibility rows change. Later RFC gaps
follow the 1.x map in ROADMAP.md; 2.0 is unscheduled. Arc: specify, plan,
independent post-plan review, tasks, analyze, implement/review, accept,
consolidate and integrated final review. Vikunja adoption is separate; notify
the Vikunja lead of acceptance changes.
Released in v1.9.0 (approved by Kent 2026-10-25): private ROption parse
metadata; signatures and keyed callers remain, but external positional ROption
literals break and migrate to keyed literals.

Regression tests must fail before fixes. Validate with tests, race tests, vet,
gofmt, 60 seconds of the mission's fuzz targets and FuzzIterate, and the v1.14.0
golden comparison. Each work
package requires different implementer and reviewer models; record both and
the date. Same-model checks are degraded.

The maintained library is kentonium3/rrule-go, which alone carries release tags,
issues and contributions. This development repository kentonium3/rrule-go-dev is
public since 2026-11-17 (private history is kept in a private archive) and holds
Spec Kitty records and development docs only; never commit content from private
systems or other private repositories here. Never push upstream. Copy in
Kent's own repositories needs no copy review (Kent, 2026-12-15); copy in other
people's repositories, in forums, or stating a public policy change needs his
sign-off. Tags and releases follow his merge of the release PR. Messages require explicit authorization.
Preserve the MIT license and README modified-copy notice.

Handle Spec Kitty faults per AGENTS.md rule 6: preserve evidence before
mutation, diagnose, apply a safe recorded workaround and continue. Stop only on
material loss of work or genuine scope decisions. Use scoped Conventional Commits, no issue-closing keywords,
no force-push or stash. Develop on scoped branches against main. Kent merges the
separate charter PR first; each mission is then delivered as a PR to main that
its implementer must not merge.

The runtime authority is charter.yaml. Supporting rules are AGENTS.md,
docs/CONTEXT.md and relevant issue briefs. Kent authorizes policy changes and
exceptions; keep this companion synchronized with the structured charter.
