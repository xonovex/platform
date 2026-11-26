---
type: Workflow Work Item
schema: workflow/work-item/1
title: Pooled comparison of the skill evaluations
description: agent-eval compares a run with its baseline by the pooled with-skill pass rate at one-sided 95 percent confidence, and every changed skill is compared on six runs.
generated: {by: revising-plan/7.0.0, at: 2026-11-26T22:55:34Z}
status: draft
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/skill-eval-baselines-g2wf
  - work/vcs-neutral-skills-k3ir
decisions:
  - decisions/pooled-eval-comparison-ob4n
  - decisions/migrate-before-baseline-k3ms
criteria:
  - id: c1
    text: "No changed skill, using-git included, drops beyond tolerance against its baseline under the pooled comparison on six runs of every case."
    verification: "Run agent-eval baseline compare with the pooled comparison for every changed skill and protocol, after the operator approves the paid runs and their cap."
skills_to_consult:
  - evaluating-skills
  - authoring-tests
---

# Objective

The workflow change can show that no skill it touched got worse, with a comparison that tells a regression from the noise of a few runs.
