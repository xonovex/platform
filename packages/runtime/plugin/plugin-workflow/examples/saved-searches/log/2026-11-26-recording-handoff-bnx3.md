---
type: Workflow Log Entry
schema: workflow/log-entry/1
title: Key migration for the change hash of verdicts
description: Added the change hash method of decision change-proof-fp4h of the workflow-view change to every verdict of this bundle, with no body and no existing key changed.
generated: {by: recording-handoff/7.0.0, at: 2026-11-26T07:41:22Z}
skill: recording-handoff
action: Update
touched:
  - verdicts/store-saved-searches-on-the-customer-account-gc6s
---

Key migration of the workflow-view change, under the exception of its decision key-migrations-76c4: a verdict made before the change hash existed records change_hash_method none, as decision unserved-operations-rfr2 defines for a verdict made without a method.
