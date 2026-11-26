---
type: Workflow Roadmap
schema: workflow/roadmap/1
title: Shop
description: The changes that move the shop to self-service payments, in the order they ship.
generated: {by: recording-handoff/7.0.0, at: 2026-11-02T09:30:00Z}
changes:
  - bundle: payments-api
    depends_on: []
  - bundle: checkout-ui
    depends_on:
      - payments-api
---

# Order

The payments API ships first because the checkout pages call it.
