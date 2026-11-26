---
type: Workflow Decision
schema: workflow/decision/1
title: Version control as a soft dependency
description: The workflow plugin declares no dependency on a version-control skill; each operation is served by such a skill, by the invoker, or by nobody, and a directory without version control is supported.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T00:33:59Z}
verified: {by: human:deorder, at: 2026-11-26T00:33:59Z}
state: settled
depends_on:
  - decisions/vcs-operations-wuoh
  - decisions/vcs-neutral-workflow-4lqm
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-two-terg.md
    title: Viewer plan, round two
answers: []
---

# Decision

When a workflow step needs a version-control operation, it shall take it from an installed version-control skill such as `using-git`, or from a result the invoker supplies, such as a script that glues the steps together and does the version-control work itself, or, when neither serves it, carry on without that operation in a directory that has no version control; the workflow plugin shall declare no dependency on a version-control plugin, and a missing version-control skill shall never be a blocker by itself.

# Reason

The operator ruled that git is a soft dependency: the workflow must also work in a plain directory, and the version-control steps may be done by scripts outside the skills, so a declared dependency would force a plugin the workflow does not need and a stop would block those uses.[^critique] What each operation does when nobody serves it is a separate question.

# Options considered

| Option                                                                                                                                                                           | Gains                                                                    | Costs                                                              |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ | ------------------------------------------------------------------ |
| B. No dependency; served by a skill, the invoker or nobody (chosen, with the operator's addition that a directory without version control and script-driven steps are supported) | The workflow runs with git, with another tool, with scripts or with none | Each operation needs a defined behavior when nobody serves it      |
| A. Declare a dependency on the core plugin                                                                                                                                       | Installing the workflow brings its git method                            | Forces a plugin the workflow does not need; no plain-directory use |

[^critique]: Viewer plan, round two, finding 9
