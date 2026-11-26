---
type: Workflow Plan
schema: workflow/plan/1
title: Order refunds
description: A shopper gets a refund for a returned order without a support ticket.
generated: {by: writing-plan/7.0.0, at: 2026-11-10T10:00:00Z}
verified: {by: human:dana, at: 2026-11-10T11:00:00Z}
status: stable
owners:
  - payments
repositories:
  - name: shop-app
    resource: https://example.com/shop-app
success_criteria:
  - id: s1
    text: A returned order is refunded within one day.
  - id: s2
    text: The ledger records every refund once.
---

# Objective

A shopper gets a refund for a returned order without a support ticket.

FIXME: name the team that owns the refund window

# Scope

In scope:

- The refund API, the ledger entry, the refund email and the refund report.

Out of scope:

- Partial refunds. A FIXME in the middle of a sentence is no note, and neither is `FIXME: in code`.

# Success criteria

- A returned order is refunded within one day.
- The ledger records every refund once.
