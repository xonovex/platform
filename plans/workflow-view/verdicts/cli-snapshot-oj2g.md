---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the Snapshot of a bundle in agent-cli
description: The Snapshot keeps the last valid view, counts by its rules, stops on older schemas, keeps the status output, lists attention in roadmap order and marks a run in progress by the changes it saw; all six criteria pass at the head of main c9888045.
generated: {by: validating-work-item/7.0.0, at: 2026-11-27T12:05:57Z}
work: work/cli-snapshot-oj2g
worktree_hash: 5a3d4cf611a43d8b1e12efb8de6ea5460e6eed60
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "go test -count=1 -v ./internal/workflow/ ./internal/workflow/snapshot/ at c9888045: TestAnInvalidReadKeepsTheLastValidView, TestABundleThatWasNeverValidHoldsOnlyItsFindings and TestEachMemberOfAFamilyKeepsItsOwnView pass, and TestSnapshotKeepsTheLastValidViewOfABundle and TestSnapshotOfAFamilyFollowsTheRoadmap pass through the fake host."
  - criterion: c2
    result: pass
    evidence: "TestSnapshotOfTheFixtureBundle against snapshot/testdata/order-refunds.golden.json and TestEveryCountFollowsItsRule pass, and every count re-derived by hand from the order-refunds fixture matches the golden file."
  - criterion: c3
    result: pass
    evidence: "TestWorkflowStatusStopsOnSchemasThatLackAKey in agent-cli-go:ci-integration at c9888045 exits 1 for status and serve with a verdict schema that lacks source, names the key and the xonovex-workflow plugin, and does not mention the bundle; the TestOutdatedSchemas unit tests pass."
  - criterion: c4
    result: pass
    evidence: "TestWorkflowStatusKeepsItsOutput passes 4 of 4 and its plugin-schema integration twin 4 of 4, and binaries built from 9b0ebd8a and from c9888045 print byte-identical text and JSON status for order-refunds and shop."
  - criterion: c5
    result: pass
    evidence: "TestTheAttentionListHoldsEveryOpenEntry, TestSnapshotOfTheFixtureFamily, TestSnapshotOfAFamilyFollowsTheRoadmap and TestSnapshotOfTheEvalFamilyFollowsItsRoadmap pass; the attention list of order-refunds holds exactly its open entries and the family follows its roadmap, not name order."
  - criterion: c6
    result: pass
    evidence: "TestSnapshotMarksARunInProgressWhenAFileChangesBetweenReads through the fake host with file times, and the fold tests over sequences of reads in snapshot/fold_test.go, pass at c9888045: no mark on a first read or for log, index.md and log.md, a mark after a change, kept until a log entry not older than the newest change."
change_hash: 45185f2f9c1c00708b3d222c00deff4f601d7e8f
change_hash_method: git
---

# Result

All six criteria pass at the head of main c9888045 on Linux; ci-check (63 tasks) and ci-integration pass in the Nix shell. This verdict replaces the verdict at the delivered commit 98dea852, because c6 was restated by decisions/run-in-progress-signal-3inw and its rule was replaced in commit 97d9abca, whose change hash is e7af0eb9f334; the change hash above is the one of 98dea852.

# Criteria

## c1

- Observed: a failing read keeps the last valid view with the instant it went out of date and the findings, for a bundle and for each member of a family.
- Limits: the fake host covers a family only on valid reads; the failing member is covered in memory.

## c2

- Observed: the counts of the fixture bundle match the golden file and a count by hand.
- Limits: one fixture bundle; zero counts are covered by the phase tests.

## c3

- Observed: the stop comes before any read of a bundle.
- Limits: one missing key was exercised end to end.

## c4

- Observed: the status output of the code before the delivery and of the head of main is byte-identical.
- Limits: the golden files came with the delivery.

## c5

- Observed: the attention list holds every open entry and no settled one.
- Limits: a blocked criterion also counts as failing, which is stricter than the criterion and tested.

## c6

- Observed: the rule of the restated criterion, including a removed file and a family member.
- Limits: fake times and in-memory reads; the server run is covered by the verdict of work/run-in-progress-mark-zesa.

# Could not check

- A mutation of the code, which the run did not edit.
