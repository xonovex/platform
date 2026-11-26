---
type: Workflow Roadmap
schema: workflow/roadmap/1
title: Transit fares
description: The changes that rework how the transit fare is priced and refunded, in the order they ship.
generated: {by: recording-handoff/7.0.0, at: 2026-10-22T09:30:00+02:00}
changes:
  - bundle: fare-capping
    depends_on: []
  - bundle: zone-pricing
    depends_on:
      - fare-capping
  - bundle: rider-refunds
    depends_on:
      - fare-capping
---

# Order

Fare capping ships first because zone pricing and rider refunds both read the capped daily fare.
