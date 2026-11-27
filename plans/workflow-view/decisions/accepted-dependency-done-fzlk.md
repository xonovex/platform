---
type: Workflow Decision
schema: workflow/decision/1
title: An accepted dependency counts as done
description: A work item whose independent verdict has an acceptance in force for every result that is not pass counts as done for the work items that depend on it.
generated: {by: settling-questions/7.0.0, at: 2026-11-27T21:35:13Z}
verified: {by: human:deorder, at: 2026-11-27T21:35:13Z}
state: settled
depends_on:
  - decisions/acceptance-on-a-decision-rtgt
sources:
  - id: preconditions
    resource: xonovex-platform@6039d57b:packages/runtime/plugin/plugin-workflow/skills/implementing-work-item/references/preconditions.md
    title: Preconditions of implementing-work-item
  - id: proof
    resource: xonovex-platform@6039d57b:packages/library/shared-workflow-go/pkg/progress/proof.go
    title: Outcome of a verdict
answers: []
---

# Decision

When a work item in `depends_on` has a verdict with `source: independent` and every result of that verdict that is not `pass` has an acceptance in force, that is a `settled` decision that is not deprecated, that a `human:` actor verified and whose `accepts` lists the work item and the criterion, **implementing-work-item** and `Proof.Done()` shall count the work item as done for the work items that depend on it, and a `fail` or `blocked` result without an acceptance in force, or a verdict with `source: self-check`, shall not count.

# Reason

The precondition of implementing-work-item counts a dependency as done only when every result is `pass` or when the invoker says so,[^preconditions] so an operator who accepted a failure in a verified decision must still repeat that acceptance in words on every run of each dependent item; the acceptance is already the operator's verified call on that criterion, and the library derives the same outcome from it.[^proof]

# Options considered

| Option                                                           | Gains                                                       | Costs                                                         |
| ---------------------------------------------------------------- | ----------------------------------------------------------- | ------------------------------------------------------------- |
| A. An accepted result counts as pass for the dependents (chosen) | The verified acceptance is enough; skills and library agree | A dependent item can start on work with a known, accepted gap |
| B. Only every result `pass`, or the invoker's word               | No change; every gap is confirmed again                     | The operator repeats an accepted call on every dependent run  |

# Holds either way

- The invoker's word still counts a dependency as done.
- The verdict keeps the failed result, and the acceptance does not change it.

[^preconditions]: Preconditions of implementing-work-item, section Dependencies that count as done

[^proof]: Outcome of a verdict
