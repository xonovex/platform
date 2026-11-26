---
type: Workflow Decision
schema: workflow/decision/1
title: On-demand tree check through a version-control port
description: The viewer checks a verdict against its worktree only when asked, through a port with one adapter for each version-control technology.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T22:02:24Z}
verified: {by: human:deorder, at: 2026-11-25T22:02:24Z}
state: settled
status: deprecated
superseded_by: decisions/isolated-tree-check-jwsu
depends_on:
  - decisions/derivation-placement-wigl
  - decisions/web-delivery-gj26
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
  - id: workspace
    resource: xonovex-platform@d9fe8af9:packages/tooling/cli/agent-cli-go/internal/workspace/shared/workspace.go
    title: Workspace port of agent-cli
answers:
  - research: research/whole-bundle-view-4hki
    question: tree-check
---

# Decision

When a person asks the viewer to check an item or the whole bundle, the agent-cli core shall ask a tree-check port that names no version-control technology, and the adapter selected for the worktree's technology shall return the worktree's content hash computed by the same method that produced the verdict's hash, or the hash of the delivered branch when the worktree no longer exists, or a reason it cannot check; the git adapter shall run the validator's routine with a temporary index, a temporary LFS store and fsmonitor switched off, only for worktrees that its repository lists, and the view shall show matches, differs, worktree elsewhere or not checked with the time of the check.

# Reason

The validator's routine is the only way to get a hash equal to the verdict's for a git repository, and git runs only when the person asks.[^research] The user required the design to work with technologies other than git, so the core sees only the port and each technology is an adapter, as the CLI already does for its git and jj workspaces.[^workspace] A hash is comparable only with one computed by the same method, so an adapter that cannot reproduce the verdict's method reports "not checked" with the reason instead of a guess.

# Options considered

| Option                                                                                                                                        | Gains                                                                                          | Costs                                                                                                                                                     |
| --------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A. On demand through a port with one adapter for each technology, git first (chosen, with the user's addition that it must not depend on git) | Exact parity with the validator for git; other technologies plug in; nothing runs unless asked | A new host method that runs a command with its own environment; a test must show that the git check leaves `.git` unchanged apart from modification times |
| B. Automatically on every refresh                                                                                                             | Always current                                                                                 | Runs version-control commands and filters on every file change                                                                                            |
| C. A pure Go hash                                                                                                                             | No process                                                                                     | Wrong hashes where a repository configures filters                                                                                                        |
| D. No check                                                                                                                                   | Nothing runs                                                                                   | "Proven" can never be shown                                                                                                                               |

# Holds either way

- The library compares hashes as values and never runs a version-control command.
- A check writes nothing to the bundle.

[^research]: Whole-bundle view facts, sections workflow-skills, design-review and Unknowns

[^workspace]: Workspace port of agent-cli, lines 17 to 22
