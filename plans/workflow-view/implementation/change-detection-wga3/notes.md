---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the change detection port
description: agent-cli learns of bundle changes through a port with a watching adapter on fsnotify, a polling adapter that takes over when watching fails and polling only on Windows, in commit 9e8d933d.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T20:09:29Z}
work: work/change-detection-wga3
worktree: ../xonovex-platform-feature-change-detection-wga3
branch: xonovex-platform/feature/change-detection-wga3
tasks:
  - id: port
    concern: change port and selection
    summary: Added the port change.Detector, the Fallback that starts polling when watching fails and ForPlatform, which selects polling only on Windows and watching with the fallback on Linux and macOS.
  - id: adapters
    concern: watching and polling adapters
    summary: Added the watching adapter over a notifier port with a debounce and a watch for each new directory, the polling adapter that compares a fingerprint of the entries once a second, and osnotify, the only package that opens a real fsnotify watcher.
  - id: gates
    concern: tests and slow gates
    summary: Added unit tests with fake clocks and notifiers, including the watch and descriptor limits, and integration tests on a real disk for a new subdirectory, a rename, a family of twenty bundles and a lowered descriptor limit.
decision_notes:
  - decision: decisions/change-detection-pwxh
    location: packages/tooling/cli/agent-cli-go/internal/workflow/change/change.go:34
    note: The fallback logs one warning and starts polling, and the first report of polling covers what watching missed while it failed.
  - decision: decisions/change-detection-pwxh
    location: packages/tooling/cli/agent-cli-go/internal/workflow/change/polling/polling.go:20
    note: One interval on every platform keeps the selection a choice of adapter only.
  - decision: decisions/manual-slow-gates-lkqu
    location: packages/tooling/cli/agent-cli-go/internal/workflow/change/watching/watching.go:54
    note: The real watcher is reached only through the notifier port, so the limits are tested with fakes in ci-check and on a real disk only in the slow gate.
checks:
  - command: npx moon run agent-cli-go:ci-check --force
    result: passed, 63 tasks
  - command: npx moon run agent-cli-go:ci-integration --force
    result: passed on Linux, 2 tasks; a new subdirectory, a rename and a family of twenty bundles are reported in about 100 milliseconds
  - command: GOOS=darwin go build ./... and GOOS=windows go build ./... in packages/tooling/cli/agent-cli-go
    result: passed
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
  - criterion: c3
    result: met
---

# Summary

The server can learn of a change to any file of a bundle or a family on every platform agent-cli ships for; wiring the detector into the server belongs to work/workflow-serve-t6to. The slow gate ran on Linux only: the operator accepted the Linux run in place of the run on macOS ("Accept Linux only"), so the takeover of polling at the descriptor limit on macOS is shown by unit tests and not on a real disk. Choices that no decision covered: the port reports once when it begins and after each change, a burst is debounced for 100 milliseconds and at most 500, permission changes count as changes, an overflowing event queue rewatches the tree and reports a change, and the polling fingerprint hashes the path, type, size and modification time of each entry.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                                                       | State |
| --------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----- |
| `c1`      | `TestAFileWrittenInANewSubdirectoryIsReported` and `TestAFileReplacedByARenameIsReported` pass in the Linux slow gate; macOS accepted as not run                                               | met   |
| `c2`      | `TestAtTheWatchLimitPollingTakesOverAndReportsTheNextChange` and `TestAtTheDescriptorLimitForANewDirectoryPollingTakesOver` pass in ci-check; the twenty-bundle slow-gate test passes on Linux | met   |
| `c3`      | `TestWindowsOnlyPolls`, `TestWindowsPollsOnceASecondAndOpensNoWatcher` and `TestThePollingIntervalIsOneSecond` pass                                                                            | met   |
