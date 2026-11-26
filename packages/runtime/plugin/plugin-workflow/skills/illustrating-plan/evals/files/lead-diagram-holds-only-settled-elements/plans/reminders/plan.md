---
type: Workflow Plan
schema: workflow/plan/1
title: Event-driven reminders
description: Moves booking reminders from a nightly job to an event-driven sender.
generated: {by: writing-plan/0.1.0, at: 2026-10-20T10:00:00+02:00}
status: draft
success_criteria:
  - id: s1
    text: A changed booking produces a reminder within a minute.
---

# Objective

Reminders are sent within a minute of a booking change.

# Scope

In scope:

- The sender and its trigger

Out of scope:

- The reminder wording

# Success criteria

- A changed booking produces a reminder within a minute.

<!-- generated:begin -->

## Decisions

- [Transport](/decisions/transport-kq2d.md)
- [Trigger](/decisions/trigger-m7px.md)
- [Message fields](/decisions/message-fields-w3ne.md)

<!-- generated:end -->
