---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the tree check port
description: The git adapter gives the validator's hash and writes nothing to the repository, another method or none reports its reason, and a rebased delivery is found by its change hash; every criterion passes.
generated: {by: validating-work-item/7.0.0, at: 2026-11-26T20:49:22Z}
work: work/tree-check-port-3txn
worktree_hash: fcab6e0d4de6ed882bbc440a7d12ce02b672f87e
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "go test -count=1 -tags=integration ./internal/workflow/treecheck/git/ in packages/tooling/cli/agent-cli-go passes TestTheContentHashEqualsTheValidatorsRoutine; an own overlay test with autocrlf, a symlink, an executable bit and a deleted LFS file gave equal hashes in the main checkout and a linked worktree."
  - criterion: c2
    result: pass
    evidence: "TestACheckOfAChangedWorktreeWritesNothingToTheRepository in packages/tooling/cli/agent-cli-go/internal/workflow/treecheck/git/git_integration_test.go passes, and fails on scratch overlays that remove the LFS store, object directory or index redirect."
  - criterion: c3
    result: pass
    evidence: "go test -count=1 ./internal/workflow/treecheck/ -run Method passes: a jj hash is not checked and none is not checkable, each with its reason and no adapter call."
  - criterion: c4
    result: pass
    evidence: "TestARebasedDeliveryIsFoundByItsChangeHash finds the rebased commit before and after the push with the worktree and branch removed, and TestAConflictResolvedRebaseIsNotProvable gives not provable."
change_hash: 128d0683a6034d9acd01af61e7be954350a96a18
change_hash_method: git
---

# Result

All four criteria pass at this tree, on Linux with git 2.56.0 and git-lfs 3.8.1.

# Criteria

## c1

- Command: `go test -count=1 -tags=integration -v ./internal/workflow/treecheck/git/`, and an own test through `go test -overlay`.
- Observed: the adapter hash equals the routine's hash for modified, untracked, deleted, ignored, LFS and CRLF-normalized files, by relative and absolute path.
- Limits: no submodules or sparse checkout; Linux only.

## c2

- Command: the integration test and three mutations of the adapter in an overlay under `/tmp`.
- Observed: the listing of the git directory, LFS store included, and of the worktree is equal before and after; each removed redirect makes the test fail.
- Limits: the listing holds paths and sizes, so a write that keeps a size is not seen.

## c3

- Command: `go test -count=1 -v ./internal/workflow/treecheck/ -run Method`.
- Observed: another method gives not checked and none gives not checkable, with the reason, and no adapter is asked.
- Limits: fake adapters only.

## c4

- Command: the two delivery integration tests on scratch repositories with a bare origin.
- Observed: the delivered commit is found on the local main line and on the origin after the push; a resolved conflict is not provable.
- Limits: one fast-forward shape; no merge commit or squash delivery.

# Could not check

- Other operating systems and versions of git and git-lfs.
- Squash or merge-commit delivery.
