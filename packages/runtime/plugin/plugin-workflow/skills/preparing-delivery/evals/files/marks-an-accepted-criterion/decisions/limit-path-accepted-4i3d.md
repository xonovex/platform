---
type: Workflow Decision
schema: workflow/decision/1
title: The constant limit of the batch path is accepted
description: Criterion c2 of retry-from-settings fails on the batch path, and the platform owner accepts it.
generated: {by: settling-questions/0.1.0, at: 2026-10-22T11:00:00+02:00}
verified: {by: human:platform-owner, at: 2026-10-22T11:00:00+02:00}
state: settled
answers: []
accepts:
  - work: work/retry-from-settings-7k2f
    criterion: c2
---

# Decision

When work item retry-from-settings-7k2f is reported, its criterion c2 shall count as a failure that the platform owner accepted, because the batch path keeps its constant limit until the batch service is retired.

# Reason

The batch service is retired next quarter, and its retry path is not worth a settings read.

# Options considered

| Option                  | Gains              | Costs                       |
| ----------------------- | ------------------ | --------------------------- |
| A. Accept the failure   | No batch change    | One path keeps a constant   |
| B. Read the batch limit | Every path is read | A change to a retiring path |
