---
type: Workflow Decision
schema: workflow/decision/1
title: Proof of delivered work by its commit
description: When a worktree is gone, the git adapter searches the repository's history for a commit whose tree equals the verdict's hash.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:15:27Z}
verified: {by: human:deorder, at: 2026-11-25T23:15:27Z}
state: settled
status: deprecated
superseded_by: decisions/change-proof-fp4h
depends_on:
  - decisions/isolated-tree-check-jwsu
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
  - id: handoff
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/preparing-delivery/references/handoff.md
    title: Delivery handoff
answers: []
---

# Decision

When a tree check finds that an item's worktree no longer exists, the git adapter shall search, without writing, the commits reachable from any ref of the work repository for one whose tree equals the verdict's hash, and the view shall show the item as delivered in that commit when one is found and as not provable when none holds the verified tree.

# Reason

The delivery rules give the commit command only when the worktree's hash equals the verdict's, so the delivered commit's tree equals the verdict's hash;[^handoff] after cleanup deletes the worktree and the branch, a merge or a rebase keeps that commit reachable, while a squash merge leaves no commit with the verified tree, which a recorded commit id would not fix either.[^critique] No workflow step runs when a commit is applied, so a search needs no new writer.

# Options considered

| Option                                            | Gains                                                                                         | Costs                                                                              |
| ------------------------------------------------- | --------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| A. Find the delivered commit by its tree (chosen) | No new record or step; works after cleanup for merges and rebases; honest about squash merges | A history search for each delivered item; squash-merged work shows as not provable |
| B. Record the delivered commit                    | Direct lookup                                                                                 | A writer in the core plugin or a new step; the commit can still become unreachable |
| C. The delivered branch only                      | No change                                                                                     | Every delivered item shows not checked after cleanup                               |

[^critique]: Viewer plan, round one, finding 5

[^handoff]: Delivery handoff, line 14
