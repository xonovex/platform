---
type: Workflow Decision
schema: workflow/decision/1
title: Key migrations until delivery
description: Until this change is delivered, every bundle in this repository may receive key-only migrations, each a revertible commit with its own log entry, as an exception to the append-only rule.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T00:08:08Z}
verified: {by: human:deorder, at: 2026-11-26T00:08:08Z}
state: settled
depends_on:
  - decisions/marketplace-preview-whla
  - decisions/key-set-restated-np4y
  - decisions/migrate-before-baseline-k3ms
supersedes:
  - decisions/key-migration-j3ja
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-two-terg.md
    title: Viewer plan, round two
  - id: layout
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/layout.md
    title: Bundle layout and owners of each type
answers:
  - research: research/whole-bundle-view-4hki
    question: schema-evolution
---

# Decision

When the keys of decision key-set-restated-np4y or a later revision of them during this change require it, every bundle in this repository, including `plans/workflow-view` and the evaluation fixtures, may receive key-only migrations that change no body and no existing key, each in its own commit that can be reverted alone and each recorded in one `action: Update` log entry of the migrated bundle that names the migration; this exception to the rule that decisions, research, critiques and log entries are never edited ends when the change is delivered, and it builds no migration tool.

# Reason

The superseded exception allowed one migration in the commit that changed the schemas, but decision migrate-before-baseline-k3ms separates the fixture migration from the schema change, and a key may still change during the work, as the rename to `page_corrections` showed, which would have needed a second exception;[^critique] revertible key-only commits keep each step undoable without editing frozen content.[^layout]

# Options considered

| Option                                            | Gains                                                       | Costs                                                          |
| ------------------------------------------------- | ----------------------------------------------------------- | -------------------------------------------------------------- |
| A. The exception covers the whole change (chosen) | Schemas can settle during the work; each step is revertible | The exception lasts until delivery                             |
| B. One migration, revert only                     | The narrowest exception                                     | Every schema revision reverts and redoes every migrated bundle |

[^critique]: Viewer plan, round two, finding 33

[^layout]: Bundle layout and owners of each type, lines 53 to 63
