---
type: Workflow Decision
schema: workflow/decision/1
title: Optional keys on the current schema versions
description: New frontmatter keys are optional additions to the version 1 schemas, filled by every writer's template.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T21:07:32Z}
verified: {by: human:deorder, at: 2026-11-25T21:07:32Z}
state: settled
status: deprecated
superseded_by: decisions/required-keys-5xmk
depends_on:
  - decisions/typed-facts-23x3
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
answers:
  - research: research/whole-bundle-view-4hki
    question: schema-evolution
---

# Decision

When a skill gains a frontmatter key for the view, the key shall be an optional property of the type's current version 1 schema, the writer's template shall always fill it, and the view shall show the fact as not recorded when the key is absent.

# Reason

The library accepts exactly version 1 of each type and treats any other version as a failing finding, and no schema forbids extra keys, so optional keys keep every existing bundle valid and readable with one schema and one decoder for each type.[^research]

# Options considered

| Option                                                                | Gains                                                                              | Costs                                                                |
| --------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| A. Optional keys on version 1, always filled by the template (chosen) | Existing bundles stay valid and readable; one schema and one decoder for each type | Only the template and the skill text make a writer fill a key        |
| B. A version 2 with required keys, version 1 kept, both decoded       | The validator catches an omitted key                                               | Two schemas and two decode paths for each changed type, kept forever |
| C. A version 2 that replaces version 1 (excluded)                     | One schema for each type                                                           | Every existing bundle becomes invalid in a repository in production  |

# Holds either way

- The validator and the library accept the same keys, with one parity case for each new rule.

[^research]: Whole-bundle view facts, sections workflow-skills and workflow-library
