# The worktree and the branch

A work item has one worktree and one branch in its work repository. All edits for the item happen there. Nothing is committed, so the worktree holds the whole change until delivery. The worktree operations are those of the version-control reference of **recording-handoff**, served by the version-control skill of the work repository, such as **using-git**, when one is installed.

## Contents

- Naming
- Location
- Finding or creating the worktree
- Without version control
- State during the run

## Naming

The worktree create operation of the version-control skill names the directory and the branch. Use the work file's name as the feature name, for example `capped-total-api-7k2f`, because the people reading the branch list find the work item by it.

## Location

The project's instructions say where worktrees live. The default is the location that the version-control skill names, for example a sibling of the clone such as `../shop-api-feature-capped-total-api-7k2f`. Use the project's location when it gives one.

## Finding or creating the worktree

1. Take the worktree list operation for the repository and look for the branch.
2. When the worktree exists, use it. The entry step names its branch and its uncommitted files; those files are the work already done, or changes of other origin that this run leaves alone.
3. When none exists, take the worktree create operation from the base branch the invoker confirms. Creating a local worktree is not an outward effect. Say in the report that you created it, with the path and the base.
4. When the branch exists without a worktree, take the worktree create operation for that branch after the invoker confirms.

Never switch the main clone's branch to do the work, and never reuse the worktree of another work item.

When the plan directory and the work repository are the same repository, the base branch is the one branch the invoker confirms for the main checkout, and the worktree's branch, created from it for this work item, needs no second confirmation. A worktree made from the base branch also holds a tracked copy of `plans/`. Read decisions and the work file from the main checkout's bundle, write the notes and the log entry only there, and leave the worktree's copy of `plans/` untouched, because an edit there is lost with the worktree and never reaches the bundle.

## Without version control

When no version-control skill and no invoker serves the worktree operations, the work happens in the directory the invoker names instead of a worktree. This is not a blocker: carry on, and say in the report that no version control served the work. The notes record that directory as `worktree` and have no `branch`. When the invoker names no directory, ask for one; an unattended run stops after the read-only work and reports the question.

## State during the run

- Changes stay uncommitted and unstaged.
- Another process may have left uncommitted files in the worktree. Name them at the start, leave them as they are and keep them out of your summary of what changed.
- The notes file records the worktree path and the branch as they were at the end of the run.
