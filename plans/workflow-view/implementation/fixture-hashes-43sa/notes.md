---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the quoted fixture hashes
description: The six fixture verdicts quote their worktree hash in commit 9b07d111, cherry-picked to main as 48571831, and the four output baselines are recorded again; all four pooled comparisons pass after more halves of validating-work-item and of the old recording-handoff text, for 36.68 of the approved 50 US dollars.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-27T16:34:00Z}
work: work/fixture-hashes-43sa
worktree: ../xonovex-platform-feature-fixture-hashes-43sa
branch: xonovex-platform/feature/fixture-hashes-43sa
tasks:
  - id: fixtures
    concern: fixture verdicts and the stage record
    summary: Quoted the worktree_hash of five preparing-delivery verdicts and one validating-work-item verdict under evals/files, and added the six bundles that now yield a model to the stage record of shared-workflow-go; done by the supervisor.
  - id: baselines
    concern: paid output baselines
    summary: Ran a base and a current pair of with-skill halves for preparing-delivery, validating-work-item, recording-handoff and settling-questions on Sonnet 5.5 at 48571831, recorded the four baselines from the base halves and compared the current halves; after the operator approved them, three more current halves of validating-work-item ran, and three more halves of the recording-handoff text at d97e87d9 ran to compare the text after b8d1cf76 with the text before it.
decision_notes: []
checks:
  - command: nix develop --offline --command npx moon run shared-workflow-go:ci-integration --force
    result: passed, 7 tasks
  - command: nix develop --offline --command npx moon run shared-workflow-go:ci-check --force
    result: passed, 18 tasks
  - command: nix develop --offline --command npx moon run plugin-workflow:ci-check --force
    result: passed, 136 tasks
  - command: nix develop --offline --command npx moon run agent-cli-go:ci-integration --force
    result: passed, 2 tasks
  - command: agent-eval baseline record <base half 1> <base half 2> --file plans/workflow-view/evaluations/output-<skill>.json, for the four skills
    result: passed, four baselines with six runs of every case
  - command: agent-eval baseline compare <current halves> --file plans/workflow-view/evaluations/output-<skill>.json, for the four skills
    result: "no regression for any skill; lower bounds -0.0244 for preparing-delivery, -0.0882 for recording-handoff, -0.0733 for settling-questions and -0.0885 for validating-work-item with five current halves"
  - command: agent-eval baseline compare <four halves of the current recording-handoff text> --file .agent-eval/results/pooled/rebase-43sa/old/baseline-recording-handoff-d97e87d9.json, a baseline recorded from five halves of the text at d97e87d9
    result: "no regression, difference -0.0205 and lower bound -0.0863"
  - command: sum of the cost histories under .agent-eval/results/pooled/rebase-43sa
    result: 36.6791 US dollars, voided halves included
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
  - criterion: c3
    result: met
---

# Summary

The fixture verdicts quote their hashes, and the four output baselines describe the final skill directories. The first comparison of validating-work-item failed on its bound with three current halves, and the comparison of the recording-handoff text after the typed acceptances with its earlier baseline also failed on its bound; the operator raised the cap to 50 US dollars, and the comparisons pass with more halves.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                                                                                               | State   |
| --------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------- |
| `c1`      | `plan-bundle.py validate --format json` over each fixture bundle before and after the change: the six bundles that held an integer hash replace that finding with the missing `verdicts/index.md` finding, and no other output changes | met     |
| `c2`      | `shared-workflow-go:ci-integration --force` passed, 7 tasks                                                                                                                                                                            | met     |
| `c3`      | three of four comparisons pass; validating-work-item fails with lower bound -0.1212 over three current halves                                                                                                                          | not-met |

The self-check is not a validation.

# Notes for the validator

- The first batch used no run budget, so the four preparing-delivery halves hit the per-run budget of the claude CLI and were voided under `voided/`; they ran again with `--run-budget-usd 0.6`, as the notes of work/skill-eval-baselines-g2wf say.
- The halves of validating-work-item and recording-handoff stopped at the invocation cap of 3.5 US dollars with one unit left and finished with `--resume`.
- The runs are in `.agent-eval/results/pooled/rebase-43sa/` of the main checkout, which git ignores.
