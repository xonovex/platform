---
type: Workflow Plan
schema: workflow/plan/1
title: Return labels
description: A shopper prints a return label for an order without a support ticket.
generated: {by: writing-plan/7.0.0, at: 2026-11-16T10:00:00Z}
verified: {by: human:dana, at: 2026-11-16T11:00:00Z}
status: stable
owners:
  - fulfilment
repositories:
  - name: shop-app
    resource: https://example.com/shop-app
success_criteria:
  - id: s1
    text: A shopper prints a return label within one minute.
---

# Objective

A shopper prints a return label for an order without a support ticket.

# Scope

In scope:

- The label API, the label email and the printed label.

Out of scope:

- Returns by courier pickup.

# Success criteria

- A shopper prints a return label within one minute.
