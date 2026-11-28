# Version-control operations

A workflow step that needs version control names one of the operations below, never a command. The version-control skill of the work repository gives the commands under the same names.

## Who serves an operation

The first of these that applies serves it:

1. **A version-control skill**: the installed skill for the technology of the work repository, chosen by its name and description, such as **using-git** for git.
2. **The invoker**: a result in the request, or from a script that does the version-control work itself. Use it as given.
3. **Nobody**: the step takes the fallback below and carries on.

A missing version-control skill never stops a step by itself, and loading one is never a precondition.

## The operations

| Operation | Returns | When nobody serves it |
| --- | --- | --- |
| current state | For a repository directory: the current branch, the current revision with its date, the default branch of its remote, and the uncommitted files, untracked ones included. | The entry step confirms the directory the step writes to instead of a branch. No revision is recorded. |
| worktree list | The worktrees of a repository, each with its path and branch. | The work happens in the directory the invoker names instead of a worktree. |
| worktree create | A new worktree with its path and branch: on a new branch from a named base, named from a feature name, or on an existing branch that has no worktree. | The work happens in the directory the invoker names. |
| worktree remove | The named worktree removed; its branch stays. | Nothing is removed. |
| base diff | The file list with the size of each change, and the full diff, of the worktree's content against the revision it sits on, unless the invoker names another base. Untracked files count. | The reader reads the files of the directory instead and names them. |
| content hash | One hash of the exact content of the worktree: every file outside the ignore rules, untracked files and deletions included. It leaves the staging state untouched, is stable while the content stays the same, and equals the hash of the committed content after a commit of exactly that content. | The verdict records `worktree_hash_method: none` and no `worktree_hash`. Freshness is not checkable. |
| change hash | One hash of the base diff that stays the same when the change lands unchanged on a main line that has moved. An empty diff has none. | The verdict records `change_hash_method: none` and no `change_hash`. |
| commit | A new commit with a message from a file, with the project's hooks running: of the worktree's whole content, or of only the named paths as they stand in the worktree, with no other staged content. | Delivery writes its files and applies nothing. |

A plain directory has no ignore rules, so a hash of all its files would change for reasons unrelated to the work. No step hashes it.

## Hash methods and comparison

A verdict names the method of each hash: the technology of the skill that served it, such as `git`, or `none` when nobody did. A hash that the invoker supplies keeps the method of the technology that computed it, such as `git` for a hash from a git repository.

- Compare a hash only with a hash of the same method, as plain strings. Equal is a match, different is stale.
- A `none` method, or two different methods, is never a match and never stale: freshness is not checkable.
- Files that a check writes outside the ignore rules change the content hash. The version-control skill names the traps of its own commands.

## Reporting

The report of a step names, for each operation it used, who served it: the skill by name, the invoker, or nobody with the fallback taken.
