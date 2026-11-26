---
type: Workflow Decision
schema: workflow/decision/1
title: A family page with the roadmap verbatim
description: A family page lists its bundles in name order with their status and renders roadmap.md verbatim, keeping the roadmap outside the skills' contract.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T22:18:39Z}
verified: {by: human:deorder, at: 2026-11-25T22:18:39Z}
state: settled
status: deprecated
superseded_by: decisions/typed-roadmap-765n
depends_on:
  - decisions/typed-facts-23x3
  - decisions/representation-rnat
sources:
  - id: layout
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/layout.md
    title: Bundle layout and owners of each type
answers:
  - research: research/whole-bundle-view-4hki
    question: family-roadmap
---

# Decision

When the viewer serves a family, its family page shall list each member bundle in name order with its phase status, its proven, failing and waiting counts, its "needs you" count and its close-out result, and shall render `roadmap.md` from Markdown with its relative links to member bundles pointing to their viewer pages, without reading an order or a state from the roadmap's text.

# Reason

recording-handoff keeps the roadmap outside its contract and links bundles only in body text, so an order read from the roadmap would be parsed prose, which decision typed-facts-23x3 rules out; following a relative link interprets no meaning.[^layout]

# Options considered

| Option                                              | Gains                                                    | Costs                                                                                |
| --------------------------------------------------- | -------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| A. A family page with the roadmap verbatim (chosen) | Keeps the skill's boundary; the roadmap is shown in full | Bundles in name order; the roadmap's order is readable but not data                  |
| B. A typed roadmap type                             | Order and dependencies between bundles are data          | Reverses a deliberate rule; a new type with schema, validator rules and parity cases |
| C. A family page without the roadmap                | The simplest                                             | Hides the document that explains the family                                          |

[^layout]: Bundle layout and owners of each type, lines 32 to 34
