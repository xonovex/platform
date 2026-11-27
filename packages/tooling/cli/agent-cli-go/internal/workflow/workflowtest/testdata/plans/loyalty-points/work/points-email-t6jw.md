---
type: Workflow Work Item
schema: workflow/work-item/1
title: Points email
description: The email that tells the shopper the new balance.
generated: {by: defining-work-items/7.0.0, at: 2026-11-17T10:00:00Z}
verified: {by: human:dana, at: 2026-11-17T10:30:00Z}
status: stable
kind: work-item
parent: work/points-rollout-h4nb
team: payments
repository: shop-app
readiness: ready
depends_on:
  - work/points-api-r2xk
criteria:
  - id: c1
    text: The shopper gets an email with the new balance after an order.
    verification: Run the email tests.
---

# Objective

The email that tells the shopper the new balance.
