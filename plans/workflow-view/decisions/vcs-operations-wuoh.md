---
type: Workflow Decision
schema: workflow/decision/1
title: Workflow operations provided by version-control skills
description: recording-handoff names every version-control operation the workflow needs, and using-git provides the git method for each.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:21:55Z}
verified: {by: human:deorder, at: 2026-11-25T23:21:55Z}
state: settled
depends_on:
  - decisions/vcs-neutral-workflow-4lqm
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
  - id: entry-step
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/entry-step.md
    title: The entry step
  - id: worktree-and-branch
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/implementing-work-item/references/worktree-and-branch.md
    title: Worktree and branch of a work item
answers: []
---

# Decision

When a workflow skill needs version control, it shall name one of the operations that recording-handoff defines (current branch and uncommitted files, worktree create, list and remove, diff against the base, content hash, commit), the version-control skill of the work repository's technology shall provide the commands, with `using-git` of the core plugin providing the git method, and a repository check shall fail when the text of a workflow skill names a version-control command, evaluation fixtures excepted.

# Reason

The workflow skills also use git to confirm the branch, list uncommitted files, read the diff and check diagrams, beyond the five operations of decision vcs-neutral-workflow-4lqm, and worktree creation and commits already live in `using-git`, which nine workflow files defer to;[^entry-step][^worktree-and-branch] naming operations in the workflow and commands in a version-control skill gives each concern one owner, so a new technology is one new skill and the two copies cannot drift.[^critique]

# Options considered

| Option                                                                         | Gains                                                                                  | Costs                                             |
| ------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------- | ------------------------------------------------- |
| A. The workflow names operations, version-control skills provide them (chosen) | One definition of the operations and one owner of the commands; a measurable criterion | `using-git` in scope; a new repository check      |
| B. Methods inside the workflow plugin                                          | Only the workflow plugin changes                                                       | Two copies of the git commands that can drift     |
| C. Narrow the criterion                                                        | Smaller                                                                                | The entry step and validation still depend on git |

# Holds either way

- Evaluation fixtures may record version-control output as data.

[^critique]: Viewer plan, round one, findings 8 and 9

[^entry-step]: The entry step, line 11

[^worktree-and-branch]: Worktree and branch of a work item, line 15
