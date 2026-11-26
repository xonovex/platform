---
type: Workflow Decision
schema: workflow/decision/1
title: A one-time key migration inside this change
description: The change adds the new keys to every bundle in this repository in the same commit as the schemas, adding keys only, as a recorded exception to the append-only rule.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:05:52Z}
verified: {by: human:deorder, at: 2026-11-25T23:05:52Z}
state: settled
status: deprecated
superseded_by: decisions/key-migrations-76c4
depends_on:
  - decisions/marketplace-preview-whla
  - decisions/required-key-set-aqb3
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
  - id: layout
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/layout.md
    title: Bundle layout and owners of each type
answers:
  - research: research/whole-bundle-view-4hki
    question: schema-evolution
---

# Decision

When this change makes the new keys required, the same commit shall add them to every bundle in this repository, including `plans/workflow-view` and the evaluation fixtures, adding keys only and changing no body and no existing key, with one `action: Update` log entry for each migrated bundle that names the migration; this is a one-time exception to the rule that decisions, research, critiques and log entries are never edited, and it builds no migration tool.

# Reason

Without the keys, every bundle here fails its own schemas, and this change could not be closed out with the skills it delivers;[^critique] the added keys restate as data what the bodies already say, so the meaning of no frozen file changes.[^layout] Bundles that preview users wrote are not migrated for them, as decision marketplace-preview-whla accepts, so a reusable tool would be temporary code that parses prose.

# Options considered

| Option                                                | Gains                                                                           | Costs                                                            |
| ----------------------------------------------------- | ------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| A. One-time key migration inside this change (chosen) | Every bundle here stays valid; this change can be closed out; no temporary tool | A recorded one-time exception to the append-only rule            |
| B. A migration command in the validator               | Preview users can migrate                                                       | Temporary code that parses prose; contradicts the preview ruling |
| C. A fresh bundle                                     | No exception                                                                    | This bundle becomes invalid and the viewer cannot show it        |

[^critique]: Viewer plan, round one, finding 19

[^layout]: Bundle layout and owners of each type, lines 53 to 63
