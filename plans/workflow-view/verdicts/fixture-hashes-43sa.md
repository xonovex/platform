---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the quoted fixture hashes
description: No fixture verdict holds an integer hash and only the six affected bundles change their findings as stated, the parity suite passes, and the four output baselines describe the final skill text within the cap, but validating-work-item fails its pooled comparison; two of three criteria pass.
generated: {by: validating-work-item/7.0.0, at: 2026-11-27T15:48:40Z}
work: work/fixture-hashes-43sa
worktree_hash: 42f4e99f3cec5567291c46e7a37e37ee04148131
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "plan-bundle.py validate --format json over the 59 fixture bundles with a plan.md at 49581c7c and at 9b07d111 differs in exactly six bundles, the five of preparing-delivery and validating-work-item/a-rerun-replaces-the-verdict, where the integer finding at verdicts/retry-from-settings-7k2f.md:8 gives way to 'verdicts/index.md generated file is missing'; the other 53 are identical, and rg finds no unquoted all-digit worktree_hash under packages."
  - criterion: c2
    result: pass
    evidence: "nix develop --offline --command npx moon run shared-workflow-go:ci-integration --force completed 7 tasks with exit 0; TestTheLibraryAgreesWithTheValidator compared 81 bundles and TestTheStageRecordHoldsEveryFixtureBundle 79."
  - criterion: c3
    result: fail
    evidence: "The four baselines in evaluations/ at 534dfead carry the inputs digest that a dry run of the current skill directory gives, and the 21 cost histories under .agent-eval/results/pooled/rebase-43sa sum to 29.7464 of the approved 35 US dollars; agent-eval baseline compare passes for preparing-delivery (bound -0.024), recording-handoff (-0.088) and settling-questions (-0.073) and reports a regression for validating-work-item, difference -0.046 and lower bound -0.1212 over three current halves against the tolerance of -0.10."
change_hash: 4ea71b8be9b38b67ea2baee17f5c41d597b899f5
change_hash_method: git
---

# Result

Two of three criteria pass at the delivered commit 9b07d111, on main as 48571831, with the baselines at 534dfead, on Linux. c3 fails on the pooled comparison of validating-work-item.

# Criteria

## c1

- Command: `plan-bundle.py validate --format json` over each fixture bundle in a detached worktree at 49581c7c and in the feature worktree, compared with the exit code.
- Observed: one finding changes in each of the six bundles, and nothing else changes.
- Limits: the check covers the 59 bundles that have a `plan.md`. The commit also adds the six bundles to `pkg/progress/testdata/stages.json`, which the criteria do not name and the parity suite reads.

## c2

- Command: `shared-workflow-go:ci-integration --force`, run alone.
- Observed: 7 tasks pass, and the run left no untracked file.
- Limits: the suite proves parity between the library and the validator, not the baselines.

## c3

- Command: dry runs for the inputs digest, `agent-eval baseline compare` of the current halves for each skill, and a sum of the cost histories.
- Observed: the digest matches with the run settings of the halves, which include `--run-budget-usd 0.6` for preparing-delivery; three comparisons pass and validating-work-item fails, also with only two halves (bound -0.1293).
- Limits: the digest proves the inputs, not the runs; the tool says more runs of each case would narrow the bound, and both sides ran the same skill text.

# Could not check

- The runs themselves beyond their recorded results; no paid run was started.
