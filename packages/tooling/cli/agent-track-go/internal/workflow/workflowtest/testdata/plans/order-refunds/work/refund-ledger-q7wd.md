---
type: Workflow Work Item
schema: workflow/work-item/1
title: Refund ledger entry
description: Refund ledger entry.
generated: {by: defining-work-items/7.0.0, at: 2026-11-12T10:00:00Z}
verified: {by: human:dana, at: 2026-11-12T10:30:00Z}
status: stable
kind: work-item
team: payments
repository: shop-app
readiness: ready
criteria:
  - id: c1
    text: A refund writes one ledger entry.
    verification: Run the ledger tests.
  - id: c2
    text: A retried refund writes no second entry.
    verification: Run the ledger retry test.
---

# Objective

Refund ledger entry.
