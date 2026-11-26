---
type: Workflow Decision
schema: workflow/decision/1
title: A web viewer only
description: The view of a whole bundle is a web viewer in a browser; there is no terminal UI and no line output, and workflow status stays as it is.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T21:32:12Z}
verified: {by: human:deorder, at: 2026-11-25T21:32:12Z}
state: settled
depends_on:
  - decisions/derivation-placement-wigl
supersedes:
  - decisions/view-home-xgvr
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
answers:
  - research: research/whole-bundle-view-4hki
    question: view-home
  - research: research/whole-bundle-view-4hki
    question: tui-framework
---

# Decision

When a person views a bundle, the change shall deliver a web viewer that a browser renders, and it shall deliver no terminal UI and no line output; `agent-cli workflow status` shall stay the existing one-shot command.

# Reason

The user chose the web viewer alone when the terminal framework came up ("Only do the web viewer"). A browser renders the bundle's SVG diagrams and its Markdown bodies and can draw a dependency graph, which a terminal cannot do well.[^research] How the viewer is served and built is left to the next decisions.

# Options considered

| Option                                                                                   | Gains                                                                        | Costs                                                                     |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| D. A web viewer only (chosen, added by the user over the earlier choice)                 | Diagrams, Markdown bodies and graphs render natively; one interface to build | Needs a browser; the terminal research on 80x24 layouts no longer applies |
| A. Two agent-cli commands with a terminal view and a line output (the superseded choice) | Stays inside the terminal                                                    | A second interface the user does not want                                 |
| B. `status --watch`                                                                      | One command                                                                  | Flags valid in one mode only                                              |
| C. A separate binary for a terminal view                                                 | A smaller agent-cli                                                          | A new release line                                                        |

# Holds either way

- The viewer reads only and writes nothing to the bundle.
- The viewer renders the Snapshot that the library facts and the CLI view rules produce, as decision derivation-placement-wigl states.

[^research]: Whole-bundle view facts, sections status-presentation and artifact-presentation
