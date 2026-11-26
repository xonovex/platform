---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the snapshot of a bundle
description: The agent-cli workflow core checks the schema contract before it reads a bundle and folds each read into one Snapshot with counts, phases, attention, roadmap order and a run-in-progress mark, in commit 98dea852.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T22:54:03Z}
work: work/cli-snapshot-oj2g
worktree: ../xonovex-platform-feature-cli-snapshot-oj2g
branch: xonovex-platform/feature/cli-snapshot-oj2g
tasks:
  - id: snapshot
    concern: snapshot core
    summary: Added the pure package internal/workflow/snapshot that folds a read into a Snapshot, keeps the last valid view of each bundle and family member with the time it went out of date, counts each rule, builds eight phases and the attention list, and orders a family by its roadmap.
  - id: edge
    concern: host edge and contract
    summary: Reader.Snapshot reads the bundle, the clock and the file times through the host port, the contract check runs on every schema load and stops with OutdatedSchemasError, and open.Bundle returns the source it read so the notes and the model come from one read.
  - id: goldens
    concern: unchanged status output
    summary: Recorded the text and JSON of workflow status for the order-refunds fixture and the shop family before the change and compared them in unit and integration tests.
  - id: schema-error-once
    concern: outdated-schema error
    summary: Made workflow status and serve print the outdated-schema error once without the usage text, in commit 5000d876.
decision_notes:
  - decision: decisions/schema-contract-check-bmnf
    location: packages/tooling/cli/agent-cli-go/internal/workflow/schemas.go:93
    note: The contract check runs where the schemas are resolved, so every command stops before it reads a bundle; a plugin without a roadmap schema now stops instead of warning.
  - decision: decisions/invalid-bundle-mlma
    location: packages/tooling/cli/agent-cli-go/internal/workflow/snapshot/snapshot.go:150
    note: A failing read keeps the previous view of that bundle and the time of its first failing read, so the time stays the same while reads keep failing.
  - decision: decisions/derivation-placement-wigl
    location: packages/tooling/cli/agent-cli-go/internal/workflow/snapshot.go:23
    note: The clock and the file times are read here at the edge and passed into the pure snapshot package.
  - decision: decisions/stage-unchanged-44vw
    location: packages/tooling/cli/agent-cli-go/internal/cmd/workflow_golden_test.go:30
    note: The goldens were recorded with the code before the change and are compared byte for byte, so Prettier is told to leave them alone.
checks:
  - command: npx moon run agent-cli-go:ci-check shared-workflow-go:ci-check --force
    result: passed, 75 tasks
  - command: npx moon run agent-cli-go:ci-integration --force
    result: passed, 2 tasks
  - command: git commit (pre-commit ci-check on the affected projects)
    result: passed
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

The viewer can render one Snapshot per read: the last valid view of each bundle and family member, the counts, eight phases with a status, the attention list and a mark for a run in progress. Choices that no decision covered: the fixtures are embedded in a test-support package so unit tests read no files; bundles the roadmap does not list come after the listed ones in name order; a run is in progress when a regular file outside `log/` and the generated indexes is newer than the latest log entry, at whole seconds; a phase needs the person when the attention list has an entry for it; and the checks input is keyed by bundle path for the tree check.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                                                                      | State |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----- |
| `c1`      | `TestAnInvalidReadKeepsTheLastValidView`, `TestABundleThatWasNeverValidHoldsOnlyItsFindings`, `TestEachMemberOfAFamilyKeepsItsOwnView` and `TestSnapshotKeepsTheLastValidViewOfABundle` with a fake host pass | met   |
| `c2`      | `TestSnapshotOfTheFixtureBundle` against its golden and `TestEveryCountFollowsItsRule` pass                                                                                                                   | met   |
| `c3`      | `TestWorkflowStatusStopsOnSchemasThatLackAKey` in the integration tier exits 1 and names xonovex-workflow                                                                                                     | met   |
| `c4`      | `TestWorkflowStatusKeepsItsOutput` and its integration twin match goldens recorded before the change                                                                                                          | met   |
| `c5`      | `TestTheAttentionListHoldsEveryOpenEntry`, `TestSnapshotOfTheFixtureFamily` and `TestSnapshotOfTheEvalFamilyFollowsItsRoadmap` pass                                                                           | met   |
| `c6`      | `TestARunIsInProgressWhenAFileIsNewerThanTheLatestLogEntry` and `TestSnapshotMarksARunInProgressByTheFileTimes` pass                                                                                          | met   |
