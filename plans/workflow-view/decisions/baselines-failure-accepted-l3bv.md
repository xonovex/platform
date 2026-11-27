---
type: Workflow Decision
schema: workflow/decision/1
title: The cost failure of the evaluation baselines is an accepted failure
description: Work item skill-eval-baselines-g2wf keeps its failed cost criterion c2 on record as a typed acceptance and is not deprecated.
generated: {by: settling-questions/7.0.0, at: 2026-11-27T14:06:32Z}
verified: {by: human:deorder, at: 2026-11-27T14:06:32Z}
state: settled
supersedes:
  - decisions/baselines-failure-kept-2bel
depends_on:
  - decisions/acceptance-on-a-decision-rtgt
sources:
  - id: verdict
    resource: xonovex-platform@ec5ebd8a:plans/workflow-view/verdicts/skill-eval-baselines-g2wf.md
    title: Verdict for the evaluation baselines
answers: []
accepts:
  - work: work/skill-eval-baselines-g2wf
    criterion: c2
---

# Decision

When the close-out of this change, `agent-cli workflow status` or the viewer reports work item skill-eval-baselines-g2wf, they shall report criterion c2 as a failure the operator accepted, beside its failed result, and the work item shall stay in the plan, neither deprecated nor redefined.

# Reason

Criterion c2 failed because the cost of some cases of the paid runs went over the caps of their evaluation tasks,[^verdict] which no later run can change; the operator chose a record that stays true about the money spent, and an acceptance is now a typed key that status and the viewer read.

# Options considered

| Option                                                     | Gains                                              | Costs                                                               |
| ---------------------------------------------------------- | -------------------------------------------------- | ------------------------------------------------------------------- |
| A. Keep the failure as a typed acceptance (chosen)         | The record stays true; the viewer stops listing c2 | The status keeps the stage failing, with c2 marked accepted         |
| B. Deprecate the item for work/pooled-eval-comparison-qjqz | The status shows no failing item                   | The cost overrun no longer shows as a failure; a dependency changes |

[^verdict]: Verdict for the evaluation baselines, criterion c2
