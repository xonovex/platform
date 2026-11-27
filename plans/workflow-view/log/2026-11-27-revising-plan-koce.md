---
type: Workflow Log Entry
schema: workflow/log-entry/1
title: Link the typed acceptance of the cost failure
description: The generated block of the plan links the decision that supersedes decisions/baselines-failure-kept-2bel.
generated: {by: revising-plan/7.0.0, at: 2026-11-27T14:07:35Z}
skill: revising-plan
action: Update
authorization: "The operator, human:deorder, answered 'Type the acceptance' in this session; only the generated block changed."
touched:
  - plan
dispositions:
  - source: decisions/baselines-failure-accepted-l3bv
    item: "Work item skill-eval-baselines-g2wf keeps its failed cost criterion c2 on record as a typed acceptance and is not deprecated."
    disposition: applied
    rationale: "The generated block links the new decision in place of the deprecated one; no work file changes, as the decision requires."
    touched:
      - plan
---

Processed one settled decision; only the generated block of the plan changed, so the plan stays confirmed.

| Item                                                                                                                                                                         | Disposition | Rationale                                                                                                                  |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------- | -------------------------------------------------------------------------------------------------------------------------- |
| `decisions/baselines-failure-accepted-l3bv`: "Work item skill-eval-baselines-g2wf keeps its failed cost criterion c2 on record as a typed acceptance and is not deprecated." | Applied     | The generated block links the new decision in place of the deprecated one; no work file changes, as the decision requires. |
