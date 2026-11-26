---
type: Workflow Work Item
schema: workflow/work-item/1
title: Refund API
description: Refund API.
generated: {by: defining-work-items/7.0.0, at: 2026-11-12T10:00:00Z}
verified: {by: human:dana, at: 2026-11-12T10:30:00Z}
status: stable
kind: work-item
team: payments
repository: shop-app
readiness: ready
decisions:
  - decisions/refund-window-7k2f
criteria:
  - id: c1
    text: A refund request for a returned order starts a refund.
    verification: Run the refund API tests.
  - id: c2
    text: A refund request for an order that was not returned is refused.
    verification: Run the refund API tests.
---

# Objective

Refund API.
