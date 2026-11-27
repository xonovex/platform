---
type: Workflow Decision
schema: workflow/decision/1
title: The slow credit API ships as it is
description: The latency failure of the credit API stays on record and is accepted.
generated: {by: settling-questions/7.0.0, at: 2026-11-19T11:00:00Z}
verified: {by: human:dana, at: 2026-11-19T11:30:00Z}
state: settled
owner: payments
supersedes:
  - decisions/credit-latency-first-m2qd
answers: []
accepts:
  - work: work/credit-api-c5rt
    criterion: c2
---

# Decision

When the credit API ships, it shall ship with the latency result as it is.

# Reason

Store credit is rare at checkout, so 80 ms costs no sale; the wallet result still needs a person.
