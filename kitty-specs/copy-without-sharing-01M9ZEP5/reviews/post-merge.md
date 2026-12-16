# Post-merge review: copy-without-sharing

**Date**: 2026-12-16. **Reviewer**: Codex CLI 0.171.0, model gpt-6.1-sol, read-only sandbox, run
through the personal Codex home, without the review profile. A different vendor from the
implementer (Claude Opus 5.5, claude-opus-5-5).
**Scope**: the whole mission diff on `feat/copy-without-sharing` against `main` at `9537a8f`
(library, tests, repro, brief, CHANGELOG and mission records), for spec-to-code fidelity,
integration across WPs, Clone's correctness and concurrency claims, public-repo hygiene and the
consistency of the records.

**Verdict**: APPROVE, no blocker or major findings. By inspection, Clone copies all mutable
state, keeps the parsed forms and is safe alongside the current iterators; no prohibited
public-repo material or conflicting helpers. Codex did not rerun builds.

## Findings and dispositions

1. (minor) `TestCloneWhileIterating` orders every access with barriers, so `-race` never sees
   the clone used while an original's iterator runs, which NFR-002 asks for. **Fixed**:
   `TestCloneConcurrentWithIteration` runs four goroutines iterating the original (rule and set)
   in a loop while the test goroutine takes 20 clones, writes into their slices, calls their
   setters and iterates them, with nothing ordering the two sides. It passes under `-race`
   (three runs); with the `opts-shallow` mutant it reports a data race. The barrier test stays
   as the deterministic check.
2. (minor) `quickstart.md` and `tasks.md` give the mutant-runner command without its required
   `-work` flag. **Fixed** with dated corrections in both, pointing to the README.
3. (nit) The issue matrix kept placeholder titles and no repository. **Fixed**: both rows name
   `kentonium3/rrule-go` and the issues' titles. The acceptance matrix keeps the generator's
   template note ("TODO: replace with a real acceptance criterion") on each row, as M3's record
   does: the criteria are the spec's FRs, each row carries its evidence, and re-recording
   verdicts after consolidation was not worth the risk to closed workflow state.

## Gates after the fixes

`go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .` (empty), Go 1.16.15 and
the clone tests under `-race` pass.
