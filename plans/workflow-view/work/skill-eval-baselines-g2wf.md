---
type: Workflow Work Item
schema: workflow/work-item/1
title: Evaluation baselines of the changed skills
description: The trigger and output evaluations of every skill this change touches are recorded on the migrated fixtures before any skill changes.
generated: {by: revising-plan/7.0.0, at: 2026-11-26T22:58:51Z}
verified: {by: human:deorder, at: 2026-11-26T22:58:51Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/key-migration-672g
decisions:
  - decisions/pooled-eval-comparison-ob4n
  - decisions/migrate-before-baseline-k3ms
criteria:
  - id: c1
    text: "A baseline of the trigger and output evaluations exists for every workflow skill and for using-git, recorded on the migrated fixtures from the unchanged skill text."
    verification: "Run agent-eval baseline compare against each baseline, and read git log to show that no skill text changed after the recording commit."
  - id: c2
    text: "Every paid evaluation run started with the operator's approval and stayed within the cost caps of the evaluation tasks."
    verification: "Read the authorization of the log entry of each run and the total that agent-eval cost reports."
skills_to_consult:
  - evaluating-skills
---

# Objective

Each skill this change touches has a measured reference point on the inputs the later comparison uses.
