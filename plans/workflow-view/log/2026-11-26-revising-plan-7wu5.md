---
type: Workflow Log Entry
schema: workflow/log-entry/1
title: Fold the close-out decisions into the plan
description: Carried the decisions on Linux slow gates, the roadmap check of the family status and the pooled evaluation comparison into the plan and the work files, and added a work row for the pooled comparison.
generated: {by: revising-plan/7.0.0, at: 2026-11-26T22:56:17Z}
skill: revising-plan
action: Update
authorization: "The operator, human:deorder, set the goal to finish the plan and answered the three close-out questions in this session."
touched:
  - plan
  - work/change-detection-wga3
  - work/workflow-serve-t6to
  - work/tree-check-port-3txn
  - work/typed-bundle-keys-tx6x
  - work/typed-roadmap-okbb
  - work/vcs-neutral-skills-k3ir
  - work/skill-eval-baselines-g2wf
  - work/pooled-eval-comparison-qjqz
dispositions:
  - source: decisions/linux-slow-gates-mdi7
    item: "Watching on Linux and macOS, polling on Windows, manual slow gates on Linux only, no CI job."
    disposition: applied
    rationale: "The fourth success criterion, the Proof row of the variants table, work/change-detection-wga3 and work/workflow-serve-t6to now name Linux only, and three work files cite the new decision."
    touched:
      - plan
      - work/change-detection-wga3
      - work/workflow-serve-t6to
      - work/tree-check-port-3txn
  - source: decisions/status-roadmap-key-snfc
    item: "The family JSON of workflow status carries the roadmap object, and an invalid roadmap makes the status invalid."
    disposition: applied
    rationale: "The out-of-scope line of plan.md on workflow status now excepts the roadmap check in the JSON of a family; the seventh success criterion covers single bundles and stays."
    touched:
      - plan
  - source: decisions/pooled-eval-comparison-ob4n
    item: "A changed skill passes by the pooled with-skill pass rate at one-sided 95 percent confidence on six runs, with each paid run approved."
    disposition: applied
    rationale: "The ninth success criterion names the pooled comparison, the evaluation criteria of three work files point at the new row work/pooled-eval-comparison-qjqz, and work/skill-eval-baselines-g2wf cites the new decision."
    touched:
      - plan
      - work/typed-bundle-keys-tx6x
      - work/typed-roadmap-okbb
      - work/vcs-neutral-skills-k3ir
      - work/skill-eval-baselines-g2wf
      - work/pooled-eval-comparison-qjqz
---

Processed three settled decisions; each changed the plan or the work files, and one added a work row.

| Item                                                                                                                                                                              | Disposition | Rationale                                                                                                                                                                                                              |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `decisions/linux-slow-gates-mdi7`: "Watching on Linux and macOS, polling on Windows, manual slow gates on Linux only, no CI job."                                                 | Applied     | The fourth success criterion, the Proof row of the variants table, work/change-detection-wga3 and work/workflow-serve-t6to now name Linux only, and three work files cite the new decision.                            |
| `decisions/status-roadmap-key-snfc`: "The family JSON of workflow status carries the roadmap object, and an invalid roadmap makes the status invalid."                            | Applied     | The out-of-scope line of plan.md on workflow status now excepts the roadmap check in the JSON of a family; the seventh success criterion covers single bundles and stays.                                              |
| `decisions/pooled-eval-comparison-ob4n`: "A changed skill passes by the pooled with-skill pass rate at one-sided 95 percent confidence on six runs, with each paid run approved." | Applied     | The ninth success criterion names the pooled comparison, the evaluation criteria of three work files point at the new row work/pooled-eval-comparison-qjqz, and work/skill-eval-baselines-g2wf cites the new decision. |
