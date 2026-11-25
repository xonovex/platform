---
type: Workflow Work Item
schema: workflow/work-item/1
title: Show reminder delivery on the dashboard
description: The dashboard shows how many reminders were sent and how many failed.
generated: {by: defining-work-items/7.0.0, at: 2026-10-21T09:05:00Z}
status: draft
kind: work-item
team: Bookings team
readiness: ready
depends_on:
  - work/send-reminders-from-booking-events-k4wa
criteria:
  - id: c1
    text: The dashboard shows the count of sent and failed reminders of the last day.
    verification: Run the reminder tests of the service.
---

# Objective

The dashboard shows how many reminders were sent and how many failed.
