---
type: Workflow Decision
schema: workflow/decision/1
title: Roadmap check in the status of a family
description: The JSON of agent-cli workflow status for a family carries the roadmap check as an added key, and every other output stays as before.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T22:48:13Z}
verified: {by: human:deorder, at: 2026-11-26T22:48:13Z}
state: settled
depends_on:
  - decisions/typed-roadmap-765n
  - decisions/stage-unchanged-44vw
sources:
  - id: status
    resource: xonovex-platform@120fad2b:packages/tooling/cli/agent-cli-go/internal/workflow/status.go
    title: The status of a bundle or a family
answers: []
---

# Decision

When `agent-cli workflow status` reads a family, its JSON output shall carry a `roadmap` object with the path, the validity and the findings of the roadmap check, and an invalid roadmap shall make the status invalid as a bundle with a failing finding does; the text output, and the JSON of a single bundle, shall stay as they were before this change.

# Reason

The plan keeps changes to `workflow status` out of scope, and the typed roadmap added the key when it gave both checkers the roadmap rules;[^status] the key is additive, so a consumer that ignores unknown keys does not break, and it is the only place outside the viewer where a script sees the roadmap findings.

# Options considered

| Option                                       | Gains                                               | Costs                                                     |
| -------------------------------------------- | --------------------------------------------------- | --------------------------------------------------------- |
| A. Keep the added key and record it (chosen) | Scripts see the roadmap findings; no code change    | The family JSON differs from its output before the change |
| B. Remove the key                            | The family JSON is byte-equal to its earlier output | The roadmap findings show only in the viewer              |

[^status]: The status of a bundle or a family, lines 21 to 31
