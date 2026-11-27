---
type: Workflow Decision
schema: workflow/decision/1
title: The run-in-progress fix in this change, the rest in a new one
description: The false run-in-progress mark after a checkout is fixed in this change; typed acceptances and the intent of fixtures without generated files go to a new change.
generated: {by: settling-questions/7.0.0, at: 2026-11-27T11:25:24Z}
verified: {by: human:deorder, at: 2026-11-27T11:25:24Z}
state: settled
status: deprecated
superseded_by: decisions/all-follow-ups-here-jeil
depends_on: []
sources:
  - id: closeout
    resource: xonovex-platform@c2819e9e:plans/workflow-view/close-out.md
    title: Close-out of the workflow viewer
  - id: view
    resource: xonovex-platform@c88a991e:packages/tooling/cli/agent-cli-go/internal/workflow/snapshot/view.go
    title: Run-in-progress rule of the Snapshot
answers: []
---

# Decision

When the close-out of this change finds that the viewer marks a run in progress on a bundle no run writes to, this change shall fix that mark in a new work item before it is closed, and the typed record of an operator's acceptance and the recorded intent of evaluation fixtures without generated files shall go to a new change.

# Reason

The objective of the plan says the page marks a run in progress, and the rule of the Snapshot marks every bundle whose files are newer than its latest log entry, which every clone and checkout makes true,[^view] so the viewer shows a false state; the two other follow-ups improve what no success criterion of the plan asks for.[^closeout]

# Options considered

| Option                                                     | Gains                                       | Costs                                                           |
| ---------------------------------------------------------- | ------------------------------------------- | --------------------------------------------------------------- |
| A. The mark in this change, the rest in a new one (chosen) | The objective holds as written; no paid run | One more work item before the close-out                         |
| B. All three in this change                                | One change holds everything                 | Paid runs for new baselines and a new key type in both checkers |
| C. All three in a new change                               | This change closes now                      | The viewer ships with a false mark                              |

[^view]: Run-in-progress rule of the Snapshot, lines 124 to 139

[^closeout]: Close-out of the workflow viewer, the decision register
