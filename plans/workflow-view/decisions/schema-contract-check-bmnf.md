---
type: Workflow Decision
schema: workflow/decision/1
title: A schema contract check in agent-cli
description: Before reading a bundle, agent-cli checks that the loaded schemas define every key the library reads, and names the plugin to update when one is missing.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:24:02Z}
verified: {by: human:deorder, at: 2026-11-25T23:24:02Z}
state: settled
depends_on:
  - decisions/required-key-set-aqb3
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
  - id: cli-workflow
    resource: xonovex-platform@d9fe8af9:packages/tooling/cli/agent-cli-go/internal/workflow/workflow.go
    title: agent-cli workflow core
answers: []
---

# Decision

When agent-cli loads the Workflow schemas, from the installed plugin or from a skills checkout, it shall check that they define every key that `shared-workflow-go` reads, from a list the library holds and the parity suite keeps equal to the schemas, and when a key is missing it shall stop before reading any bundle with a message that the installed schemas are older than this agent-cli and that the `xonovex-workflow` plugin must be updated or a skills directory named.

# Reason

The CLI and the plugin release on separate lines, and the CLI takes the schemas from whichever plugin is installed, so a newer CLI with older schemas would build a model with gaps; checking the contract the CLI needs proves that the keys exist without coupling the version numbers of the two lines, and an older CLI keeps working with newer schemas because extra keys are valid.[^cli-workflow][^critique]

# Options considered

| Option                                          | Gains                                                                 | Costs                                                               |
| ----------------------------------------------- | --------------------------------------------------------------------- | ------------------------------------------------------------------- |
| A. Check the contract, not the version (chosen) | No model with gaps; no coupled versions; a message that names the fix | A list of required keys in the library, guarded by the parity suite |
| B. A minimum plugin version                     | Simple to state                                                       | Couples two release lines and proves no key                         |
| C. Release both together                        | No mismatch from our own releases                                     | Changes the release process; a user can still update one            |

[^critique]: Viewer plan, round one, finding 7

[^cli-workflow]: agent-cli workflow core, lines 171 to 195
