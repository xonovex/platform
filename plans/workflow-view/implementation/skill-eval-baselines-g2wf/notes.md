---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the evaluation baselines
description: Recorded the trigger and output baselines of the 12 workflow skills and using-git on Sonnet 5.5 in commit d97e87d9, after a run budget flag let the long output evaluations finish.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T11:59:20Z}
work: work/skill-eval-baselines-g2wf
worktree: .
branch: main
tasks:
  - id: calibration
    concern: price of one model run
    summary: Ran recording-handoff on the harness default model, claude-fable-5-2, at about 0.41 US dollars a run, then on Sonnet 5.5 at 0.38 US dollars for the trigger run and 1.25 for the output run.
  - id: batch-run
    concern: trigger and output runs of the other 12 skills
    summary: Ran the 24 evaluations on Sonnet 5.5 in batches of at most 24 model runs; every trigger run completed, and four output runs were invalid because a with-skill generation run hit the 0.10 US dollar per-run budget.
  - id: run-budget-flag
    concern: agent-eval per-run budget
    summary: Added --run-budget-usd to agent-eval-go in commit de77aae5, with a hard ceiling of one US dollar, and reran the four invalid output runs at 0.60.
  - id: recording
    concern: baseline files
    summary: Recorded the 26 baselines under evaluations/ with agent-eval baseline record and the default tolerance of 0.1, in commit d97e87d9.
decision_notes:
  - decision: decisions/eval-baselines-377x
    location: packages/tooling/cli/agent-eval-go/internal/settings/settings.go:32
    note: The ceiling of the run budget flag exists so that the output evaluations of the long workflow skills complete on Sonnet 5.5; the comparison after the skill change must pass the same flag for those four skills.
  - decision: decisions/migrate-before-baseline-k3ms
    location: plans/workflow-view/evaluations/output-writing-plan.json:5
    note: Each baseline names the inputs digest of its run; that digest covers the eval cases and fixtures, and the skill text only from commit ab7beb82 on, so these baselines do not record which skill text they measured.
checks:
  - command: agent-eval baseline compare <results.json> --file evaluations/<protocol>-<skill>.json, for each of the 26 runs
    result: no regression in any of the 26
  - command: git log --oneline d97e87d9..HEAD -- packages/runtime/plugin/plugin-workflow/skills packages/runtime/plugin/plugin-core/skills/using-git
    result: empty
  - command: npx moon run agent-eval-go:ci-check
    result: passed, 61 tasks
  - command: uv run plan-bundle.py validate plans/workflow-view
    result: 0 findings
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: not-met
---

# Summary

The 26 baselines of decision eval-baselines-377x are in `evaluations/`, one for each skill and protocol, recorded on Sonnet 5.5 from the migrated fixtures and the unchanged skill text. The output runs of critiquing-plan, preparing-delivery, researching-change and validating-work-package used `--run-budget-usd 0.6`; every other run used the default per-run budgets. The measured spend was 30.52 US dollars on Sonnet 5.5, plus about 12 to 15 US dollars on the first Fable calibration.

# Runs

| Baseline                        | Run                                      | Result                          |
| ------------------------------- | ---------------------------------------- | ------------------------------- |
| trigger-recording-handoff       | trigger-recording-handoff-0911ce5b       | 19 of 20 queries as expected    |
| output-recording-handoff        | output-recording-handoff-bafe7973        | 58% with the skill, 36% without |
| trigger-critiquing-plan         | trigger-critiquing-plan-08f9852f         | 24 of 24                        |
| output-critiquing-plan          | output-critiquing-plan-038ef369          | 55% with, 27% without           |
| trigger-defining-work-items     | trigger-defining-work-items-81bbf609     | 20 of 20                        |
| output-defining-work-items      | output-defining-work-items-f5e58b45      | 44% with, 20% without           |
| trigger-illustrating-plan       | trigger-illustrating-plan-d8448d3e       | 25 of 28                        |
| output-illustrating-plan        | output-illustrating-plan-707892f2        | 73% with, 32% without           |
| trigger-implementing-work-item  | trigger-implementing-work-item-6f36ae59  | 21 of 22                        |
| output-implementing-work-item   | output-implementing-work-item-15609d68   | 36% with, 17% without           |
| trigger-preparing-delivery      | trigger-preparing-delivery-b7f9aad8      | 20 of 21                        |
| output-preparing-delivery       | output-preparing-delivery-9e48fb30       | 77% with, 17% without           |
| trigger-researching-change      | trigger-researching-change-29b02b85      | 20 of 21                        |
| output-researching-change       | output-researching-change-a037f759       | 67% with, 20% without           |
| trigger-revising-plan           | trigger-revising-plan-baf04d35           | 21 of 21                        |
| output-revising-plan            | output-revising-plan-3c40af26            | 19% with, 13% without           |
| trigger-settling-questions      | trigger-settling-questions-7cf6fe1f      | 22 of 23                        |
| output-settling-questions       | output-settling-questions-c26c2d2b       | 66% with, 29% without           |
| trigger-validating-work-item    | trigger-validating-work-item-14c6c1e3    | 22 of 25                        |
| output-validating-work-item     | output-validating-work-item-2b88d46f     | 62% with, 26% without           |
| trigger-validating-work-package | trigger-validating-work-package-f9078dfe | 19 of 21                        |
| output-validating-work-package  | output-validating-work-package-5950330f  | 66% with, 9% without            |
| trigger-writing-plan            | trigger-writing-plan-535852f2            | 24 of 24                        |
| output-writing-plan             | output-writing-plan-a5072138             | 66% with, 8% without            |
| trigger-using-git               | trigger-using-git-f1ea7fc1               | 25 of 29                        |
| output-using-git                | output-using-git-2c4ef3af                | 71% with, 55% without           |

The output figures are the mean pass rates of the cases in each arm. The runs are in `.agent-eval/results/` of the main checkout, which git ignores.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                                                                                                                                                                                                                          | State   |
| --------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------- |
| `c1`      | 26 baseline files, and `baseline compare` of each run against its file reports no regression; `git log d97e87d9..HEAD` on the skill directories is empty                                                                                                                                                                                                          | met     |
| `c2`      | Every run started after an approval of the operator: calibration, Sonnet 5.5, the 30 US dollar cap, the run budget flag and one more US dollar. But the first Fable invocation spent about 10 US dollars under a 0.05 US dollar invocation cap, and the Sonnet total reached 30.41 US dollars, 0.41 over the cap, before the operator approved one more US dollar | not met |

# Follow-ups for other work items

- work/typed-bundle-keys-tx6x: the comparison runs on Sonnet 5.5 with the same flags, and with `--run-budget-usd 0.6` for the output evaluations of critiquing-plan, preparing-delivery, researching-change and validating-work-package.
- The with-skill arm reports "skill not loaded" for many output cases, so the output baselines measure the skills only weakly.
- agent-eval checks the invocation cap only between batches, and a batch can spend far more than the cap; this is outside the plan.
