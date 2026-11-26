---
type: Workflow Decision
schema: workflow/decision/1
title: Keep the last valid state, marked
description: While a bundle has a failing finding, the viewer shows its last valid state under a banner that links to the findings.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T21:58:53Z}
verified: {by: human:deorder, at: 2026-11-25T21:58:53Z}
state: settled
depends_on:
  - decisions/web-delivery-gj26
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
answers:
  - research: research/whole-bundle-view-4hki
    question: invalid-bundle
---

# Decision

When a read of a bundle yields a failing finding, the viewer shall keep showing the last valid Snapshot of that bundle under a banner that names the time it became out of date and the number of findings and links to a page that lists them, and when the bundle has not been valid since the server started, the viewer shall show only that findings page.

# Reason

The library returns a model only when no finding fails, and a skill run passes through invalid states while it writes files, so a live page that blanked on every finding would flicker during each run; the banner keeps real errors visible.[^research] A partial model that decodes only the passing documents was excluded, because it would break the library's rule and its parity with the validator.

# Options considered

| Option                                                 | Gains                                             | Costs                                                              |
| ------------------------------------------------------ | ------------------------------------------------- | ------------------------------------------------------------------ |
| A. Keep the last valid state under a banner (chosen)   | No flicker during a run; real errors stay visible | A reader can act on an out-of-date state if they ignore the banner |
| B. Show only the findings                              | Never shows an old state                          | The page blanks during every skill run                             |
| C. A partial model of the passing documents (excluded) | Shows most of the bundle                          | Breaks the library's rule and its parity with the validator        |

[^research]: Whole-bundle view facts, sections workflow-library and Inference
