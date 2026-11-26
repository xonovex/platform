---
type: Workflow Work Item
schema: workflow/work-item/1
title: Typed family roadmap
description: recording-handoff owns a Workflow Roadmap type, both checkers enforce its family rules, and a fixture family and an evaluation case prove them.
generated: {by: revising-plan/7.0.0, at: 2026-11-26T22:58:51Z}
verified: {by: human:deorder, at: 2026-11-26T22:58:51Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/skill-eval-baselines-g2wf
decisions:
  - decisions/typed-roadmap-765n
  - decisions/required-keys-oneof-7wtm
  - decisions/parity-relation-vjk6
  - decisions/pooled-eval-comparison-ob4n
criteria:
  - id: c1
    text: "A family whose roadmap omits a member bundle, names a missing bundle or has a dependency cycle fails validation in plan-bundle.py and in shared-workflow-go alike."
    verification: "npx moon run shared-workflow-go:go-test-integration passes with one family mutation case for each rule."
  - id: c2
    text: "Starting a change in a family adds the change to the roadmap."
    verification: "Run the new recording-handoff evaluation case that starts a change in a family and check its own expectations, because no baseline can hold a case written after it."
  - id: c3
    text: "The layout reference of recording-handoff describes the roadmap as a typed document of the contract."
    verification: "Read references/layout.md of recording-handoff."
  - id: c4
    text: "The existing evaluations of recording-handoff show no drop beyond tolerance against their baseline under the pooled comparison."
    verification: "Run agent-eval baseline compare with the pooled comparison on six runs of every case, after the operator approves the paid runs and their cap; the runs are those of work/pooled-eval-comparison-qjqz."
  - id: c5
    text: "A fixture family of at least three bundles with a typed roadmap exists under the evaluation fixtures of recording-handoff."
    verification: "Run plan-bundle.py validate on the fixture family and expect no error."
skills_to_consult:
  - writing-python
  - authoring-skills
---

# Objective

The order of a family's changes and the dependencies between them are validated data, proven on a fixture family.
