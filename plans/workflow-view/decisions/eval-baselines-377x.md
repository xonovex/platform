---
type: Workflow Decision
schema: workflow/decision/1
title: Skill evaluations against a baseline
description: The trigger and output evaluations of every skill this change touches are recorded as a baseline before the change and compared after it, each paid run approved by the operator.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:30:15Z}
verified: {by: human:deorder, at: 2026-11-25T23:30:15Z}
state: settled
status: deprecated
superseded_by: decisions/pooled-eval-comparison-ob4n
depends_on:
  - decisions/vcs-operations-wuoh
  - decisions/required-key-set-aqb3
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
  - id: tag-skill
    resource: xonovex-platform@d9fe8af9:.moon/tasks/tag-skill.yml
    title: Skill tasks
answers: []
---

# Decision

When this change alters a skill, the trigger and output evaluations of every skill it touches, `using-git` included, shall be recorded with `agent-eval baseline record` before the skill changes and run again after it, the change shall pass only when `agent-eval baseline compare` finds no drop beyond its tolerance, and each paid run shall start only after the operator approves it, within the cost caps of the evaluation tasks.

# Reason

Model-based evaluations are not deterministic and cost money, the evaluation tasks run outside CI with cost caps, and no baseline exists for any workflow skill today, so without one a regression cannot be told from the noise the skill always had.[^tag-skill][^critique]

# Options considered

| Option                                     | Gains                                                                                      | Costs                                                 |
| ------------------------------------------ | ------------------------------------------------------------------------------------------ | ----------------------------------------------------- |
| A. Baseline before, compare after (chosen) | A regression is measured against the skill's own history; the cost is bounded and approved | Two paid runs for each changed skill                  |
| B. An absolute threshold                   | No baseline run                                                                            | Noisy cases fail for reasons the change did not cause |
| C. No paid evaluations                     | No cost                                                                                    | The behavior of the changed skills is never checked   |

[^critique]: Viewer plan, round one, finding 17

[^tag-skill]: Skill tasks, lines 132 to 170
