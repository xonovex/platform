---
type: Workflow Decision
schema: workflow/decision/1
title: The complete set of typed keys, required where they apply
description: Seven skills gain frontmatter keys, required where they apply, so that every count and link of the viewer is typed data.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T22:32:59Z}
verified: {by: human:deorder, at: 2026-11-25T22:32:59Z}
state: settled
status: deprecated
superseded_by: decisions/key-set-restated-np4y
depends_on:
  - decisions/typed-facts-23x3
  - decisions/required-keys-5xmk
  - decisions/vcs-neutral-workflow-4lqm
  - decisions/research-corrections-2675
supersedes:
  - decisions/schema-additions-ytau
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
answers:
  - research: research/whole-bundle-view-4hki
    question: schema-additions
---

# Decision

When this change is delivered, the version 1 schemas, templates and skill text shall define these keys, each required where it applies, each id unique in its file, and each reference to an id resolved by both `plan-bundle.py validate` and `shared-workflow-go` with one parity case for each rule:

- recording-handoff, for the shared types: plan `success_criteria[{id, text}]`; decision `answers[{research, question}]`, required when the decision answers a research question; log entry `dispositions[{source, item, disposition, rationale, touched}]`, required on a revising-plan entry.
- critiquing-plan: critique `findings[{id, title, severity, confidence, pass, review, section, failure_mode, evidence, direction}]`, where `review` uses the skill's words confirmed, changed or refuted and is required on a first-pass finding.
- researching-change: research `corrections[{id, page, text}]`, answered by dispositions as decision research-corrections-2675 states.
- validating-work-package: close-out `source`; for each entry of `criteria`, `success_criterion`, and `gate` and `owner` when its status is gated or open; `blockers[{name, kind, owner, gates}]`; `register[{question, owner, recommendation, recorded}]`; `seeds[{title}]`.
- validating-work-item: verdict `worktree_hash_method`, as decision vcs-neutral-workflow-4lqm states.
- implementing-work-item: implementation notes `self_check[{criterion, result}]`.
- preparing-delivery: inline comment `decision`, required when its label is `decision`.

# Reason

Decision required-keys-5xmk makes every new key required where it applies, which replaces the optional keys of decision schema-additions-ytau; decisions vcs-neutral-workflow-4lqm and research-corrections-2675 add the verdict's hash method and the tracking of research corrections to the same set.[^research]

# Options considered

| Option                                                    | Gains                                                            | Costs                                                                             |
| --------------------------------------------------------- | ---------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| The complete set, required where it applies (chosen)      | Every screen is backed by typed data that the validator enforces | About eight skills and their fixtures change; conditional rules with parity cases |
| The complete set as optional keys (the superseded choice) | Fewer fixture changes                                            | Omissions go unnoticed                                                            |

[^research]: Whole-bundle view facts, sections workflow-skills and Open decisions
