---
type: Workflow Log Entry
schema: workflow/log-entry/1
title: Keep the newest change of a run in progress
description: Fixed the defect the first validation of work/run-in-progress-mark-zesa found, so a log entry dated between two changes no longer clears the mark, and updated the notes.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-27T11:47:22Z}
skill: implementing-work-item
action: Update
authorization: "The operator, human:deorder, set the goal to finish the plan and confirmed the work item in this session; no paid run was started."
touched:
  - implementation/run-in-progress-mark-zesa/notes
---

The fold keeps the newest unlogged change, with two more unit tests; the gates pass again at tree 65a73e4a45f4.
