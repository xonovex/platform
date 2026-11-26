---
type: Workflow Decision
schema: workflow/decision/1
title: Answers on every decision, possibly empty
description: Every decision carries an answers list, empty when it answers no research question, and an unanswered research question is a viewer fact, never a finding.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:08:04Z}
verified: {by: human:deorder, at: 2026-11-25T23:08:04Z}
state: settled
depends_on:
  - decisions/required-key-set-aqb3
  - decisions/invalid-bundle-mlma
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
answers:
  - research: research/whole-bundle-view-4hki
    question: schema-additions
---

# Decision

When a decision file is written, it shall carry an `answers` list, empty when the decision answers no research question; `plan-bundle.py validate` and `shared-workflow-go` shall require the key and report every entry that does not resolve to a question of a current research file, and the viewer shall list a research question that no current decision answers as needing the person without either validator reporting it as a finding.

# Reason

A schema cannot see whether a decision answers a research question, so a key that is always present gives the validators a visible trigger;[^critique] a cross-file rule that every question be answered would make every bundle invalid between research and settling, a stage the workflow passes through every time, and decision invalid-bundle-mlma would then hide the overview exactly when it is needed.

# Options considered

| Option                                     | Gains                                                                      | Costs                                                 |
| ------------------------------------------ | -------------------------------------------------------------------------- | ----------------------------------------------------- |
| A. Always present, possibly empty (chosen) | An omission is caught; a bundle stays valid between research and decisions | `answers: []` on decisions that answer nothing        |
| B. A cross-file validity rule              | The strongest guarantee                                                    | Every bundle is invalid between research and settling |
| C. Optional key with resolution only       | No empty lists                                                             | An omitted link is never caught                       |

[^critique]: Viewer plan, round one, finding 21
