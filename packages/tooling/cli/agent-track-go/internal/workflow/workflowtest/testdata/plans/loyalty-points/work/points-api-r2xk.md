---
type: Workflow Work Item
schema: workflow/work-item/1
title: Points API
description: The API that adds points to an order and spends them.
generated: {by: defining-work-items/7.0.0, at: 2026-11-17T10:00:00Z}
verified: {by: human:dana, at: 2026-11-17T10:30:00Z}
status: stable
kind: work-item
parent: work/points-rollout-h4nb
team: payments
repository: shop-app
readiness: ready
criteria:
  - id: c1
    text: An order adds points to the shopper's balance.
    verification: Run the points tests.
  - id: c2
    text: The points API answers within 50 ms.
    verification: Run the load test.
---

# Objective

The API that adds points to an order and spends them.
