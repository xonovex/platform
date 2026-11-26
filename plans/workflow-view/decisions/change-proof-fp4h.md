---
type: Workflow Decision
schema: workflow/decision/1
title: Proof of delivered work by its change
description: A verdict also records the hash of its change against the base, and when the worktree is gone the viewer finds the delivered commit on main by that change hash.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T00:21:17Z}
verified: {by: human:deorder, at: 2026-11-26T00:21:17Z}
state: settled
depends_on:
  - decisions/isolated-tree-check-jwsu
  - decisions/key-set-restated-np4y
  - decisions/vcs-operations-wuoh
supersedes:
  - decisions/delivered-proof-vkm6
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-two-terg.md
    title: Viewer plan, round two
answers: []
---

# Decision

When validating-work-item writes a verdict, it shall also record `change_hash` and `change_hash_method`, the hash of the checked change against its base computed by the version-control skill of the work repository (for git, the patch identifier of the diff), in addition to the keys of decision key-set-restated-np4y; and when a tree check finds that an item's worktree no longer exists, the adapter shall search, without writing, the commits of the work repository's main line for one whose change has that hash, and the view shall show the item as delivered in that commit when one is found and as not provable when none is, as after a rebase that resolved conflicts.

# Reason

Every commit on `origin/main` has a single parent, so work lands by direct push or rebase onto a main line that has moved, which changes the tree the superseded decision searched for while the change stays the same; a hash of the change survives a rebase without conflicts, and a conflict-resolved rebase honestly cannot prove that the checked change landed unchanged.[^critique]

# Options considered

| Option                                   | Gains                                | Costs                                                                                          |
| ---------------------------------------- | ------------------------------------ | ---------------------------------------------------------------------------------------------- |
| A. Prove delivery by the change (chosen) | Works with direct pushes and rebases | A new verdict key computed through the version-control skill; a search by change on each check |
| B. Keep the tree search                  | No change                            | Most delivered items here show not provable                                                    |
| C. Record the delivered commit           | Direct lookup                        | No step runs when work lands; a later rebase changes the commit                                |

[^critique]: Viewer plan, round two, finding 25
