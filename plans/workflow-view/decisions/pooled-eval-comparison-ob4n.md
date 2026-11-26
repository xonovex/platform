---
type: Workflow Decision
schema: workflow/decision/1
title: Pooled comparison of skill evaluations
description: A changed skill passes when the pooled with-skill pass rate of each protocol is not worse than its baseline by more than the tolerance at one-sided 95 percent confidence, with six runs on both sides and each paid run approved by the operator.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T22:50:17Z}
verified: {by: human:deorder, at: 2026-11-26T22:50:17Z}
state: settled
depends_on:
  - decisions/vcs-operations-wuoh
  - decisions/required-key-set-aqb3
  - decisions/migrate-before-baseline-k3ms
supersedes:
  - decisions/eval-baselines-377x
sources:
  - id: baseline
    resource: xonovex-platform@120fad2b:packages/tooling/cli/agent-eval-go/internal/baseline/baseline.go
    title: Baseline record and comparison
  - id: costs
    resource: xonovex-platform@120fad2b:.agent-eval/results/cost-history.json
    title: Cost history of the evaluation runs
answers: []
---

# Decision

When this change alters a skill, the trigger and output evaluations of every skill it touches, `using-git` included, shall be recorded as a baseline from the skill text before the change and run again on the text after it, both with six runs of every case; the change shall pass only when, for each skill and protocol, the pass rate pooled over every query run of the trigger evaluation, or over every assertion of every run of the with-skill arm of the output evaluation, is not worse than the baseline by more than the tolerance of 0.1 at one-sided 95 percent confidence, as `agent-eval baseline compare` computes it; the arm without the skill shall not count, and each paid run shall start only after the operator approves it and its cost cap.

# Reason

The superseded decision compared each case and arm alone against a point value, where one run moves a case by 0.33 to 0.5 at two or three runs and a control run dropped as far as a changed one,[^baseline] so no comparison could tell a regression from noise; pooling the with-skill trials and testing the drop against the tolerance gives a bound narrower than the tolerance at six runs, and the arm without the skill never reads the skill text, so its drift is noise by construction. A run of one skill costs about 1.47 dollars for the output protocol at two runs and 0.46 dollars for the trigger protocol at three runs.[^costs]

# Options considered

| Option                                                             | Gains                                                       | Costs                                                                                     |
| ------------------------------------------------------------------ | ----------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| A. Pooled non-inferiority on the with-skill arm, six runs (chosen) | A pass or a fail means something; the noise arm is left out | A code change in agent-eval and new baselines; about 140 dollars for the thirteen skills  |
| B. Per-case point comparison with eleven runs                      | No code change                                              | About 250 dollars, and the noise of a single case still flags false regressions           |
| C. Pooled rule on the saved runs only                              | No cost                                                     | At two or three runs the bound is wider than the tolerance, so the result is inconclusive |

[^baseline]: Baseline record and comparison, lines 64 to 94

[^costs]: Cost history of the evaluation runs
