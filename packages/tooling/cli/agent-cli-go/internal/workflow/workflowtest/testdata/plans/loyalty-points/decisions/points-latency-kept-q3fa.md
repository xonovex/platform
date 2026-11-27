---
type: Workflow Decision
schema: workflow/decision/1
title: The slow points API ships as it is
description: The latency failure of the points API stays on record and is accepted.
generated: {by: settling-questions/7.0.0, at: 2026-11-19T11:00:00Z}
verified: {by: human:dana, at: 2026-11-19T11:30:00Z}
state: settled
owner: payments
answers: []
accepts:
  - work: work/points-api-r2xk
    criterion: c2
---

# Decision

When the points API ships, it shall ship with the latency result as it is.

# Reason

A shopper spends points once at checkout, so 80 ms costs no sale.
