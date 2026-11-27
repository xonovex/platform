---
type: Workflow Decision
schema: workflow/decision/1
title: The cost failure of the evaluation baselines stays on record
description: Work item skill-eval-baselines-g2wf keeps its failed cost criterion as an accepted failure and is not deprecated.
generated: {by: settling-questions/7.0.0, at: 2026-11-27T11:28:48Z}
verified: {by: human:deorder, at: 2026-11-27T11:28:48Z}
state: settled
status: deprecated
superseded_by: decisions/baselines-failure-accepted-l3bv
depends_on:
  - decisions/follow-up-scope-lkvj
sources:
  - id: verdict
    resource: xonovex-platform@c88a991e:plans/workflow-view/verdicts/skill-eval-baselines-g2wf.md
    title: Verdict for the evaluation baselines
answers: []
---

# Decision

When the close-out of this change reports work item skill-eval-baselines-g2wf, it shall report criterion c2 as a failure the operator accepted, and the work item shall stay in the plan, neither deprecated nor redefined.

# Reason

Criterion c2 failed because the cost of some cases of the paid runs went over the caps of their evaluation tasks,[^verdict] which no later run can change, and the operator chose a record that stays true about the money spent over a status with no failing item.

# Options considered

| Option                                                     | Gains                                       | Costs                                                               |
| ---------------------------------------------------------- | ------------------------------------------- | ------------------------------------------------------------------- |
| A. Keep the accepted failure (chosen)                      | The record stays true about the spent money | The status keeps one failing item                                   |
| B. Deprecate the item for work/pooled-eval-comparison-qjqz | The status shows no failing item            | The cost overrun no longer shows as a failure; a dependency changes |

[^verdict]: Verdict for the evaluation baselines, criterion c2
