---
type: Workflow Log Entry
schema: workflow/log-entry/1
title: Revise the run-in-progress criterion of the snapshot
description: Restated criterion c6 of work/cli-snapshot-oj2g by the settled signal of a run in progress, which the close-out assessment found false at the head of main.
generated: {by: revising-plan/7.0.0, at: 2026-11-27T12:01:54Z}
skill: revising-plan
action: Update
authorization: "The operator, human:deorder, set the goal to finish the plan and settled the signal of a run in progress in this session."
touched:
  - work/cli-snapshot-oj2g
dispositions:
  - source: decisions/run-in-progress-signal-3inw
    item: "Criterion c6 of work/cli-snapshot-oj2g states that a file newer than the latest log entry marks a run in progress, which the code at 97d9abca no longer does."
    disposition: applied
    rationale: "c6 now states the rule of the decision and cites it; the earlier partial disposition in log/2026-11-27-revising-plan-vxtk left a criterion that is false at the head of main and a verdict whose tests are gone, so the item returns to draft and needs a new validation."
    touched:
      - work/cli-snapshot-oj2g
---

Restated one criterion; the work file returns to draft until the operator confirms it.

| Item                                                                                                                                                                                                     | Disposition | Rationale                                                                                                                                                                                                                                                                 |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `decisions/run-in-progress-signal-3inw`: "Criterion c6 of work/cli-snapshot-oj2g states that a file newer than the latest log entry marks a run in progress, which the code at 97d9abca no longer does." | Applied     | c6 now states the rule of the decision and cites it; the earlier partial disposition in log/2026-11-27-revising-plan-vxtk left a criterion that is false at the head of main and a verdict whose tests are gone, so the item returns to draft and needs a new validation. |
