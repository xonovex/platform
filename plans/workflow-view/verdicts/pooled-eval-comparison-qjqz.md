---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the pooled comparison of the skill evaluations
description: The pooled comparison records trials, bounds the change with the Newcombe interval and can run the with-skill arm only, the 26 baselines from d97e87d9 have six runs of every case, no current skill regresses, and the runs cost 128.44 of the approved 135 US dollars; all six criteria pass.
generated: {by: validating-work-item/7.0.0, at: 2026-11-27T10:50:51Z}
work: work/pooled-eval-comparison-qjqz
worktree_hash: 382cba52dd155f00a77eb7d1b4549440dd0a2a14
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "go test -count=1 -v ./internal/baseline/ ./internal/protocol/... in packages/tooling/cli/agent-eval-go passes TestRecordKeepsTheTrialsOfEachCase and the trigger and output trial tests with in-memory results; all 26 files in plans/workflow-view/evaluations/ validate against packages/library/shared-contract-go/pkg/schemas/baseline.schema.json with a Draft 2020-12 jsonschema check."
  - criterion: c2
    result: pass
    evidence: "TestADropJustInsideTheTolerancePasses, TestADropJustBeyondTheToleranceFails, TestTheArmWithoutTheSkillChangesNothing, TestAMissingCaseFails and TestAnAddedCaseIsReportedAndNotPooled pass; an independent Python Newcombe method 10 gives -0.0995116 for 171/200 against 180/200 and -0.1049281 for 170/200 against 180/200, equal to the code."
  - criterion: c3
    result: pass
    evidence: "TestWithTheSkillOnlyStartsNoRunWithoutTheSkill in packages/tooling/cli/agent-eval-go/internal/protocol/output/output_test.go counts 6 trials with the skill and 0 without through an executor double."
  - criterion: c4
    result: pass
    evidence: "26 baseline files, 13 skills by 2 protocols, have runs 6 in every case; the eval-base worktree is at d97e87d9 with a clean status and an empty diff of packages/runtime/plugin; baseline record of the base halves reproduces every file except recordedAt, and the dry-run inputs digest at d97e87d9 equals each baseline's."
  - criterion: c5
    result: pass
    evidence: "agent-eval baseline compare of the two current halves against each of the 26 baselines exits 0 with no regression, the lowest bound -0.0942 for the output evaluation of critiquing-plan; the dry-run inputs digest of the current skill text equals the digest of each current result."
  - criterion: c6
    result: pass
    evidence: "agent-eval cost summed over the 113 cost histories of the pooled and voided results gives 128.4435 US dollars; log/2026-11-27-revising-plan-oi6w records the raise to 135 at 07:30:06Z while the total was about 65.7, the first run started after commit 175b7fbd recorded the cap of 100, and log/2026-11-27-implementing-work-item-5yg7 records both approvals."
change_hash: 8b01c5f075480cf72f3b081359f3b0359deef73c
change_hash_method: git
---

# Result

All six criteria pass at this tree on Linux, and the code on main equals the checked commit 85ae7328.

# Criteria

## c1

- Command: the unit tests of internal/baseline and internal/protocol, and a jsonschema check of the 26 baselines with the sibling schemas in a registry.
- Observed: the case results and the baseline cases carry passed and total trials and the runs that loaded the skill; 26 of 26 baselines are valid.
- Limits: the contract test of shared-contract-go ran only as part of `npx moon run agent-eval-go:ci-check shared-contract-go:ci-check --force`, which completed 73 tasks.

## c2

- Command: the comparison unit tests and an independent computation of the bound.
- Observed: the tolerance of 0.1 falls between a pass at -0.0995 and a fail at -0.1049; a change of the arm without the skill leaves the whole comparison equal; the output names the counts, the loaded fraction and the missing and added cases.
- Limits: with z 1.6449 instead of 1.6448536 the bound differs by 1e-6.

## c3

- Command: the with-skill-only unit test and `agent-eval output --help`.
- Observed: the plan holds only the units with the skill, and the flag is offered.
- Limits: a unit test with a double; no paid run was made to observe it.

## c4

- Command: a read of the trial counts, git status and diff of the eval-base worktree, a reproduction with `baseline record` into /tmp and dry runs for the inputs digest.
- Observed: six runs in every case, a trial total of six per query for the trigger protocol and six per assertion for the output protocol, and equal digests.
- Limits: the digest shows that the results were planned from the d97e87d9 text; it cannot show more about how the runs went.

## c5

- Command: `agent-eval baseline compare` for each of the 26 runs, and dry runs for the digest of the current text.
- Observed: 26 of 26 report no regression; the closest are the output evaluations of critiquing-plan at -0.0942 and of illustrating-plan at -0.0936; 24 of 26 digests differ between the base and the current text.
- Limits: six runs per case; two output comparisons sit near the tolerance, so a new paid run may land on the other side.

## c6

- Command: `agent-eval cost --file` for each cost history, and a read of the log entries and the commit times.
- Observed: 60.2452 for the kept base side, 62.4117 for the kept current side and 5.7866 for the nine voided halves, which are the six voided by faults in the first pass, two complete halves run again so that their budget matched and one current half voided by a fault.
- Limits: the approvals are the operator's answers in the session, quoted in agent-written log entries, so their exact time is not provable from the files; the voided results are in /tmp.

# Could not check

- The time of each approval beyond the committed text.
- Whether the runs used the model they record, against the billing of the provider.
- How stable the two close output comparisons are on a new paid run.
