---
type: Workflow Decision
schema: workflow/decision/1
title: Stage and status stay unchanged
description: progress.Stage keeps its meaning and workflow status prints the same output, while the proof state is added beside the stage.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:17:19Z}
verified: {by: human:deorder, at: 2026-11-25T23:17:19Z}
state: settled
depends_on:
  - decisions/derivation-placement-wigl
  - decisions/web-viewer-only-uffo
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
  - id: progress-go
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/pkg/progress/progress.go
    title: Progress of a work item
answers: []
---

# Decision

When the proof state is added to `pkg/progress`, it shall be added as new fields beside `Stage()`, `Stage()` shall keep its present meaning, and `agent-cli workflow status` shall print the same text and JSON for a valid fixture bundle before and after this change, shown by a golden test.

# Reason

`status` writes `Stage()` into its text and its JSON, and the proof state lives in the same package, so without this rule the source and the hash could change `status` although decision web-viewer-only-uffo keeps it as it is.[^progress-go][^critique]

# Options considered

| Option                                                         | Gains                                              | Costs                                                             |
| -------------------------------------------------------------- | -------------------------------------------------- | ----------------------------------------------------------------- |
| A. Stage and status unchanged, proof beside the stage (chosen) | `status` stays as decided; the promise is testable | Two views of progress side by side                                |
| B. `status` adopts the proof                                   | One view of progress                               | Contradicts the web-viewer decision; changes the JSON for scripts |

[^critique]: Viewer plan, round one, finding 3

[^progress-go]: Progress of a work item, lines 77 to 89
