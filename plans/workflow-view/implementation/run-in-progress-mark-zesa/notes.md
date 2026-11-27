---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the run-in-progress mark
description: The Snapshot marks a run in progress only after a bundle file changed between two reads of the server and clears the mark at a newer log entry, so a fresh checkout shows no mark.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-27T11:47:22Z}
work: work/run-in-progress-mark-zesa
worktree: ../xonovex-platform-feature-run-in-progress-mark-zesa
branch: xonovex-platform/feature/run-in-progress-mark-zesa
tasks:
  - id: rule
    concern: snapshot rule
    summary: Replaced the comparison of file times with the latest log entry by a pure fold over two reads, which keeps the file times of each read on the Bundle and the newest change that no log entry has followed in RunChange, and rewrote the unit tests of the Snapshot for a bundle and a family.
  - id: overlap
    concern: snapshot rule
    summary: After the first validation found that a log entry dated between two changes cleared the mark, the fold keeps the newest change instead of the first, with tests of overlapping changes and of a log entry in the same second; done directly by the supervisor.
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
    note: A newer change replaces the kept one before the log entry is compared, so the mark holds while any counted file is newer than the latest log entry, and a log entry of the same second as the newest change ends the run.
checks:
  - command: nix develop --offline --command bash -c 'npx moon run agent-cli-go:ci-check --force && npx moon run agent-cli-go:ci-integration --force && npx moon run agent-cli-go:ci-e2e --force'
    result: passed after the overlap fix; ci-check 63 tasks, ci-integration 2 tasks, ci-e2e 12 of 12 tests
  - command: nix develop --offline --command bash -c 'npx moon exec agent-cli-go:ci-check agent-cli-go:ci-integration agent-cli-go:ci-e2e --force --on-failure continue'
    result: before the overlap fix, go-integration failed once with text file busy, because two tasks rebuild dist/agent-cli at the same time, and passed when run alone
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
  - criterion: c3
    result: met
---

# Summary

The viewer marks a run in progress only when it saw a document of the bundle change after the latest log entry, and drops the mark when a newer log entry appears. Choices that no decision covered: the file times of a read stay in an unexported field of the Bundle, so no page or golden output shows them, and `RunInProgress` became a method over `RunChange`, so the two cannot disagree.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                                                                                                                                                                                       | State |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----- |
| `c1`      | `TestTheFirstReadOfABundleMarksNoRunWhateverItsFileTimes` in `snapshot/fold_test.go` folds a read with newer files and one with no log entry into an empty Snapshot                                                                                                                                                            | met   |
| `c2`      | the fold tests of a change after the log, the latest change of a read, a removed file, a run kept until a newer log entry, overlapping changes, a log entry of the same second, a failing read with a kept view and one member of a family, and `TestSnapshotMarksARunInProgressWhenAFileChangesBetweenReads` with a fake host | met   |
| `c3`      | `TestTheViewerMarksARunInProgressFromAWrittenDocumentUntilANewerLogEntry` in `test/integration/serve_test.go` passes in the Nix shell, and fails under the old rule because a fresh copy shows the mark                                                                                                                        | met   |

The self-check is not a validation.
