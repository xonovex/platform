---
type: Workflow Decision
schema: workflow/decision/1
title: A change port with watching and polling adapters
description: The server learns of bundle changes through a port with an fsnotify adapter and a polling fallback, and pushes them to the page as server-sent events.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T22:17:36Z}
verified: {by: human:deorder, at: 2026-11-25T22:17:36Z}
state: settled
depends_on:
  - decisions/web-delivery-gj26
  - decisions/invalid-bundle-mlma
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
answers:
  - research: research/whole-bundle-view-4hki
    question: change-detection
---

# Decision

When a file of a served bundle changes, the agent-cli core shall learn it through a change port that names no detection technology, served by an fsnotify adapter that watches every bundle directory, adds a watch for each new directory and debounces a burst of writes, and by a polling adapter that compares a fingerprint of the bundle's entries each interval and takes over when watching fails or is unsupported; the server shall then read the bundle again and push one server-sent event to each open page, which reloads its content.

# Reason

fsnotify watches one directory at a time, has no polling backend, does not work on network or FUSE file systems and fails at the system's watch limits, so watching alone misses changes on some disks.[^research] A port keeps the core independent of the detection technology, as the user required for the tree check, and a one-way server-sent event fits an endpoint that answers only GET requests.

# Options considered

| Option                                                                                     | Gains                                                                             | Costs                                                                   |
| ------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| A. A change port with fsnotify and polling adapters, pushed as server-sent events (chosen) | Fast on local disks, correct on network disks; the core does not know the adapter | Two adapters to test; a new host capability and the fsnotify dependency |
| B. Polling only                                                                            | One adapter, no new dependency                                                    | Up to one interval of delay; a full walk each interval                  |
| C. The page polls for a version                                                            | No push channel                                                                   | Delay; the server still detects changes                                 |

# Holds either way

- After a change the server reads the whole bundle again, and decision invalid-bundle-mlma decides what an invalid read shows.

[^research]: Whole-bundle view facts, section artifact-presentation
