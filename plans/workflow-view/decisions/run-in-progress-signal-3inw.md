---
type: Workflow Decision
schema: workflow/decision/1
title: A run in progress is a change the server saw
description: The viewer marks a run in progress only when a bundle file changed between two reads of the server after the latest log entry, and clears the mark when a new log entry arrives.
generated: {by: settling-questions/7.0.0, at: 2026-11-27T11:27:12Z}
verified: {by: human:deorder, at: 2026-11-27T11:27:12Z}
state: settled
depends_on:
  - decisions/follow-up-scope-lkvj
sources:
  - id: view
    resource: xonovex-platform@c88a991e:packages/tooling/cli/agent-cli-go/internal/workflow/snapshot/view.go
    title: Run-in-progress rule of the Snapshot
  - id: fold
    resource: xonovex-platform@c88a991e:packages/tooling/cli/agent-cli-go/internal/workflow/snapshot/snapshot.go
    title: Fold of a read into the previous Snapshot
answers: []
---

# Decision

When a read of a bundle finds a file other than a log entry, `index.md` or `log.md` whose modification time differs from the previous read of the same bundle by the same server, and the latest log entry is older than that change, the Snapshot shall mark a run in progress, keep the mark on the reads that follow, and clear it when a log entry newer than the change appears; the first read of a bundle shall never mark one.

# Reason

The rule of the Snapshot compares file times with the latest log entry, and a clone or a checkout makes every file newer than its log, so every bundle shows the mark;[^view] each read already folds into the previous Snapshot, so a change between two reads is visible to the pure core without new input,[^fold] and the operator chose the signal that needs no change to the workflow skills.

# Options considered

| Option                               | Gains                                                     | Costs                                                                                                          |
| ------------------------------------ | --------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| A. Changes the server saw (chosen)   | No false mark after a checkout; a change of the core only | A run that was writing before the server started is unmarked until it writes again; a hand edit shows the mark |
| B. A recorded start of each run      | Exact, and survives a restart of the server               | Changes every workflow skill, both checkers and the schemas; a run that stops leaves a stale start             |
| C. Today's rule within a time window | A small change                                            | Still a false mark for the window after each checkout; a longer pause hides a real run                         |
| D. No mark                           | No false state                                            | The viewer no longer says that a run writes; the objective changes                                             |

[^view]: Run-in-progress rule of the Snapshot, lines 124 to 139

[^fold]: Fold of a read into the previous Snapshot, lines 150 to 164
