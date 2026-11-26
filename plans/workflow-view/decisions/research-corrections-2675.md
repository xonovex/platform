---
type: Workflow Decision
schema: workflow/decision/1
title: Tracked research corrections
description: Research corrections to other pages are typed and get a disposition from revising-plan, so the viewer can show which are still open.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T22:29:28Z}
verified: {by: human:deorder, at: 2026-11-25T22:29:28Z}
state: settled
status: deprecated
superseded_by: decisions/page-corrections-nxhr
depends_on:
  - decisions/schema-additions-ytau
sources:
  - id: research-file
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/researching-change/references/research-file.md
    title: Research file reference
  - id: inputs
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/revising-plan/references/inputs.md
    title: Inputs of revising-plan
answers:
  - research: research/whole-bundle-view-4hki
    question: schema-additions
---

# Decision

When a research file lists a correction to another page in its typed `corrections`, revising-plan shall take every correction without a disposition as an input and record its outcome as a typed disposition whose `source` is the research file, whose `item` is the correction id and whose `touched` names the changed page, and the viewer shall list every correction without a disposition as needing the person.

# Reason

A research correction changes no page by itself and leaves the fix to the page's owner, and no skill records whether the fix was made, so a typed list alone would show every correction as open forever.[^research-file] revising-plan's existing research input is a later research file that `corrects` an earlier one, not these page corrections, which corrects the reason given in decision schema-additions-ytau.[^inputs]

# Options considered

| Option                                                                | Gains                                                                 | Costs                                                                          |
| --------------------------------------------------------------------- | --------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| A. Keep the key and track each correction with a disposition (chosen) | Every correction ends with an outcome; the viewer shows the open ones | A fourth input for revising-plan; an outside page is recorded only by its path |
| B. Drop the key                                                       | No new key                                                            | Corrections cannot be listed or counted; a wrong page can stay wrong unnoticed |

[^research-file]: Research file reference, section Corrections

[^inputs]: Inputs of revising-plan, lines 5 to 9
