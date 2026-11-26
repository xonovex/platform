# The tree hash

## Contents

- Computing the hash
- Reading the change
- The change hash
- Without version control
- Taking it twice
- When the checks write into the worktree
- How the hash is used later

## Computing the hash

The tree hash of a worktree identifies the exact content that a check ran against. Take it with the content hash operation that the version-control reference of **recording-handoff** defines, at the worktree root. The version-control skill of the work repository, such as **using-git**, gives the command. Record the hash exactly as printed in `worktree_hash`, and the technology of that skill in `worktree_hash_method`, `git` for git. A hash that the invoker supplies is recorded as given, with the method of the technology that computed it.

The hash covers untracked files and deletions, honors the ignore rules and leaves the real staging state untouched. The version-control skill names the trap of its own command; a command that reads the real staging state prints a hash that is not the worktree's.

The hash is stable. Taking it twice on an unchanged worktree gives one value, and any edit to a file outside the ignore rules changes it. After a commit of exactly that content, the committed content has the same hash, so the equality shows that the commit holds the content that was checked.

## Reading the change

To show the change that the hash stands for, take the base diff operation: the file list with the size of each change, and the full diff, against the revision the worktree sits on.

Read the diff against the criteria: which files and behaviors each criterion should reach, and which edits belong to no criterion. An edit that belongs to no criterion is not a failure of a criterion; mention it under `# Could not check` or in the reply when it looks like scope the plan did not ask for.

An empty diff means the worktree holds no change. Report it and stop, unless the invoker says the criteria are met by content already in the base. Another process may have left uncommitted files in the worktree: name them, and check the criteria against the whole tree, because the hash covers all of it.

## The change hash

The change hash identifies the change itself, so it stays the same when the change lands on a main line that has moved. A rebase without conflicts keeps it; a rebase that resolved conflicts changes it. Take it with the change hash operation over the same base diff, in the worktree, and record it as `change_hash`, with the same technology in `change_hash_method` as in `worktree_hash_method`. An empty diff has no change hash, so a run that goes on with an empty diff records `change_hash_method: none` and no `change_hash`.

## Without version control

When no version-control skill and no invoker serves the operations, the work is a plain directory with no tree to hash. This is no reason to stop. Read the files of the directory the invoker names instead of a diff, and name the files you read. Record `worktree_hash_method: none` and `change_hash_method: none` with no `worktree_hash` and no `change_hash`. Say in `# Result` that the freshness of the verdict cannot be checked.

## Taking it twice

Compute the hash before the first check and again after the last one, and record the first. The two values are equal when the worktree stayed as it was.

- **Equal**: record the hash.
- **Different and you ran nothing that writes**: someone edited the worktree during the run. Discard the results, report the change and run again from the new hash. A verdict about content that has since moved says nothing about the content now.
- **Different because a check wrote files**: see the next section.

## When the checks write into the worktree

A build or a test run may leave files that the ignore rules do not cover, and those files change the hash. The verdict records the hash taken before the checks, the content that was judged. After the run, the worktree no longer has that hash, so a later comparison fails until the files are gone.

Do not delete files without the invoker's word, not even ones your checks created. Name the files, say that the verdict will not match the worktree until they are ignored or removed, and tell the invoker which of the two fits the project. Then offer to run the validation again on the cleaned worktree.

## How the hash is used later

**preparing-delivery** compares `worktree_hash` with a hash it takes by the content hash operation of the same method, as plain strings. A hash is compared only with one of the same method. Equal marks the criteria in the pull request description; different, or no verdict, leaves them unmarked. A `none` method is never a match and never stale: the freshness is not checkable. A branch name or a commit ID cannot serve here, because the changes stay uncommitted until delivery.

Never adjust a hash to make it match, and never copy a hash from an earlier verdict.
