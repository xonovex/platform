---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the library derivations
description: The proof state, the next step, the import rules, the unchanged stages, the traces and the FIXME notes of shared-workflow-go pass every criterion.
generated: {by: validating-work-item/7.0.0, at: 2026-11-26T19:09:40Z}
work: work/library-derivations-grhm
worktree_hash: b838bd73ca639d2be371ae651fb9301f335b0035
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "go test ./pkg/progress/... in packages/library/shared-workflow-go passes TestProofIsProvenOnlyWhenIndependentPassingAndMatching with 16 cases over sources, outcomes, git and none methods and matching and differing hashes."
  - criterion: c2
    result: pass
    evidence: "go test ./pkg/next/... passes TestItemFollowsThePreconditionsOfTheSkills with 30 in-memory cases, including dependencies with no verdict, a self-check, a failing and an incomplete verdict."
  - criterion: c3
    result: pass
    evidence: "npx moon run shared-workflow-go:go-test-arch --force passes; go list shows only the declared edges for next, trace, provenance, activity and body."
  - criterion: c4
    result: pass
    evidence: "The stage record pkg/progress/testdata/stages.json equals the stages computed by the code at 955a6e2f for 71 bundles, and TestStageOfEveryFixtureItemIsUnchanged passes at this tree."
  - criterion: c5
    result: pass
    evidence: "go test ./pkg/trace/... passes TestQuestionsWithoutAnAnsweringDecisionAreOpen and TestPageCorrectionsWithoutADispositionAreOpen over answered, unanswered and superseded cases."
  - criterion: c6
    result: pass
    evidence: "go test ./pkg/body/... passes TestFileNotesFindEachNoteForm and TestFileNotesIgnoreEveryOtherMention, and TestTheLibraryFindsTheNotesOfTheValidator equals plan-bundle.py fixme on 80 bundles."
change_hash: 9abfb0866e7a9cd3d1f8d91095518fb91a7da802
change_hash_method: git
---

# Result

All six criteria pass at this tree. The checks found three judgements that the criteria do not fix: a verdict without a result for every criterion is incomplete and not proven, a question of a research file that is deprecated or corrected is not listed, and a decision that answers a question counts whatever its state.

# Criteria

## c1

- Command: `go test ./pkg/progress/... -count=1` in `packages/library/shared-workflow-go`.
- Observed: `Proven` needs an independent source, a passed outcome and a matching hash; a verdict whose two methods are none is not checkable.
- Limits: a verdict with none on only one of its methods takes its freshness from the target the caller gives.

## c2

- Command: `go test ./pkg/next/... -count=1`.
- Observed: the order of the implement preconditions follows the preconditions reference of implementing-work-item, and a dependency without an independent passing verdict is a blocker.
- Limits: preconditions that need a worktree, the settings or installed skills cannot be derived from a bundle and are not modelled.

## c3

- Command: `npx moon run shared-workflow-go:go-test-arch --force`, `go list -f '{{.Imports}}'` and a search for host and clock calls.
- Observed: every new edge is in the import table, and no host or clock call is in the new packages.
- Limits: the arch test bans the listed standard packages and clock functions only.

## c4

- Command: the stage integration test run in a checkout of 955a6e2f with the record copied in, and `TestStageOfEveryFixtureItemIsUnchanged` at this tree.
- Observed: the old code gives the recorded stage for all 73 items of 71 bundles; a mutated record fails.
- Limits: bundles under `plans/` are not in the record.

## c5

- Command: `go test ./pkg/trace/... -count=1`.
- Observed: open questions are those no current decision answers; open page corrections are those without a disposition of revising-plan with the research file as source and the correction as item.
- Limits: questions of deprecated or corrected research files are left out, and the state of an answering decision is not read.

## c6

- Command: `go test ./pkg/body/... -count=1` and `npx moon run shared-workflow-go:go-test-integration --force`.
- Observed: the note forms and the excluded mentions follow the marker rule, and about 30 extra edge cases agree with `plan-bundle.py fixme`.
- Limits: edge cases that the rule text leaves open follow the Python reference.

# Could not check

- The golden test of `agent-cli workflow status` that the stage decision asks for, which is a criterion of work/cli-snapshot-oj2g.
