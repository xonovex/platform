---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the run-in-progress mark
description: The Snapshot marks a run in progress only after a bundle file changed between two reads of the server and clears the mark at a newer log entry, so a fresh checkout shows no mark.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-27T11:41:30Z}
work: work/run-in-progress-mark-zesa
worktree: ../xonovex-platform-feature-run-in-progress-mark-zesa
branch: xonovex-platform/feature/run-in-progress-mark-zesa
tasks:
  - id: rule
    concern: snapshot rule
    summary: Replaced the comparison of file times with the latest log entry by a pure fold over two reads, which keeps the file times of each read on the Bundle and the start of the run in RunSince, and rewrote the unit tests of the Snapshot for a bundle and a family.
  - id: server
    concern: server integration test
    summary: Added an integration test of workflow serve on a fresh copy of a fixture bundle, with a shared helper for the event stream that the twenty-bundle test now uses too.
decision_notes:
  - decision: decisions/run-in-progress-signal-3inw
    location: packages/tooling/cli/agent-cli-go/internal/workflow/snapshot/snapshot.go:162
    note: The fold reads the same bundle of the previous Snapshot, so the first read of a bundle never marks a run.
  - decision: decisions/run-in-progress-signal-3inw
    location: packages/tooling/cli/agent-cli-go/internal/workflow/snapshot/run.go:22
    note: A removed file changed at the instant of the previous read, the earliest instant the removal can have, so the log entry that ends the run always clears the mark.
  - decision: decisions/run-in-progress-signal-3inw
    location: packages/tooling/cli/agent-cli-go/internal/workflow/snapshot/run.go:53
    note: The kept start is cleared before a new change is taken, so a read that sees both a newer log entry and a later change keeps a run in progress.
checks:
  - command: nix develop --offline --command bash -c 'npx moon run agent-cli-go:ci-check --force'
    result: passed, 63 tasks
  - command: nix develop --offline --command bash -c 'npx moon run agent-cli-go:ci-integration --force'
    result: passed, 2 tasks; a first run together with ci-e2e in one moon exec failed once with text file busy, because both tasks rebuild dist/agent-cli at the same time
  - command: nix develop --offline --command bash -c 'npx moon exec agent-cli-go:ci-check agent-cli-go:ci-integration agent-cli-go:ci-e2e --force --on-failure continue'
    result: ci-e2e passed, 12 of 12 tests, and ci-check passed; go-integration failed in this run with text file busy and passed in the separate run above
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
  - criterion: c3
    result: met
---

# Summary

The viewer marks a run in progress only when it saw a document of the bundle change after the latest log entry, and drops the mark when a newer log entry appears. Choices that no decision covered: the file times of a read stay in an unexported field of the Bundle, so no page or golden output shows them, and `RunInProgress` became a method over `RunSince`, so the two cannot disagree.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                                                                                                                                  | State |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----- |
| `c1`      | `TestTheFirstReadOfABundleMarksNoRunWhateverItsFileTimes` in `snapshot/fold_test.go` folds a read with newer files and one with no log entry into an empty Snapshot                                                                                                       | met   |
| `c2`      | the fold tests of a change after the log, the latest change of a read, a removed file, a run kept until a newer log entry, a failing read with a kept view and one member of a family, and `TestSnapshotMarksARunInProgressWhenAFileChangesBetweenReads` with a fake host | met   |
| `c3`      | `TestTheViewerMarksARunInProgressFromAWrittenDocumentUntilANewerLogEntry` in `test/integration/serve_test.go` passes in the Nix shell, and fails under the old rule because a fresh copy shows the mark                                                                   | met   |

The self-check is not a validation.
