---
type: Workflow Plan
schema: workflow/plan/1
title: Fare capping
description: Cap the daily fare a rider pays across all zones.
generated: {by: writing-plan/0.1.0, at: 2026-10-01T09:00:00+01:00}
success_criteria:
  - id: s1
    text: A rider is never charged above the daily cap.
---

# Objective

Cap what a rider pays in one day.

# Scope

In scope:

- Daily cap in the pricing service

Out of scope:

- Weekly caps

# Success criteria

- A rider is never charged above the daily cap.
