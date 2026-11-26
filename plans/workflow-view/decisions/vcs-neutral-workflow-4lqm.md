---
type: Workflow Decision
schema: workflow/decision/1
title: A workflow independent of version control
description: The workflow skills define worktree creation, lookup, content hash and delivery as methods with git as one of them, and every verdict names its hash method.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T22:27:29Z}
verified: {by: human:deorder, at: 2026-11-25T22:27:29Z}
state: settled
depends_on:
  - decisions/tree-check-pcma
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
answers:
  - research: research/whole-bundle-view-4hki
    question: tree-check
---

# Decision

When a workflow skill creates or finds the worktree of a work item, computes its content hash, compares hashes or prepares delivery, it shall do so through a method named for the version-control technology of the work repository, with git as one method, and every verdict shall name the method that produced its hash, so that the viewer, preparing-delivery and validating-work-package compare a hash only with one made by the same method.

# Reason

The user ruled that the workflow line is unreleased and must be designed as if from scratch, preferring the better option. The git dependency covers worktree creation, worktree lookup, the tree hash, the commit command and the comparison at delivery, so labelling the hash alone would leave the viewer's version-control port with no second technology that could ever produce data.[^research]

# Options considered

| Option                                                                                             | Gains                                                                                       | Costs                                                                 |
| -------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| C. The whole workflow independent of version control, with a hash method on every verdict (chosen) | One neutral definition of create, find, hash and deliver; any technology, or none, plugs in | Changes most workflow skills and their evaluations within this change |
| A. An optional hash method key, git only in the skills                                             | Small; the data is ready                                                                    | No skill can produce a non-git verdict                                |
| B. Git only in the data                                                                            | No skill change                                                                             | The viewer's port can never receive another technology's hash         |

# Holds either way

- The viewer's tree check stays a port with one adapter for each technology, as decision tree-check-pcma states.

[^research]: Whole-bundle view facts, section workflow-skills
