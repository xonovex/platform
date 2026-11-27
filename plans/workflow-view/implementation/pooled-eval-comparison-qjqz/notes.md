---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the pooled comparison of the skill evaluations
description: agent-eval compares a run with its baseline by the pooled trials of the with-skill arm in commit 85ae7328, and the 26 baselines of six runs from d97e87d9 show no regression of the current skill text, for 128.44 of the approved 135 US dollars.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-27T10:46:39Z}
work: work/pooled-eval-comparison-qjqz
worktree: ../xonovex-platform-feature-pooled-eval-comparison-qjqz
branch: xonovex-platform/feature/pooled-eval-comparison-qjqz
tasks:
  - id: trials
    concern: trial counts
    summary: Made each case result record its passed and total trials and the runs that loaded the skill, counting query runs for the trigger and routing protocols and predicate runs for the output, instruction and orchestration protocols, with the results and baseline schemas of shared-contract-go to match.
  - id: compare
    concern: pooled comparison
    summary: Rewrote baseline record and compare to pool the arm under test of the cases present on both sides, bound the difference with the Newcombe hybrid score interval at one-sided 95 percent, and report the counts, the loaded fraction, the changed, missing and added cases and the outcome.
  - id: pooling
    concern: several invocations
    summary: Made both commands take several complete results files of one protocol, profile and inputs digest, so that invocations within the runs cap of 3 make one sample of six runs.
  - id: with-skill-only
    concern: one arm
    summary: Added --with-skill-only and protocols.output.withSkillOnly to agent-eval output, which runs only the arm with the skill, reports MEASURED and exits 0 on a complete run.
  - id: baselines
    concern: paid baselines
    summary: Recorded the 26 baselines in plans/workflow-view/evaluations/ from a detached worktree at d97e87d9, two halves of three runs each, and ran the current skill text the same way.
decision_notes:
  - decision: decisions/pooled-eval-comparison-ob4n
    location: packages/tooling/cli/agent-eval-go/internal/baseline/compare.go:73
    note: A case of the arm without the skill is skipped before pooling, because that arm never reads the skill text.
  - decision: decisions/pooled-eval-comparison-ob4n
    location: packages/tooling/cli/agent-eval-go/internal/baseline/interval.go:33
    note: The bound is the Newcombe hybrid score interval, which stays inside the range of a difference of rates when one side passes every trial.
  - decision: decisions/pooled-eval-comparison-ob4n
    location: packages/tooling/cli/agent-eval-go/internal/protocol/output/output.go:95
    note: The with-skill-only run starts no trial without the skill, which halves the cost of a baseline.
checks:
  - command: npx moon run agent-eval-go:ci-check shared-contract-go:ci-check --force
    result: passed, 73 tasks
  - command: npx moon run agent-eval-go:ci-integration --force
    result: passed, 2 tasks
  - command: agent-eval baseline record <half 1 results.json> <half 2 results.json> --file plans/workflow-view/evaluations/<protocol>-<skill>.json, for the 13 skills and 2 protocols at d97e87d9
    result: passed, 26 baselines with six runs of every case
  - command: agent-eval baseline compare <half 1 results.json> <half 2 results.json> --file plans/workflow-view/evaluations/<protocol>-<skill>.json, for the 26 runs of the current text
    result: passed, 26 of 26 report no regression and exit 0
  - command: agent-eval cost --file <cost-history.json>, summed over every pooled and voided results directory
    result: 128.4435 US dollars
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
  - criterion: c3
    result: met
  - criterion: c4
    result: met
  - criterion: c5
    result: met
  - criterion: c6
    result: met
---

# Summary

The workflow change can show that no touched skill got worse: all 26 pooled comparisons of the current skill text against the baselines from d97e87d9 report no regression. The closest are the output evaluations of critiquing-plan, with a lower bound of -0.0942, and of illustrating-plan, with -0.0936, against the tolerance of -0.1.

Choices that no decision covered:

- The runs cap of agent-eval stays at 3. Six runs are two halves of three runs, each with its own results directory, and both commands pool the halves, so the cap that limits one invocation is unchanged.
- The output evaluations of critiquing-plan, illustrating-plan, preparing-delivery, researching-change, revising-plan, validating-work-package and writing-plan ran with a run budget of 0.6 US dollars, because their generations reach the default budget of a role.
- The run budget is part of the inputs digest, so both halves of a skill and both sides use the same budget.

Voided halves:

- Six base output halves were voided by infrastructure faults. Illustrating-plan halves 1 and 2, revising-plan half 2 and writing-plan half 2 reached the run budget. Using-git halves 1 and 2 reached the 12 turns of a generation.
- I ran the illustrating-plan, revising-plan and writing-plan halves again with the wider budget. Revising-plan half 1 and writing-plan half 1 completed but ran again, so that their budget matched their second half. I ran the using-git halves again unchanged.
- Current output half 1 of writing-plan reached the 12 turns of a generation, and I ran it again unchanged.
- Every rerun completed. The voided directories are kept outside the repository and are not part of any baseline or comparison.

Costs:

- The operator approved a cap of 100 US dollars, with the with-skill arm only and Sonnet 5.5. The operator raised the cap to 135 US dollars on 2026-11-27, after the first base pass spent 53.16 US dollars and the projected total passed 100.
- The kept base side cost 60.25 US dollars, the kept current side 62.41 US dollars and the nine voided halves 5.79 US dollars, a total of 128.44 US dollars.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                                                                               | State |
| --------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----- |
| `c1`      | Unit tests of internal/baseline and internal/protocol in `agent-eval-go:ci-check`, and the contract test of shared-contract-go validates the baseline schema                                                           | met   |
| `c2`      | `TestWilsonAndTheNewcombeBoundFollowTheFormula`, `TestADropJustInsideTheTolerancePasses`, `TestADropJustBeyondTheToleranceFails` and `TestTheArmWithoutTheSkillChangesNothing` in `internal/baseline/baseline_test.go` | met   |
| `c3`      | `TestWithTheSkillOnlyStartsNoRunWithoutTheSkill` in `internal/protocol/output/output_test.go`                                                                                                                          | met   |
| `c4`      | Each of the 26 files in plans/workflow-view/evaluations/ has six runs of every case; the recording worktree is at d97e87d9 with no change and no diff of packages/runtime/plugin                                       | met   |
| `c5`      | `agent-eval baseline compare` of the 26 runs: 26 report no regression and exit 0                                                                                                                                       | met   |
| `c6`      | The runs started after the approval of 100 US dollars and the raise to 135 US dollars before the total reached 100; `agent-eval cost` sums to 128.44 US dollars                                                        | met   |
