---
type: Workflow Work Item
schema: workflow/work-item/1
title: Store credit API
description: The API that turns a refund into store credit.
generated: {by: defining-work-items/7.0.0, at: 2026-11-17T10:00:00Z}
verified: {by: human:dana, at: 2026-11-17T10:30:00Z}
status: stable
kind: work-item
team: payments
repository: shop-app
readiness: ready
criteria:
  - id: c1
    text: A refund becomes store credit.
    verification: Run the credit tests.
  - id: c2
    text: The credit API answers within 50 ms.
    verification: Run the load test.
  - id: c3
    text: The credit shows in the shopper's wallet.
    verification: Run the wallet tests.
---

# Objective

The API that turns a refund into store credit.
