---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the library derivations
description: shared-workflow-go derives the proof state, the next step, the traces, the provenance and the activity of a bundle, and finds the FIXME notes and outlines of a body, in commit 1c7c611f.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T22:54:03Z}
work: work/library-derivations-grhm
worktree: ../xonovex-platform-feature-library-derivations-grhm
branch: xonovex-platform/feature/library-derivations-grhm
tasks:
  - id: derivations
    concern: derivations of the typed model
    summary: Added the proof state to pkg/progress and the packages next, trace, provenance, activity and body, each pure over the typed model and the values the caller gives, with the new import edges in the architecture table and coverage floors of 100 percent.
  - id: parity
    concern: parity and the stage record
    summary: Recorded the stage of every fixture item before the change, replayed the record in a unit test, and added integration tests that keep the record equal to the bundles on disk and the notes of pkg/body equal to plan-bundle.py fixme.
  - id: stage-record
    concern: stage record
    summary: Added the two plain-directory fixtures to the stage record, computed with the library before the proof change, in commit e4b30fcd, so the parity suite passes again on main.
decision_notes:
  - decision: decisions/unserved-operations-rfr2
    location: packages/library/shared-workflow-go/pkg/progress/proof.go:107
    note: A verdict whose two hash methods are none has no hash to compare, so its freshness is not checkable whatever hash the caller gives.
  - decision: decisions/change-proof-fp4h
    location: packages/library/shared-workflow-go/pkg/progress/proof.go:79
    note: A dependency counts as done on an independent passing verdict alone, because the preconditions of implementing-work-item do not ask for freshness; only Proven compares the hash.
  - decision: decisions/derivation-placement-wigl
    location: packages/library/shared-workflow-go/pkg/progress/proof.go:85
    note: The caller computes the hash and passes it in, so the library reads no disk and runs no version-control tool.
  - decision: decisions/fixme-marker-6vcd
    location: packages/library/shared-workflow-go/pkg/body/notes.go:70
    note: The note forms and the mentions that are not notes follow the marker rule of recording-handoff, kept equal to plan-bundle.py fixme by the parity test.
checks:
  - command: npx moon run shared-workflow-go:ci-check --force
    result: passed, 18 tasks; every new package at 100.0 percent coverage, module 99.6 percent
  - command: npx moon run shared-workflow-go:go-test-integration --force
    result: passed, 6 tasks; notes of 80 bundles, 79 bundles in parity, 71 bundles equal to the stage record
  - command: npx moon run agent-cli-go:ci-check
    result: passed, 63 tasks
  - command: git commit (pre-commit ci-check on the affected projects)
    result: passed after the stage record was formatted with prettier
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
  - criterion: c3
    result: met
  - criterion: c4
    result: met
  - criterion: c5
    result: met
  - criterion: c6
    result: met
---

# Summary

A Go consumer derives what the viewer shows from the typed model: whether an item is proven, the next workflow step and why, the open questions, page corrections, findings and notes, who wrote or confirmed each document, and the log activity of a file. Choices that no decision covered: a verdict without a pass for every criterion of the work item is incomplete, not passed; the order of the package rules is deprecated, no plan, no success criteria, no current items, a close-out, items in progress, then validation; a FIXME note is matched on its quoted text only; provenance has a standing for a confirmation older than the last change of the document; and the outline reads ATX headings only.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                          | State |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------- | ----- |
| `c1`      | `go test ./pkg/progress/...` passes over verdicts with git and none hash methods, matching and differing hashes and self-check sources            | met   |
| `c2`      | `go test ./pkg/next/...` passes over in-memory bundles, including a dependency without an independent passing verdict                             | met   |
| `c3`      | `go-test-arch` passes inside `shared-workflow-go:ci-check`, with the new edges in the import table                                                | met   |
| `c4`      | `TestStageOfEveryFixtureItemIsUnchanged` replays the record of 73 items taken before the change; the `Stage` code changed only in its doc comment | met   |
| `c5`      | `go test ./pkg/trace/...` passes over answered and unanswered questions and corrections                                                           | met   |
| `c6`      | `go test ./pkg/body/...` passes over each note form and mention, and the parity test equals `plan-bundle.py fixme` on 80 bundles                  | met   |
