# workflow-operations: Serve the Workflow's Version-Control Operations

The workflow skills name version-control operations and never a command; the version-control reference of **recording-handoff** defines each operation and its contract. This file gives the git command for each operation, under the same name. A hash taken here has the method `git`.

## current state

```bash
git -C <repo> branch --show-current                         # current branch; empty on a detached HEAD
git -C <repo> log -1 --format='%h %cs'                      # current revision and its date
git -C <repo> symbolic-ref --short refs/remotes/origin/HEAD # default branch as origin/<name>; drop the prefix
git -C <repo> status --short | head -20                     # uncommitted files, untracked ones included
```

- `symbolic-ref` fails when the clone has no `origin/HEAD`: ask the invoker for the default branch.

## worktree list

```bash
git -C <repo> worktree list --porcelain
```

- Each block starts with a `worktree <path>` line and holds a `branch refs/heads/<branch>` line, or `detached`.

## worktree create

- A new branch from a base: the procedure and the naming of [worktree-create.md](worktree-create.md), with the work file's name as the feature name.
- An existing branch that has no worktree:

```bash
git -C <repo> worktree add <path> <branch>
```

## worktree remove

The procedure of [worktree-cleanup.md](worktree-cleanup.md) for one exact path. `git worktree remove <path>` keeps the branch.

## base diff

```bash
git -C <worktree> diff --stat HEAD <tree>   # file list with the size of each change
git -C <worktree> diff HEAD <tree>          # full diff
```

- `<tree>` is the hash that the content hash prints, so untracked files count; a plain `git diff` leaves them out.
- `HEAD` is the base while the change is uncommitted. For a delivered commit, the base is its parent and the tip is the commit.

## content hash

Run it at the worktree root:

```bash
(export GIT_INDEX_FILE="$(mktemp -d)/index"; git add -A && git write-tree)
```

- The index file does not exist yet, so `git add -A` fills the temporary index from the working tree: it honors `.gitignore` and includes untracked files and deletions. `git write-tree` prints the tree object ID. The real index stays untouched.
- The hash is stable on an unchanged worktree, and a clean worktree gives `git rev-parse 'HEAD^{tree}'`, so after a commit the equality shows that the commit holds the checked content.
- Export the variable inside the subshell. Written as `GIT_INDEX_FILE=x git add -A && git write-tree`, it reaches only `git add`, and `git write-tree` reads the real index and prints a hash that is not the worktree's.
- Give the index file an absolute path; `mktemp -d` does.
- A build or a test that writes files outside `.gitignore` changes the hash.

## change hash

```bash
git -C <worktree> diff --binary <base> <tip> | git patch-id --stable
```

- The first field of the output is the change hash, 40 lowercase hexadecimal characters; the second field is zeros for a diff without a commit header.
- `<base>` and `<tip>` are those of the base diff: `HEAD` and the content hash before the commit, the parent and the commit after it. A rebase without conflicts keeps the hash.
- An empty diff prints nothing and exits 0: there is no change hash, and its method is `none`.
- Every side that compares change hashes runs this exact command, `--binary` and `--stable` included.

## commit

```bash
git -C <worktree> add -A && git -C <worktree> commit -F <message-file>
git -C <worktree> rev-parse 'HEAD^{tree}'   # equals the content hash taken before the commit
```

Of only the named paths:

```bash
git -C <worktree> add -A -- <path>... && git -C <worktree> commit -F <message-file> -- <path>...
```

- `commit -- <path>...` takes those paths from the worktree and leaves other staged content out of the commit. `add -A -- <path>...` first makes a new path and a removed path known to git, so name both paths of a rename.

- The project's hooks run; never pass `--no-verify`. When a hook changed the content, the tree differs from the content hash: publish nothing and report it.
- `-F` keeps lines that start with `#`, so a heading in the message survives.
- The message follows [commit.md](commit.md) or the project's convention.
