---
type: Workflow Decision
schema: workflow/decision/1
title: The marketplace on main is a preview channel
description: The marketplace that serves the workflow plugin from origin/main is a preview channel, so the version 1 schemas change in place as an explicit exception to the integer rule.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:03:31Z}
verified: {by: human:deorder, at: 2026-11-25T23:03:31Z}
state: settled
depends_on:
  - decisions/required-keys-5xmk
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
  - id: layout
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/layout.md
    title: Bundle layout and owners of each type
answers: []
---

# Decision

When this change alters the version 1 workflow schemas, it shall change them in place and keep the integer 1, as a recorded exception to the rule that a change that breaks existing documents raises the integer, because the marketplace that serves the plugin from `origin/main` is a preview channel and not a release.

# Reason

The plugin catalog 6.0.0 commit (`1e93e817`) put the version 1 schemas on `origin/main`, where the marketplace serves them, and the schemas have not changed since; the operator ruled that this channel is a preview, so the from-scratch rulings of decisions required-keys-5xmk and vcs-neutral-workflow-4lqm stand.[^critique] The exception applies to this change only; the integer rule of recording-handoff stays for later changes.[^layout]

# Options considered

| Option                                                                                                                         | Gains                                               | Costs                                                                                           |
| ------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| B. Not released: the marketplace on `main` is a preview channel; version 1 changes in place with a recorded exception (chosen) | One version, as decided before                      | Breaks bundles written with 6.0.0 without a message; sets aside a contract rule for this change |
| A. Released: version 2 schemas, readers accept both                                                                            | Keeps the contract rule; 6.0.0 bundles keep working | Two schema versions for each changed type; reopens two decisions                                |

[^critique]: Viewer plan, round one, finding 22

[^layout]: Bundle layout and owners of each type, line 53
