---
type: Workflow Work Item
schema: workflow/work-item/1
title: Version-control operations in the workflow skills
description: recording-handoff defines the version-control operations, using-git serves them for git, an invoker or nobody may serve them instead, and a repository check keeps commands out of the workflow skills.
generated: {by: revising-plan/7.0.0, at: 2026-11-26T22:58:51Z}
verified: {by: human:deorder, at: 2026-11-26T22:58:51Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/typed-bundle-keys-tx6x
decisions:
  - decisions/vcs-neutral-workflow-4lqm
  - decisions/vcs-operations-wuoh
  - decisions/soft-version-control-sqli
  - decisions/unserved-operations-rfr2
  - decisions/change-proof-fp4h
  - decisions/pooled-eval-comparison-ob4n
criteria:
  - id: c1
    text: "A repository check fails when a SKILL.md, reference, template or schema of a workflow skill names a version-control command, and it reads neither the evaluation fixtures nor sources.json."
    verification: "Its moon task passes on the workflow plugin and fails on a copy with one inserted git command."
  - id: c2
    text: "Every verdict names its hash methods, and preparing-delivery and validating-work-package compare a hash only with one of the same method."
    verification: "Read validating-work-item, preparing-delivery and validating-work-package and run their evaluations."
  - id: c3
    text: "The evaluations of every changed skill, using-git included, show no drop beyond tolerance against their baseline under the pooled comparison."
    verification: "Run agent-eval baseline compare with the pooled comparison on six runs of every case, after the operator approves the paid runs and their cap; the runs are those of work/pooled-eval-comparison-qjqz."
  - id: c4
    text: "using-git provides a git command for every operation that recording-handoff defines, including the patch identifier as the change hash."
    verification: "Compare the operation list of recording-handoff with the methods of using-git."
  - id: c5
    text: "Each operation states its fallback when nobody serves it, and a verdict written without a method records none for both hash methods."
    verification: "Read recording-handoff and run a validating-work-item evaluation case in a directory without git."
  - id: c6
    text: "The workflow plugin declares no dependency on another plugin, and a missing version-control skill stops no step by itself."
    verification: "Read the plugin manifests and run an implementing-work-item evaluation case with only the workflow plugin loaded."
skills_to_consult:
  - authoring-skills
  - using-git
  - using-moon
---

# Objective

The workflow runs with git, with another version-control skill, with a script that does the version-control work, or in a plain directory.
