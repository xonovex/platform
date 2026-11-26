---
type: Workflow Decision
schema: workflow/decision/1
title: A defined FIXME marker
description: A FIXME note is an HTML comment or a line that starts with FIXME, outside code, defined once in recording-handoff and used by revising-plan and the viewer alike.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:42:19Z}
verified: {by: human:deorder, at: 2026-11-25T23:42:19Z}
state: settled
depends_on:
  - decisions/typed-facts-rule-loqf
  - decisions/required-key-set-aqb3
supersedes:
  - decisions/fixme-notes-ft52
sources:
  - id: inputs
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/revising-plan/references/inputs.md
    title: Inputs of revising-plan
answers: []
---

# Decision

When revising-plan or the viewer looks for FIXME notes in a bundle's Markdown files outside `log/`, it shall count as a note only an HTML comment whose text starts with `FIXME` or a line whose text, after an optional list marker, starts with `FIXME:`, never text inside fenced code blocks or inline code, by the one rule that recording-handoff defines; the viewer shall treat a note as dispositioned when a typed disposition of a log entry quotes it and show a note in an append-only file as dispositioned and staying, and this marker stays the single exception to decision typed-facts-rule-loqf.

# Reason

The search revising-plan uses matches every mention of the word, which a model can judge but a program cannot, so in this bundle it found seven lines and no note, and a viewer would list them as needing the person with no disposition able to clear them;[^inputs] one exact marker removes those matches for both tools and keeps the two forms people type. A note written in the middle of a sentence is no longer found by either tool.

# Options considered

| Option                                            | Gains                                                        | Costs                                                            |
| ------------------------------------------------- | ------------------------------------------------------------ | ---------------------------------------------------------------- |
| A. A defined marker shared by both tools (chosen) | No false matches in prose; one rule; both natural forms work | revising-plan's search changes; a note mid-sentence is not found |
| B. HTML comments only                             | The most unambiguous form                                    | A visible FIXME line is no longer a note                         |
| C. Keep the loose search with possible notes      | No rule change                                               | A permanent list of false items                                  |

[^inputs]: Inputs of revising-plan, lines 14 to 26
