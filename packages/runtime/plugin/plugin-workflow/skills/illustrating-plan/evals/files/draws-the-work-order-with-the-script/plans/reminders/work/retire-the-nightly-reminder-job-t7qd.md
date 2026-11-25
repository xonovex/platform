---
type: Workflow Work Item
schema: workflow/work-item/1
title: Retire the nightly reminder job
description: The nightly job no longer runs, and its schedule entry is removed.
generated: {by: defining-work-items/7.0.0, at: 2026-10-21T09:10:00Z}
status: draft
kind: work-item
team: Bookings team
readiness: ready
depends_on:
  - work/send-reminders-from-booking-events-k4wa
  - work/show-reminder-delivery-on-the-dashboard-p3rm
criteria:
  - id: c1
    text: No reminder is sent by the nightly job in the test environment.
    verification: Run the reminder tests of the service.
---

# Objective

The nightly job no longer runs, and its schedule entry is removed.
