---
type: Workflow Decision
schema: workflow/decision/1
title: Operations without version control
description: Each version-control operation has a defined fallback when nobody serves it, a verdict made without a method records none, and the viewer shows its freshness as not checkable.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T00:35:47Z}
verified: {by: human:deorder, at: 2026-11-26T00:35:47Z}
state: settled
depends_on:
  - decisions/soft-version-control-sqli
  - decisions/change-proof-fp4h
  - decisions/derivation-placement-wigl
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-two-terg.md
    title: Viewer plan, round two
answers: []
---

# Decision

When no version-control skill and no invoker serves an operation, the entry step shall confirm the directory a step writes to instead of a branch, the work shall happen in the directory the invoker names instead of a worktree, the validator shall read the files instead of a diff, delivery shall write its files and apply nothing, and a verdict shall record `worktree_hash_method: none` and `change_hash_method: none`; the proof shall then report freshness as not checkable, and the viewer shall show such an item as passed with freshness not checkable, never as stale and never as proven.

# Reason

Decision soft-version-control-sqli lets a step carry on when nobody serves an operation, which needs a defined meaning for each operation; a plain directory has no ignore rules, so a hash of all its files would change for reasons unrelated to the work, and an honest "not checkable" keeps the viewer from claiming a freshness it cannot know.[^critique]

# Options considered

| Option                                                            | Gains                                                                                 | Costs                                                                          |
| ----------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| A. Defined fallbacks and no hash without version control (chosen) | Every step runs in a plain directory; the viewer stays honest; no arbitrary file hash | Work without version control never shows as fully proven                       |
| B. A portable directory hash with an invoker's ignore list        | Freshness checkable without version control                                           | A hashing rule and ignore list to keep identical everywhere; false differences |
| C. The invoker supplies every result                              | Exact results                                                                         | A plain directory without a script cannot run the workflow                     |

[^critique]: Viewer plan, round two, finding 10
