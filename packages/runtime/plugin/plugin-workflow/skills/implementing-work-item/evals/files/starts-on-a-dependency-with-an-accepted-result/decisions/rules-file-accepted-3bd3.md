---
type: Workflow Decision
schema: workflow/decision/1
title: The blocked rules check is accepted
description: Criterion c1 of the fare rules model stays blocked on the signed rules file, and the pricing owner accepts it.
generated: {by: settling-questions/0.1.0, at: 2026-10-23T11:00:00+02:00}
verified: {by: human:pricing-owner, at: 2026-10-23T11:00:00+02:00}
state: settled
answers: []
accepts:
  - work: work/fare-rules-model-3m4q
    criterion: c1
---

# Decision

When work item fare-rules-model-3m4q is reported, its criterion c1 shall count as a blocked result that the pricing owner accepted, because the signed rules file stays outside the repository.

# Reason

The signed rules file is a legal document that the repository never holds.

# Options considered

| Option              | Gains             | Costs                   |
| ------------------- | ----------------- | ----------------------- |
| A. Accept the block | The work goes on  | The check stays blocked |
| B. Copy the file in | The check can run | A legal document in Git |
