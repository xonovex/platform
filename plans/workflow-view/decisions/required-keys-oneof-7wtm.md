---
type: Workflow Decision
schema: workflow/decision/1
title: Required keys in version 1, conditions by oneOf
description: The new keys are required where they apply in the version 1 schemas changed in place, and a key that applies only in some cases is expressed with oneOf and const, which both checkers already support.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:58:20Z}
verified: {by: human:deorder, at: 2026-11-25T23:58:20Z}
state: settled
depends_on:
  - decisions/typed-facts-rule-loqf
supersedes:
  - decisions/required-keys-5xmk
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-two-terg.md
    title: Viewer plan, round two
  - id: registry
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/pkg/schema/registry.go
    title: Schema registry of the library
answers:
  - research: research/whole-bundle-view-4hki
    question: schema-evolution
---

# Decision

When a skill gains a frontmatter key for the viewer, the key shall be required in the type's version 1 schema wherever it applies, a key that applies only in some cases shall be expressed as `oneOf` alternatives keyed by a `const` value of the same document, no schema shall use a keyword that either checker does not support today, the version 1 schemas shall be changed in place without a version 2, every evaluation fixture and template shall be updated in the same change, and both `plan-bundle.py validate` and `shared-workflow-go` shall enforce each rule with a parity case.

# Reason

Both checkers accept a fixed keyword list that holds `oneOf` and `const` but not `if` and `then`, so the conditional rule of the superseded decision could not load, and a new keyword would also stop every older agent-cli; alternatives keyed by a constant express the same conditions with no checker change.[^registry][^critique] Required keys still catch an omission, so the viewer never shows a fact as not recorded.

# Options considered

| Option                                        | Gains                                                              | Costs                                                      |
| --------------------------------------------- | ------------------------------------------------------------------ | ---------------------------------------------------------- |
| A. `oneOf` with `const` alternatives (chosen) | No new keyword; older CLIs still load the schemas; nothing to port | Longer schemas; less direct error messages                 |
| B. Add `if`/`then` to both checkers           | Natural conditions and direct messages                             | Changes both checkers; older CLIs fail to load the schemas |
| C. Every conditional key always present       | No conditions                                                      | Empty keys where they mean nothing hide omissions          |

# Holds either way

- The validator and the library accept the same keys, with one parity case for each rule.

[^critique]: Viewer plan, round two, finding 21

[^registry]: Schema registry of the library, lines 51 to 55
