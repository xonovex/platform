---
type: Workflow Decision
schema: workflow/decision/1
title: Accessibility proven by a browser check and a review
description: axe-core runs in a headless browser from the Nix shell against the served pages, graphs have text equivalents, and the platform team reviews the rest once before close-out.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:28:50Z}
verified: {by: human:deorder, at: 2026-11-25T23:28:50Z}
state: settled
status: deprecated
superseded_by: decisions/accessibility-chromium-giwe
depends_on:
  - decisions/representation-rnat
  - decisions/web-pages-epb2
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
answers: []
---

# Decision

When the viewer's pages are checked for WCAG 2.2 AA, axe-core shall run in a headless browser provided by the Nix shell against the served overview and one page of each type as a slow integration gate, every dependency graph shall have an equivalent text list on the same page, and team `platform` shall review once before close-out the criteria no tool can see (keyboard paths, focus order, link text and both color themes) with the result recorded in the close-out.

# Reason

Automated checkers see only the rules a program can compute, such as names, labels, contrast and landmarks, while focus order, keyboard use, link meaning and the meaning of a graph need a person; the Nix shell has no browser or accessibility tool today, and a Go-only check of the HTML computes no styles and therefore no contrast.[^critique]

# Options considered

| Option                                             | Gains                                                        | Costs                                                         |
| -------------------------------------------------- | ------------------------------------------------------------ | ------------------------------------------------------------- |
| A. A browser check plus a recorded review (chosen) | Every criterion has a proof; graphs are usable without sight | A browser and axe-core in the Nix shell; a manual review step |
| B. A Go-only HTML check                            | No browser; fast                                             | No contrast, focus or keyboard check                          |
| C. Manual review only                              | No new tool                                                  | No regression check after the review                          |

[^critique]: Viewer plan, round one, finding 17
