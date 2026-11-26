---
type: Workflow Decision
schema: workflow/decision/1
title: Overview, type pages and document pages
description: The viewer has three levels, an overview with a phase task list, a page per type and a page per document, under one set of encoding and safety rules.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T21:46:36Z}
verified: {by: human:deorder, at: 2026-11-25T21:46:36Z}
state: settled
depends_on:
  - decisions/typed-facts-23x3
  - decisions/web-pages-epb2
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
answers:
  - research: research/whole-bundle-view-4hki
    question: representation
---

# Decision

When the viewer shows a bundle, it shall offer an overview page (a task list of the phases with one status word and one fact each, a "needs you" list and the latest activity), one page for each type (research, decisions, plan, critique, work with the dependency graph, validation, delivery, close-out, log, and diagrams with extensions), and one page for each document (its typed facts, its trace links in both directions and its body rendered from Markdown); and every page shall show status as a word with color only as support, counts instead of percents, severity and confidence as separate columns, superseded decisions and corrected research folded, the origin of a document as person, agent or process with a verified mark only on the plan, decisions and work items, and the age in state; render Markdown with raw HTML switched off; show diagrams only as images under a restrictive Content Security Policy; and meet WCAG 2.2 AA.

# Reason

The research favors overview first with two further levels of detail, a task list in any order with few statuses, words that never rely on color, counts over percents, severity and confidence kept apart, append-only decision logs and traces in both directions.[^research] Bodies and diagrams come from files the viewer does not trust, and the page is served from a local endpoint, so raw HTML stays off and an SVG never runs as inline markup.

# Options considered

| Option                                                                     | Gains                                                                              | Costs                                                              |
| -------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| A. Overview, type pages and document pages under one set of rules (chosen) | Follows the research at each level; every fact links to its source; safe rendering | The most pages to build and test                                   |
| B. A board for work items and a document tree                              | Familiar from Jira and Linear                                                      | Blocked work has no column; research and critique get no structure |
| C. One long page                                                           | One URL; browser search                                                            | Everything at once; slow to scan                                   |

# Holds either way

- Every count comes from a typed key, as decision typed-facts-23x3 states.

[^research]: Whole-bundle view facts, sections status-presentation and artifact-presentation
