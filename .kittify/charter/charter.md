# rrule-go project charter

RFC 5545 is normative in all cases. Preserve exported API signatures; change
behavior only as required by the RFC within issue acceptance scope, or to prevent
accepted input panics or hangs. Prove other occurrences and String() output
byte-identical to the latest public release, v1.10.0, with the golden comparison
(baseline updated 2026-12-07 after its release; earlier missions used v1.9.0, and before that
v1.8.3 plus contributor fix 76c646d). Prefer small root-cause
fixes, no new dependencies, and state findings' conditions and likelihood.
Go 1.16 remains the minimum. An exported addition requires plan justification
and a minor release. Record RFC corrections and changes in spec and release notes.

The current mission covers public kentonium3/rrule-go issues #15 and #25 (Kent,
2026-12-07): reject, by default, rule forms RFC 5545 section 3.3.10 forbids, with
an error naming the rule part, plus an explicit lenient opt-out for loading and
migrating stored rules; set parsing reports and wraps the cause of an invalid
RRULE. The opt-out is an authorized exported addition; target v1.11.0. Under the
lenient option every accepted form matches v1.10.0 exactly. The release notes
list every newly rejected form. Released in v1.10.0: the Erratum 4271 gap rule
(#14). Brief: docs/issues/09-parser-conformance.md. Arc: specify, plan, independent post-plan
review, tasks, analyze, implement/review, accept, consolidate and integrated
final review. Vikunja adoption is separate.
Released in v1.9.0 (approved by Kent 2026-10-25): private ROption parse
metadata; signatures and keyed callers remain, but external positional ROption
literals break and migrate to keyed literals.

Regression tests must fail before fixes. Validate with tests, race tests, vet,
gofmt, 60 seconds of FuzzIterate and the v1.10.0 golden comparison. Each work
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
