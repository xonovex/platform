---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the tree check port
description: agent-cli checks a verdict against its worktree or its delivered change through a port with a git adapter that writes nothing to the repository, in commit b94e03e7.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T22:54:03Z}
work: work/tree-check-port-3txn
worktree: ../xonovex-platform-feature-tree-check-port-3txn
branch: xonovex-platform/feature/tree-check-port-3txn
tasks:
  - id: core
    concern: tree-check core
    summary: Added the port treecheck.Adapter and the Checker, which chooses the adapter by the hash method of the verdict and reports not checked, not checkable, hashed, elsewhere, delivered or not provable with the reason, and carried the result into the Snapshot.
  - id: git
    concern: git adapter
    summary: Added the git adapter, which computes the content hash with the objects, the LFS store and the hooks redirected into a temporary directory, and finds a delivered change on the main line in one pipeline of git log and git patch-id.
  - id: host
    concern: process host
    summary: Added oshost.System.Pipe to shared-launch-go, a pipeline with its own environment that fails like the pipefail option of a shell, and its fake.
  - id: routine-from-reference
    concern: hash routine source
    summary: Made the integration tests read the content and change hash routines from the using-git reference, in commit 9b992b4b.
decision_notes:
  - decision: decisions/isolated-tree-check-jwsu
    location: packages/tooling/cli/agent-cli-go/internal/workflow/treecheck/git/git.go:107
    note: Every write of the content hash goes into a temporary directory that is removed afterwards, so a check leaves the repository and its LFS store unchanged.
  - decision: decisions/change-proof-fp4h
    location: packages/tooling/cli/agent-cli-go/internal/workflow/treecheck/git/git.go:166
    note: One pipeline over the first-parent history gives the change hash of every commit, the same values as the validator's command commit by commit.
  - decision: decisions/unserved-operations-rfr2
    location: packages/tooling/cli/agent-cli-go/internal/workflow/treecheck/treecheck.go:148
    note: A verdict with the method none never reaches an adapter and is not checkable with the reason.
  - decision: decisions/vcs-neutral-workflow-4lqm
    location: packages/tooling/cli/agent-cli-go/internal/workflow/treecheck/treecheck.go:194
    note: The adapter comes from the hash method of the verdict, so a method that no adapter serves is not checked instead of being hashed by git.
checks:
  - command: npx moon run agent-cli-go:ci-check shared-launch-go:ci-check agent-operator-go:ci-check agent-eval-go:ci-check --force
    result: passed, 117 tasks
  - command: npx moon run agent-cli-go:ci-integration shared-launch-go:ci-integration --force
    result: passed, 11 tasks, with git lfs 3.8.1
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
  - criterion: c3
    result: met
  - criterion: c4
    result: met
---

# Summary

The viewer can show whether a verdict still matches its worktree, or, when the worktree is gone, which commit on the main line delivered its change. Wiring the git adapter into the server and answering a check request belong to work/workflow-serve-t6to. Choices that no decision covered: the main line is the remote default branch and the local branch of the same name, so a change delivered but not yet pushed is found; a relative worktree path resolves against the checkout that holds the bundle; a worktree that git lists as prunable counts as gone; the content hash also drops inherited variables that point git at another repository; and the reader package of the architecture table is banned by exact match, so the tree-check core under it may be imported.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                                  | State |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----- |
| `c1`      | `TestTheContentHashEqualsTheValidatorsRoutine` on a scratch repository with modified, untracked, deleted, LFS and CRLF-normalized files                                   | met   |
| `c2`      | `TestACheckOfAChangedWorktreeWritesNothingToTheRepository` lists every file and size of `.git`, LFS store included, before and after; removing the redirects made it fail | met   |
| `c3`      | `TestAHashOfAnotherMethodIsNotCheckedWithTheReason` and `TestAHashOfTheMethodNoneIsNotCheckableWithTheReason` with a fake adapter                                         | met   |
| `c4`      | `TestARebasedDeliveryIsFoundByItsChangeHash` and `TestAConflictResolvedRebaseIsNotProvable` on scratch repositories                                                       | met   |
