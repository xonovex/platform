---
type: Workflow Work Item
schema: workflow/work-item/1
title: Send reminders from booking events
description: The sender sends a reminder when the booking service reports a change of state.
generated: {by: defining-work-items/7.0.0, at: 2026-10-21T09:00:00Z}
status: draft
kind: work-item
team: Bookings team
readiness: ready
criteria:
  - id: c1
    text: A booking that changes state in the test environment gets one reminder.
    verification: Run the reminder tests of the service.
---

# Objective

The sender sends a reminder when the booking service reports a change of state.
