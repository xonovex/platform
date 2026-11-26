---
type: Workflow Decision
schema: workflow/decision/1
title: Typed facts, with outlines for navigation only
description: Counts, sorts, filters and links between documents come only from required keys; a body is shown verbatim and its heading outline only navigates that document.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:06:48Z}
verified: {by: human:deorder, at: 2026-11-25T23:06:48Z}
state: settled
depends_on:
  - decisions/required-keys-5xmk
  - decisions/key-migration-j3ja
  - decisions/fixme-notes-ft52
supersedes:
  - decisions/typed-facts-23x3
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
answers:
  - research: research/whole-bundle-view-4hki
    question: typed-facts
---

# Decision

When the viewer counts, sorts, filters or links documents, it shall read the facts only from required frontmatter keys, and when it shows a body, it shall show it verbatim and use the body's heading outline only to navigate inside that same document; the FIXME marker search of decision fixme-notes-ft52 stays the single exception, and the activity list comes from typed log entries.

# Reason

Decision required-keys-5xmk makes every key required and decision key-migration-j3ja migrates every bundle here, so the "not recorded" state the superseded decision described cannot occur; a heading outline used only for jump links inside one document counts nothing and links no other document, which resolves the conflict between the body outline and the typed-facts rule.[^critique]

# Options considered

| Option                                                       | Gains                                                                                                 | Costs                            |
| ------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------- | -------------------------------- |
| A. A precise rule with outlines for navigation only (chosen) | One rule that matches the required keys and the outline; a clear line for where body text may be read | One more superseded decision     |
| B. Drop the outline                                          | No reading of body text apart from FIXME                                                              | Long documents get no navigation |

# Holds either way

- A body is shown in full and verbatim.

[^critique]: Viewer plan, round one, findings 15 and 20
