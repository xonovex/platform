---
type: Workflow Decision
schema: workflow/decision/1
title: Refund within one day
description: A refund starts within one day of the return scan.
generated: {by: settling-questions/7.0.0, at: 2026-11-09T10:00:00Z}
verified: {by: human:dana, at: 2026-11-09T10:30:00Z}
state: settled
owner: payments
answers:
  - research: research/refund-sources-4hki
    question: refund-window
---

# Decision

When a return is scanned, the system shall start the refund within one day.

<!-- FIXME confirm the window with finance -->

# Reason

Shoppers expect the money back quickly.
