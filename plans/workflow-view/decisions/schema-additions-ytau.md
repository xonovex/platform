---
type: Workflow Decision
schema: workflow/decision/1
title: The complete set of typed keys
description: Seven skills gain optional frontmatter keys so that every count and link of the view is typed data.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T21:10:11Z}
verified: {by: human:deorder, at: 2026-11-25T21:10:11Z}
state: settled
status: deprecated
superseded_by: decisions/required-key-set-aqb3
depends_on:
  - decisions/typed-facts-23x3
  - decisions/schema-evolution-623a
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
answers:
  - research: research/whole-bundle-view-4hki
    question: schema-additions
---

# Decision

When this change is delivered, the schemas, templates and skill text shall define these optional keys, each filled by its writer, each id unique in its file, and each reference to an id resolved by both `plan-bundle.py validate` and `shared-workflow-go` with one parity case for each rule:

- recording-handoff, for the shared types: plan `success_criteria[{id, text}]`; decision `answers[{research, question}]`; log entry `dispositions[{source, item, disposition, rationale, touched}]`.
- critiquing-plan: critique `findings[{id, title, severity, confidence, pass, review, section, failure_mode, evidence, direction}]`, where `review` uses the skill's words confirmed, changed or refuted.
- researching-change: research `corrections[{id, page, text}]`.
- validating-work-package: close-out `source`; for each entry of `criteria`, `success_criterion`, `gate` and `owner`; `blockers[{name, kind, owner, gates}]`; `register[{question, owner, recommendation, recorded}]`; `seeds[{title}]`.
- implementing-work-item: implementation notes `self_check[{criterion, result}]`.
- preparing-delivery: inline comment `decision`.

# Reason

Decision 1 lets the view count and link only typed keys, and the user asked for everything a work package can hold; without research corrections, the close-out register and the gate owners, the view would miss one input of revising-plan and the owner of every gated criterion.[^research] A key on a shared type is owned by recording-handoff because it must be valid for every writer.

# Options considered

| Option                   | Gains                                | Costs                                                           |
| ------------------------ | ------------------------------------ | --------------------------------------------------------------- |
| A. Complete set (chosen) | Every screen is backed by typed data | About seven skills and eight reference rules with parity cases  |
| B. The research set only | Fewer keys                           | Research corrections and gate owners cannot be counted or shown |
| C. Overview only         | The smallest change                  | Item, close-out and research screens fall back to prose         |

# Holds either way

- Every key is optional on the version 1 schemas, as decision schema-evolution-623a states.
- The prose of each body stays, and the view shows it verbatim.

[^research]: Whole-bundle view facts, sections workflow-skills and Open decisions
