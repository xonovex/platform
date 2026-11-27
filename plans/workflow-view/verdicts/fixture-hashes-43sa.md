---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the quoted fixture hashes
description: No fixture verdict holds an integer hash and only the six affected bundles change their findings as stated, the parity suite passes, and the four output baselines describe the final skill text and pass the pooled comparison within the raised cap; all three criteria pass.
generated: {by: validating-work-item/7.0.0, at: 2026-11-27T16:36:33Z}
work: work/fixture-hashes-43sa
worktree_hash: 42f4e99f3cec5567291c46e7a37e37ee04148131
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "plan-bundle.py validate --format json over the 59 fixture bundles at 49581c7c and in the worktree at 9b07d111 differs in exactly six bundles, the five of preparing-delivery and validating-work-item/a-rerun-replaces-the-verdict, where the integer finding at verdicts/retry-from-settings-7k2f.md:8 gives way to 'verdicts/index.md generated file is missing' with the same exit code; the other 53 are byte-identical, and grep finds no all-digit worktree_hash under packages/runtime/plugin."
  - criterion: c2
    result: pass
    evidence: "nix develop --offline --command npx moon run shared-workflow-go:ci-integration --force exits 0; TestTheLibraryAgreesWithTheValidator compared 81 bundles and TestTheStageRecordHoldsEveryFixtureBundle 79, and git status is empty afterwards."
  - criterion: c3
    result: pass
    evidence: "The dry-run inputs digest of each current skill directory equals its baseline in evaluations/ (eec32f59, 46993aef, 8d41edc2, 1a8a8a5e); agent-eval baseline compare of the current halves reports no regression for preparing-delivery (-0.024), recording-handoff (-0.088), settling-questions (-0.073) and validating-work-item with five halves (-0.0885), each exit 0; the 26 cost histories under .agent-eval/results/pooled/rebase-43sa sum to 36.679 of the approved 50 US dollars."
change_hash: 4ea71b8be9b38b67ea2baee17f5c41d597b899f5
change_hash_method: git
---

# Result

All three criteria pass at the delivered commit 9b07d111, on main as 48571831, with the baselines at 534dfead, on Linux. This verdict replaces the one that recorded c3 as failed.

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
- Observed: the digests match and every comparison passes; validating-work-item fails with halves 1 and 2 (-0.129) and with halves 1 to 3 (-0.121) and passes with all five.
- Limits: the pass of validating-work-item rests on three halves added after the first comparison failed. The log entries record the cap of 35 at 15:44:58Z and the raise to 50 at 16:34:00Z, after the halves they cover had started, so the files alone do not show that each half started under an approved cap; the operator gave both approvals in the session before the runs.

# Could not check

- The runs themselves beyond their recorded results; no paid run was started.
