---
type: Workflow Decision
schema: workflow/decision/1
title: A typed roadmap with intent only
description: A family's roadmap becomes a typed document with the order and dependencies of its changes, and the state of each change is derived from its bundle.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T22:38:32Z}
verified: {by: human:deorder, at: 2026-11-25T22:38:32Z}
state: settled
depends_on:
  - decisions/typed-facts-23x3
  - decisions/representation-rnat
supersedes:
  - decisions/family-roadmap-6w4p
sources:
  - id: layout
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/layout.md
    title: Bundle layout and owners of each type
answers:
  - research: research/whole-bundle-view-4hki
    question: family-roadmap
---

# Decision

When a family exists, its `roadmap.md` shall be a `Workflow Roadmap` document owned by recording-handoff with an ordered `changes[{bundle, depends_on}]` and a prose body; recording-handoff shall add a change to it when the change starts in the family; `plan-bundle.py validate` and `shared-workflow-go` shall check that every member bundle is listed, every reference resolves and the dependencies have no cycle, with parity cases; and the family page shall order the bundles by the roadmap, derive each change's state from its own bundle and draw the dependencies between changes.

# Reason

The user ruled that the unreleased workflow line is designed from scratch, and the order and dependencies of changes are what a person decides about a family, while a change's state already follows from its own plan, work, verdicts and close-out; typing only the intent keeps the state from being written twice.[^layout]

# Options considered

| Option                                                                 | Gains                                                         | Costs                                                                                                       |
| ---------------------------------------------------------------------- | ------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| A. A typed roadmap with intent only (chosen)                           | Order and dependencies are data; state is never written twice | A new type with schema, template, validator rules and parity cases; recording-handoff's family rules change |
| B. A typed roadmap with a written state                                | The roadmap reads on its own                                  | The written state drifts from the bundles                                                                   |
| C. The roadmap verbatim, bundles in name order (the superseded choice) | No new type                                                   | Order and dependencies stay prose                                                                           |

[^layout]: Bundle layout and owners of each type, lines 30 to 34
