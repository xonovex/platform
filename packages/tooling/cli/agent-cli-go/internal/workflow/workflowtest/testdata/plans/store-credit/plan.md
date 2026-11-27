---
type: Workflow Plan
schema: workflow/plan/1
title: Store credit
description: A shopper takes a refund as store credit instead of money.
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
    text: A shopper spends store credit at checkout.
---

# Objective

A shopper takes a refund as store credit instead of money.

# Scope

In scope:

- The store credit API.

Out of scope:

- Gift cards.

# Success criteria

- A shopper spends store credit at checkout.
