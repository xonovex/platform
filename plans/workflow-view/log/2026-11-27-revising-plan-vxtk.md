---
type: Workflow Log Entry
schema: workflow/log-entry/1
title: Fold the follow-up decisions into the plan
description: Added the eleventh success criterion and a work row for the run-in-progress mark, and linked the three follow-up decisions in the plan.
generated: {by: revising-plan/7.0.0, at: 2026-11-27T11:30:09Z}
skill: revising-plan
action: Update
authorization: "The operator, human:deorder, set the goal to finish the plan and answered the three follow-up questions in this session."
touched:
  - plan
  - work/run-in-progress-mark-zesa
dispositions:
  - source: decisions/follow-up-scope-lkvj
    item: "The false run-in-progress mark is fixed in this change; typed acceptances and the intent of fixtures without generated files go to a new change."
    disposition: applied
    rationale: "The plan gains the eleventh success criterion and the work row work/run-in-progress-mark-zesa, and gains no row for the two follow-ups that go to a new change."
    touched:
      - plan
      - work/run-in-progress-mark-zesa
  - source: decisions/run-in-progress-signal-3inw
    item: "A run in progress is a change of a bundle file between two reads of the server after the latest log entry, cleared by a newer log entry."
    disposition: partly-applied
    rationale: "The new work row states the rule in its criteria; criterion c6 of work/cli-snapshot-oj2g stays as delivered, because its verdict checked that text at the delivered commit, and the new row replaces the rule in the code."
    touched:
      - work/run-in-progress-mark-zesa
  - source: decisions/baselines-failure-kept-2bel
    item: "Work item skill-eval-baselines-g2wf keeps its failed cost criterion as an accepted failure and is not deprecated."
    disposition: applied
    rationale: "The plan links the decision, and work/skill-eval-baselines-g2wf stays unchanged, as the decision requires."
    touched:
      - plan
---

Processed three settled decisions; the plan has a new success criterion and a new work row, and returns to draft until the operator confirms it.

| Item                                                                                                                                                                                 | Disposition    | Rationale                                                                                                                                                                                                                  |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `decisions/follow-up-scope-lkvj`: "The false run-in-progress mark is fixed in this change; typed acceptances and the intent of fixtures without generated files go to a new change." | Applied        | The plan gains the eleventh success criterion and the work row work/run-in-progress-mark-zesa, and gains no row for the two follow-ups that go to a new change.                                                            |
| `decisions/run-in-progress-signal-3inw`: "A run in progress is a change of a bundle file between two reads of the server after the latest log entry, cleared by a newer log entry."  | Partly applied | The new work row states the rule in its criteria; criterion c6 of work/cli-snapshot-oj2g stays as delivered, because its verdict checked that text at the delivered commit, and the new row replaces the rule in the code. |
| `decisions/baselines-failure-kept-2bel`: "Work item skill-eval-baselines-g2wf keeps its failed cost criterion as an accepted failure and is not deprecated."                         | Applied        | The plan links the decision, and work/skill-eval-baselines-g2wf stays unchanged, as the decision requires.                                                                                                                 |
