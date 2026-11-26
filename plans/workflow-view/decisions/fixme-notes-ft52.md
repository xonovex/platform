---
type: Workflow Decision
schema: workflow/decision/1
title: FIXME notes by marker search
description: The viewer finds FIXME notes with revising-plan's marker search and reads their disposition from typed data, as the one exception to typed facts.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T22:22:11Z}
verified: {by: human:deorder, at: 2026-11-25T22:22:11Z}
state: settled
status: deprecated
superseded_by: decisions/fixme-marker-6vcd
depends_on:
  - decisions/typed-facts-23x3
  - decisions/schema-additions-ytau
sources:
  - id: inputs
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/revising-plan/references/inputs.md
    title: Inputs of revising-plan
answers: []
---

# Decision

When the viewer lists what needs the person, it shall find FIXME notes with the same marker search that revising-plan uses over the bundle's Markdown files outside `log/`, treat a note as dispositioned when a typed disposition of a log entry quotes it, show a note in an append-only file as dispositioned and staying, and treat this marker search as the only exception to decision typed-facts-23x3.

# Reason

FIXME notes are body text by definition, written next to the sentence they concern, and revising-plan itself finds them by a marker search and counts a note as waiting while no disposition quotes it; with typed dispositions, only the marker remains untyped.[^inputs] Text the operator struck or replaced inline without the marker cannot be found by a search, so the viewer does not show it.

# Options considered

| Option                                                            | Gains                                                                | Costs                                                     |
| ----------------------------------------------------------------- | -------------------------------------------------------------------- | --------------------------------------------------------- |
| A. A narrow exception: marker search, typed dispositions (chosen) | Notes appear where they were left; waiting or dispositioned is typed | One recorded exception; unmarked struck text is not shown |
| B. No FIXME notes on the viewer                                   | No exception                                                         | Notes are visible only inside the bodies                  |
| C. A typed `notes:` key                                           | Fully typed                                                          | Changes how notes are written; a note loses its place     |

[^inputs]: Inputs of revising-plan, lines 5 to 26
