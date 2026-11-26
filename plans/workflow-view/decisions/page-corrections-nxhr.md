---
type: Workflow Decision
schema: workflow/decision/1
title: Tracked page corrections
description: Research lists the fixes to other pages in a typed page_corrections key, revising-plan gives each a disposition, and the viewer shows the open ones.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T00:03:03Z}
verified: {by: human:deorder, at: 2026-11-26T00:03:03Z}
state: settled
depends_on:
  - decisions/required-keys-oneof-7wtm
supersedes:
  - decisions/research-corrections-2675
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-two-terg.md
    title: Viewer plan, round two
  - id: research-file
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/researching-change/references/research-file.md
    title: Research file reference
answers:
  - research: research/whole-bundle-view-4hki
    question: schema-additions
---

# Decision

When a research file lists a fix to another page, it shall record it in a typed `page_corrections[{id, page, text}]` beside its `# Corrections` section, revising-plan shall take every page correction without a disposition as an input and record its outcome as a typed disposition whose `source` is the research file, whose `item` is the page correction id and whose `touched` names the changed page, and the viewer shall list every page correction without a disposition as needing the person; the existing `corrects` key keeps its meaning of earlier research that this file replaces.

# Reason

`corrects` names research files that a later one replaces, while the new list names outside pages that are wrong, and a key three letters away from `corrects` would be mixed up by writers and readers without the validator noticing;[^research-file][^critique] the tracking of the superseded decision is kept unchanged.

# Options considered

| Option                               | Gains                                                      | Costs                                                                 |
| ------------------------------------ | ---------------------------------------------------------- | --------------------------------------------------------------------- |
| A. `page_corrections` (chosen)       | Cannot be mistaken for `corrects`; says what each entry is | A longer key name                                                     |
| B. Keep `corrections`                | Matches the body heading                                   | Three letters from `corrects` with another meaning                    |
| C. Rename `corrects` to `supersedes` | Matches the decisions' word                                | Changes a key that skills, the validator and the library already read |

[^critique]: Viewer plan, round two, finding 29

[^research-file]: Research file reference, lines 29 and 69
