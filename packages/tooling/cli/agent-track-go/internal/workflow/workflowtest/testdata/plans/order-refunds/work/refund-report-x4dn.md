---
type: Workflow Work Item
schema: workflow/work-item/1
title: Refund report
description: Refund report.
generated: {by: defining-work-items/7.0.0, at: 2026-11-12T10:00:00Z}
verified: {by: human:dana, at: 2026-11-12T10:30:00Z}
status: stable
kind: work-item
team: payments
repository: shop-app
readiness: waiting
waits_on:
  - decisions/ledger-owner-m3ab
depends_on:
  - work/refund-ledger-q7wd
criteria:
  - id: c1
    text: The report lists the refunds of a day.
    verification: Run the report tests.
---

# Objective

Refund report.
