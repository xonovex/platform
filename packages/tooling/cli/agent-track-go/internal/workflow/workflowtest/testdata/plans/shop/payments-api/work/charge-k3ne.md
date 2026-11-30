---
type: Workflow Work Item
schema: workflow/work-item/1
title: Charge a card
description: Charge a card through the provider.
generated: {by: defining-work-items/7.0.0, at: 2026-11-04T10:00:00Z}
kind: work-item
team: payments
repository: shop-app
readiness: ready
decisions:
  - decisions/provider-zqa2
criteria:
  - id: c1
    text: A card is charged once.
    verification: Run the charge tests.
---

# Objective

Charge a card through the provider.
