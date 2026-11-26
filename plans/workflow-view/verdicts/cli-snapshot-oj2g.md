---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the snapshot of a bundle
description: The snapshot keeps the last valid view, follows each count and attention rule, stops on outdated schemas, keeps the status output and marks a run in progress; every criterion passes.
generated: {by: validating-work-item/7.0.0, at: 2026-11-26T19:38:55Z}
work: work/cli-snapshot-oj2g
worktree_hash: 2d2cbb74ec37d95fed1a46ff2c8d07d82ab3054b
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "go test ./internal/workflow/... in packages/tooling/cli/agent-cli-go passes TestAnInvalidReadKeepsTheLastValidView, TestABundleThatWasNeverValidHoldsOnlyItsFindings, TestEachMemberOfAFamilyKeepsItsOwnView and TestSnapshotKeepsTheLastValidViewOfABundle with a fake host."
  - criterion: c2
    result: pass
    evidence: "TestSnapshotOfTheFixtureBundle and TestEveryCountFollowsItsRule pass, and the counts of internal/workflow/snapshot/testdata/order-refunds.golden.json agree with a count by hand of the order-refunds fixture files."
  - criterion: c3
    result: pass
    evidence: "npx moon run agent-cli-go:ci-integration passes TestWorkflowStatusStopsOnSchemasThatLackAKey; by hand, a skills copy without source in the verdict schema exits 1 naming xonovex-workflow, also for a missing bundle path."
  - criterion: c4
    result: pass
    evidence: "workflow status built at 9b0ebd8a and at this tree prints byte-equal text and JSON for the order-refunds and shop fixtures, equal to internal/cmd/testdata/workflow-status/."
  - criterion: c5
    result: pass
    evidence: "TestTheAttentionListHoldsEveryOpenEntry and TestSnapshotOfTheFixtureFamily pass; the six attention entries of order-refunds are each open in the fixture, and shop lists payments-api before checkout-ui as its roadmap does."
  - criterion: c6
    result: pass
    evidence: "TestARunIsInProgressWhenAFileIsNewerThanTheLatestLogEntry and TestSnapshotMarksARunInProgressByTheFileTimes with a fake host of file times pass."
change_hash: 45185f2f9c1c00708b3d222c00deff4f601d7e8f
change_hash_method: git
---

# Result

All six criteria pass at this tree. The status command now stops on schemas that lack a key the library reads, where the code before the change printed the status; with complete schemas its output is byte-equal to the output before the change.

# Criteria

## c1

- Command: `go test ./internal/workflow/... -count=1 -v` in `packages/tooling/cli/agent-cli-go`.
- Observed: a failing read keeps the earlier view with the time of the first failing read and the findings; a never-valid bundle holds only findings; family members keep their own views.
- Limits: in-memory files only; a first read that fails with an error returns the error.

## c2

- Command: the golden and rule tests of `internal/workflow/snapshot`, and a count by hand of the fixture.
- Observed: questions, decisions, success criteria, revisions, findings, work items, attention and proof classes in the golden equal the counts of the fixture files.
- Limits: counts that are zero in the fixtures, such as prepared, met and proven, are not checked against a non-zero golden.

## c3

- Command: `npx moon run agent-cli-go:ci-integration` and a run by hand on a skills copy without `source` in the verdict schema.
- Observed: exit 1 with a message that names the missing key and the xonovex-workflow plugin; the binary at 9b0ebd8a printed the status on the same schemas.
- Limits: the installed-plugin branch is covered by a unit test only.

## c4

- Command: `workflow status` with and without `--json` from binaries built at 9b0ebd8a and at this tree, compared with `cmp`.
- Observed: all eight outputs are byte-equal to each other and to the goldens.
- Limits: only valid fixture bundles were compared.

## c5

- Command: the attention and family golden tests of `internal/workflow/snapshot`, and a reading of the fixture files.
- Observed: one open decision, failing criterion, finding, question, page correction and FIXME note, each open in the fixture; the family follows its roadmap.
- Limits: the fixture goldens hold no research correction; a unit test covers that case.

## c6

- Command: `go test ./internal/workflow/... -run 'RunIsInProgress|MarksARunInProgress'`.
- Observed: a file a second or more newer than the latest log entry marks a run; the log and the generated indexes do not.
- Limits: no real file system and clock; times compare in whole seconds.

# Could not check

- Counts beyond the fixtures, such as prepared, met and proven with non-zero values.
