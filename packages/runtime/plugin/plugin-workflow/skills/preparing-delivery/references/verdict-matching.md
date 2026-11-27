# Matching a verdict to the worktree

## Contents

- The tree hash
- Why the hash
- The rule
- What to do with each outcome
- Self-checks

## The tree hash

The tree hash of a worktree identifies the exact content that a check ran against. Take it with the content hash operation that the version-control reference of **recording-handoff** defines, at the worktree root. The version-control skill of the work repository, such as **using-git**, gives the command and names the trap of its own command; a command that reads the real staging state prints a hash that is not the worktree's. Note the method with the hash: the technology of that skill, such as `git`.

The hash is stable. Taking it twice on an unchanged worktree gives one value, any edit to a file outside the ignore rules changes it, and after a commit of exactly that content the committed content has the same hash. [handoff.md](handoff.md) uses that equality to decide whether the report gives the commit step.

To show the change that the hash stands for, take the base diff operation. An empty diff means there is nothing to deliver: report it and stop.

When nobody serves these operations, the work is a plain directory: there is no current hash and no diff. Read the files of the directory that the implementation notes name, and treat the current method as `none`.

## Why the hash

A verdict records the hash of the content it checked. A verdict about earlier content says nothing about the content now, so only the hash equality ties a result to the code the pull request will carry. A branch name or a commit ID cannot do that because the changes stay uncommitted until delivery.

## The rule

1. Take the current hash and its method.
2. Read `verdicts/<work-id>.md`. When it is missing, `verdict` is `none` and `verdict_matches` is `false`.
3. Compare a hash only with a hash of the same method. When the verdict's `worktree_hash_method` and the current method are the same and not `none`, compare `worktree_hash` with the current hash as plain strings. Equal: `verdict_matches` is `true`. Different: `false`, and the verdict is stale.
4. A `none` method on either side, or two different methods, is never a match and never stale: `verdict_matches` is `false`, and the freshness is not checkable.
5. Only when `verdict_matches` is `true` may the description mark a criterion. A criterion is `met` when the verdict has a result `pass` for its `id`. It is `accepted, <decision concept ID>` when the result is `fail` or `blocked` and an acceptance is in force for it: a `settled` decision of the bundle that is not deprecated, that a `human:` actor verified, and whose `accepts` lists the work item and the criterion. It is `missing` when the result is `fail` or `blocked` without an acceptance in force, or when no result is present.

Never copy marks from a verdict that does not match, never adjust a hash to make it match, and never mark a criterion from the implementation notes.

## What to do with each outcome

- **Match**: write the marked criteria, name the verdict and the first 12 characters of the hash under how it was tested.
- **Mismatch**: write the criteria unmarked with the line saying no verdict matches this tree. Say in the reply that the worktree changed after the verdict, and that a fresh **validating-work-item** run produces a verdict for this tree. Do not start it, and give no commit step.
- **Not checkable**: the same files as a mismatch, with the line saying the freshness of the verdict cannot be checked. Say in the reply which method was `none` or which two methods differ, never that the worktree changed. Give no commit step.
- **No verdict**: the same as a mismatch, with `verdict: none`.

A hash computed after the files are written is the one that counts. When the invoker edits the worktree between your run and delivery, run the skill again.

## Self-checks

A verdict with `source: self-check`, and every check in the implementation notes, comes from the implementer, not from an independent reader. It may appear in the description only with the label `self-check`. A matching self-check verdict adds the label to each mark, such as `(met, self-check)`. The description never uses the word validated for it.
