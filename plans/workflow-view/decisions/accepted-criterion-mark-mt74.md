---
type: Workflow Decision
schema: workflow/decision/1
title: An accepted criterion is marked accepted in the delivery
description: With a matching verdict, preparing-delivery marks a failed or blocked criterion that has an acceptance in force as accepted with the concept ID of its decision, instead of missing.
generated: {by: settling-questions/7.0.0, at: 2026-11-27T21:35:13Z}
verified: {by: human:deorder, at: 2026-11-27T21:35:13Z}
state: settled
depends_on:
  - decisions/acceptance-on-a-decision-rtgt
sources:
  - id: matching
    resource: xonovex-platform@6039d57b:packages/runtime/plugin/plugin-workflow/skills/preparing-delivery/references/verdict-matching.md
    title: Matching a verdict to the worktree
answers: []
---

# Decision

When the verdict of a work item matches the worktree and gives a criterion `fail` or `blocked`, and a `settled` decision that is not deprecated and that a `human:` actor verified lists that work item and that criterion in its `accepts`, **preparing-delivery** shall mark the criterion `(accepted, <decision concept ID>)`, such as `(accepted, decisions/<slug>-<suffix>)`, instead of `(missing)`, and shall mark a `fail` or `blocked` criterion without such a decision `(missing)`.

# Reason

The delivery marks every result that is not `pass` as missing,[^matching] so a reviewer reads a gap that the operator already accepted as open work; the mark with the decision concept ID tells the reviewer that the gap is known and where the operator accepted it, while the result stays visible.

# Options considered

| Option                                             | Gains                                                      | Costs                                     |
| -------------------------------------------------- | ---------------------------------------------------------- | ----------------------------------------- |
| A. `(accepted, <decision concept ID>)` (chosen)    | The reviewer sees the acceptance and can read its decision | One more mark and a read of the decisions |
| B. `(missing)` for every result that is not `pass` | No change                                                  | An accepted gap reads as open work        |

# Holds either way

- Without a matching verdict, the criteria carry no mark.
- A mark from a self-check verdict carries the label `self-check`.

[^matching]: Matching a verdict to the worktree, section The rule
