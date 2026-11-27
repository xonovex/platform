---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the typed roadmap
description: The family rules, the roadmap step, the layout reference, the fixture family and the pooled comparison of recording-handoff all pass at the delivered commit 53d05a0a.
generated: {by: validating-work-item/7.0.0, at: 2026-11-27T11:13:40Z}
work: work/typed-roadmap-okbb
worktree_hash: 3721c557fdbb1fd843330f0d7912a5fa6595e09e
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "npx moon run shared-workflow-go:go-test-integration in a detached worktree at 53d05a0a completes 6 tasks; TestTheLibraryAgreesWithTheValidatorOnBrokenRoadmaps passes 14 subtests, among them an unlisted member, a bundle that is no member and a depends_on cycle in packages/library/shared-workflow-go/internal/parity/mutations_integration_test.go, and a renamed roadmap bundle in a /tmp copy gives both member findings."
  - criterion: c2
    result: pass
    evidence: ".agent-eval/results/output-recording-handoff-38a40e4d/results.json is complete, and its inputs digest 38a40e4d equals the dry-run digest of the agent-eval binary built at 53d05a0a with the flags of that run; case-a-new-change-joins-the-family-roadmap with the skill passes all six of its expectations in 2 of 2 runs, and without the skill it fails two."
  - criterion: c3
    result: pass
    evidence: "packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/layout.md at 53d05a0a names the roadmap a typed document of the recording-handoff contract, with one changes entry per bundle in delivery order and its dependencies, no state, and the step that adds a change when it starts in the family; the types table has the Workflow Roadmap row."
  - criterion: c4
    result: pass
    evidence: "agent-eval baseline compare of the two current halves of work/pooled-eval-comparison-qjqz against plans/workflow-view/evaluations/output-recording-handoff.json gives 87/132 against 85/132 with a lower bound of -0.0807, and against trigger-recording-handoff.json 113/120 against 114/120 with a lower bound of -0.0601; both exit 0 with no regression."
  - criterion: c5
    result: pass
    evidence: "plan-bundle.py validate evals/files/a-new-change-joins-the-family-roadmap/plans/transit-fares in the recording-handoff skill at 53d05a0a reports 0 findings for the three member bundles, and the roadmap is type Workflow Roadmap with three changes entries."
change_hash: 7919275de2f2b96e433fb991181756c15e58a612
change_hash_method: git
---

# Result

All five criteria pass at the delivered commit 53d05a0a on Linux. This verdict replaces the verdict of 2026-11-26, which failed c4 under the comparison by case that work/pooled-eval-comparison-qjqz replaced.

# Criteria

## c1

- Command: the parity integration tests of shared-workflow-go, and the validator on a /tmp copy of the fixture family with one roadmap bundle renamed.
- Observed: each family rule has its own mutation case, and the Python validator and the Go library agree on every case.
- Limits: the Go side was checked only through the parity test.

## c2

- Command: a read of the saved results, and `agent-eval output recording-handoff --dry-run --format json` with the binary built at 53d05a0a and the flags of the run.
- Observed: the digests are equal, so the run used the inputs of the delivered commit; the case with the skill passes every expectation.
- Limits: two runs only; the binary built after 85ae7328 digests the with-skill-only setting too, so only the binary of the delivered commit reproduces the digest. The pooled runs of the later skill text pass the case 18 of 18 trials.

## c3

- Command: a read of `references/layout.md` and its diff.
- Observed: the reference states the roadmap as the criterion asks.
- Limits: a reading check.

## c4

- Command: `agent-eval baseline compare` for both protocols of recording-handoff.
- Observed: no regression for either protocol, with six runs of every case; the new family case is reported as new and is not pooled.
- Limits: the pooled runs measured the skill text of main at dd3b7d2a, which changed recording-handoff after 53d05a0a, as the verification of the criterion names those runs.

## c5

- Command: `plan-bundle.py validate` on the fixture family.
- Observed: 0 findings, and each member also validates alone.
- Limits: the script ran with `python3 -I`, not `uv run`.

# Could not check

- A new run of the family case on the delivered skill text with more than two runs, which needs a paid run.
