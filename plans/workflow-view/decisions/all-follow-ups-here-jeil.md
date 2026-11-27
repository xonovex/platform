---
type: Workflow Decision
schema: workflow/decision/1
title: Typed acceptances and the fixture intent in this change
description: This change also delivers the typed record of an operator's acceptance and the recorded intent of evaluation fixtures without generated files before it is closed.
generated: {by: settling-questions/7.0.0, at: 2026-11-27T13:20:58Z}
verified: {by: human:deorder, at: 2026-11-27T13:20:58Z}
state: settled
supersedes:
  - decisions/follow-up-scope-lkvj
depends_on: []
sources:
  - id: closeout
    resource: xonovex-platform@e92ac56d:plans/workflow-view/close-out.md
    title: Close-out of the workflow viewer
  - id: attention
    resource: xonovex-platform@e92ac56d:packages/tooling/cli/agent-cli-go/internal/workflow/snapshot/attention.go
    title: Attention list of the Snapshot
answers: []
---

# Decision

When the close-out of this change lists an open decision or a seed in its register, this change shall settle that decision and deliver the work it decides before it is closed, so the typed record of an operator's acceptance and the recorded intent of evaluation fixtures without generated files are settled and built in this change and no register entry is moved to a new one.

# Reason

The close-out leaves two decisions open with no change to carry them,[^closeout] and the attention list of the Snapshot still lists every failed or blocked criterion as needing a person even when the operator accepted it,[^attention] so the viewer shows a false need until the acceptance is typed; the operator chose to finish the plan in one change over a close-out with open entries.

# Options considered

| Option                                                          | Gains                                                                   | Costs                                                                      |
| --------------------------------------------------------------- | ----------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| A. All follow-ups in this change (chosen)                       | The close-out has no open entry; the viewer stops listing accepted work | A new key type in both checkers; paid runs if fixtures change              |
| B. The run-in-progress fix here, the rest in a new one (before) | This change closes now                                                  | Two decisions stay open with no change to carry them; the false need stays |

[^closeout]: Close-out of the workflow viewer, the decision register

[^attention]: Attention list of the Snapshot, lines 55 to 61
