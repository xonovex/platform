---
type: Workflow Decision
schema: workflow/decision/1
title: An acceptance of a failed criterion is a key on a decision
description: A settled decision lists the work item criteria it accepts as failed or blocked in an accepts key, and status and the viewer show those criteria as accepted instead of needing a person.
generated: {by: settling-questions/7.0.0, at: 2026-11-27T13:27:03Z}
verified: {by: human:deorder, at: 2026-11-27T13:27:03Z}
state: settled
depends_on:
  - decisions/all-follow-ups-here-jeil
sources:
  - id: attention
    resource: xonovex-platform@e92ac56d:packages/tooling/cli/agent-cli-go/internal/workflow/snapshot/attention.go
    title: Attention list of the Snapshot
  - id: proof
    resource: xonovex-platform@e92ac56d:packages/library/shared-workflow-go/pkg/progress/proof.go
    title: Outcome of a verdict
  - id: kept
    resource: xonovex-platform@e92ac56d:plans/workflow-view/decisions/baselines-failure-kept-2bel.md
    title: The cost failure of the evaluation baselines stays on record
answers: []
---

# Decision

When a settled decision that is not deprecated and that a person verified lists a work item and one of its criteria in its `accepts` key, and the latest verdict of that work item gives that criterion `fail` or `blocked`, both checkers shall accept the key only when the work item and the criterion exist, `workflow status` and the viewer shall show the criterion and its work item as accepted with the failed result still visible, and the attention list shall leave the criterion out; superseding the decision withdraws the acceptance, and only **settling-questions** writes the key.

# Reason

The attention list and the outcome of a verdict read only the results of the verdict,[^attention][^proof] so an accepted failure still shows as needing a person; a verdict is written by an independent agent and replaced on every rerun, while a decision is append-only and carries the operator's verification, and the one acceptance that matters today is already a decision.[^kept]

# Options considered

| Option                                        | Gains                                                                         | Costs                                                                                               |
| --------------------------------------------- | ----------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- |
| A. An accepts key on a decision (chosen)      | Reuses the verified trust and the append-only rule; supersession withdraws it | A new key in the shared schema, both checkers, the parity suite and the viewer; it outlives a rerun |
| B. An accepted key on the verdict result      | Sits next to the failure it accepts                                           | An agent-written file carries a person's call; every rerun drops it                                 |
| C. An accepted key on the work item criterion | Read where the criterion is defined                                           | A definition change for a result; the work file needs a new confirmation                            |
| D. A new acceptance document type             | A clear owner and name                                                        | A new type, schema and owner skill for what a decision already records                              |

[^attention]: Attention list of the Snapshot, lines 55 to 61

[^proof]: Outcome of a verdict, lines 91 to 103

[^kept]: The cost failure of the evaluation baselines stays on record
