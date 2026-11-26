---
type: Workflow Decision
schema: workflow/decision/1
title: The complete key set, restated
description: One current list of the keys seven skills gain, with answers always present, the conditional keys as oneOf alternatives and page_corrections in research.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T00:05:09Z}
verified: {by: human:deorder, at: 2026-11-26T00:05:09Z}
state: settled
depends_on:
  - decisions/typed-facts-rule-loqf
  - decisions/required-keys-oneof-7wtm
  - decisions/answers-key-t2vh
  - decisions/page-corrections-nxhr
  - decisions/vcs-neutral-workflow-4lqm
supersedes:
  - decisions/required-key-set-aqb3
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-two-terg.md
    title: Viewer plan, round two
answers:
  - research: research/whole-bundle-view-4hki
    question: schema-additions
---

# Decision

When this change is delivered, the version 1 schemas, templates and skill text shall define these keys, each id unique in its file and each reference to an id resolved by both `plan-bundle.py validate` and `shared-workflow-go` under the parity relation, with a key that applies only in some cases expressed as `oneOf` alternatives keyed by a `const` value:

- recording-handoff, for the shared types: plan `success_criteria[{id, text}]`; decision `answers[{research, question}]` on every decision, possibly empty; log entry `dispositions[{source, item, disposition, rationale, touched}]` on an entry whose `skill` is `revising-plan`.
- critiquing-plan: critique `findings[{id, title, severity, confidence, pass, review, section, failure_mode, evidence, direction}]`, with `review` in the skill's words confirmed, changed or refuted on a finding whose `pass` is `first`.
- researching-change: research `page_corrections[{id, page, text}]`.
- validating-work-package: close-out `source`; for each entry of `criteria`, `success_criterion`, and `gate` and `owner` on an entry whose `status` is `gated` or `open`; `blockers[{name, kind, owner, gates}]`; `register[{question, owner, recommendation, recorded}]`; `seeds[{title}]`.
- validating-work-item: verdict `worktree_hash_method`.
- implementing-work-item: implementation notes `self_check[{criterion, result}]`.
- preparing-delivery: inline comment `decision` on a comment whose `label` is `decision`.

# Reason

Decisions answers-key-t2vh, required-keys-oneof-7wtm and page-corrections-nxhr each changed part of the superseded list while it stayed current, so the work could build a conditional `answers` rule and the old key name; one restated list removes the contradiction.[^critique]

# Options considered

| Option                                                   | Gains                                              | Costs                                                       |
| -------------------------------------------------------- | -------------------------------------------------- | ----------------------------------------------------------- |
| A. Supersede with one restated list (chosen)             | One current list that matches every later decision | One more superseded decision                                |
| B. Keep the old list and let later decisions override it | No new file                                        | Two current sources for one fact that contradict each other |

[^critique]: Viewer plan, round two, finding 24
