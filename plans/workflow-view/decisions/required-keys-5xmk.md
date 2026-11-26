---
type: Workflow Decision
schema: workflow/decision/1
title: Required keys in version 1
description: The new frontmatter keys are required where they apply, in the version 1 schemas changed in place, with every fixture updated.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T22:32:43Z}
verified: {by: human:deorder, at: 2026-11-25T22:32:43Z}
state: settled
status: deprecated
superseded_by: decisions/required-keys-oneof-7wtm
depends_on:
  - decisions/typed-facts-23x3
supersedes:
  - decisions/schema-evolution-623a
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
answers:
  - research: research/whole-bundle-view-4hki
    question: schema-evolution
---

# Decision

When a skill gains a frontmatter key for the viewer, the key shall be required in the type's version 1 schema wherever it applies, with an `if`/`then` rule for a key that applies only in some cases, the version 1 schemas shall be changed in place without a version 2, every evaluation fixture and template shall be updated in the same change, and both `plan-bundle.py validate` and `shared-workflow-go` shall enforce each rule with a parity case.

# Reason

The user ruled that the unreleased workflow line is designed from scratch, so the only reason for optional keys, bundles that already exist, no longer counts; required keys let the validator catch an omission, so the viewer never shows a fact as not recorded.[^research]

# Options considered

| Option                                                   | Gains                                                      | Costs                                                                          |
| -------------------------------------------------------- | ---------------------------------------------------------- | ------------------------------------------------------------------------------ |
| A. Required keys in version 1, changed in place (chosen) | Omissions are caught; one version; no "not recorded" state | Every fixture and template changes; conditional rules ported with parity cases |
| B. Optional keys (the superseded choice)                 | Fewer fixture changes                                      | Omissions go unnoticed                                                         |
| C. A version 2 with required keys                        | Version 1 kept                                             | Two versions of an unreleased contract                                         |

# Holds either way

- The validator and the library accept the same keys, with one parity case for each rule.

[^research]: Whole-bundle view facts, sections workflow-skills and workflow-library
