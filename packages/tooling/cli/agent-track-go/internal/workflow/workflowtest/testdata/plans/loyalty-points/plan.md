---
type: Workflow Plan
schema: workflow/plan/1
title: Loyalty points
description: A shopper earns points on each order and spends them at checkout.
generated: {by: writing-plan/7.0.0, at: 2026-11-16T10:00:00Z}
verified: {by: human:dana, at: 2026-11-16T11:00:00Z}
status: stable
owners:
  - payments
repositories:
  - name: shop-app
    resource: https://example.com/shop-app
success_criteria:
  - id: s1
    text: A shopper spends loyalty points at checkout.
---

# Objective

A shopper earns points on each order and spends them at checkout.

# Scope

In scope:

- The points API and the points email.
- The help page about points.

Out of scope:

- Points that expire.

# Success criteria

- A shopper spends loyalty points at checkout.
