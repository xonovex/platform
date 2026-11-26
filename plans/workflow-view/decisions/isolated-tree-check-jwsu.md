---
type: Workflow Decision
schema: workflow/decision/1
title: An isolated tree check through a version-control port
description: The viewer checks a verdict against its worktree only when asked, through a version-control port whose git adapter writes nothing to the repository.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:14:21Z}
verified: {by: human:deorder, at: 2026-11-25T23:14:21Z}
state: settled
depends_on:
  - decisions/derivation-placement-wigl
  - decisions/web-delivery-gj26
  - decisions/vcs-neutral-workflow-4lqm
supersedes:
  - decisions/tree-check-pcma
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
  - id: tree-hash
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/validating-work-item/references/tree-hash.md
    title: Tree hash of a worktree
answers:
  - research: research/whole-bundle-view-4hki
    question: tree-check
---

# Decision

When a person asks the viewer to check an item or the whole bundle, the agent-cli core shall ask a tree-check port that names no version-control technology, and the adapter selected for the worktree's technology shall return the worktree's content hash computed by the same method that produced the verdict's hash, or the hash of the delivered work when the worktree no longer exists, or a reason it cannot check; the git adapter shall run `git add -A` and `git write-tree` with a temporary index, a temporary object directory that reads the repository's objects as an alternate, the LFS store redirected through git's configuration environment and fsmonitor switched off, all in a temporary directory it removes afterwards, only for worktrees that its repository lists, so that the repository keeps its files apart from modification times; and the view shall show matches, differs, worktree elsewhere or not checked with the time of the check.

# Reason

The validator's routine with only a temporary index writes new blobs and trees into the repository when the worktree changed after its verdict, and a `-c lfs.storage` option does not reach the LFS filter;[^critique] the lead's test in scratch repositories showed that a temporary object directory with the real one as an alternate and the LFS store set through `GIT_CONFIG_COUNT`, `GIT_CONFIG_KEY_0` and `GIT_CONFIG_VALUE_0` give the validator's exact hash and leave `.git` with the same files.[^tree-hash] The port, the adapters for each technology and the states are kept from the superseded decision.

# Options considered

| Option                               | Gains                                                             | Costs                                                                            |
| ------------------------------------ | ----------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| A. A fully isolated routine (chosen) | The check writes nothing to the repository; the hash is identical | A more involved adapter that passes an environment to git                        |
| B. Accept unreachable objects        | No change                                                         | A read-only viewer writes to the repository on every check of a changed worktree |

# Holds either way

- The library compares hashes as values and never runs a version-control command.
- A check writes nothing to the bundle.

[^critique]: Viewer plan, round one, finding 1

[^tree-hash]: Tree hash of a worktree, lines 16 to 21
