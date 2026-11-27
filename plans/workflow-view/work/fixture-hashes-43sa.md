---
type: Workflow Work Item
schema: workflow/work-item/1
title: Quoted hashes in the evaluation fixtures
description: The fixture verdicts hold their worktree hash as text, and the output baselines of the skills whose fixtures change are recorded again.
generated: {by: revising-plan/7.0.0, at: 2026-11-27T14:16:14Z}
verified: {by: human:deorder, at: 2026-11-27T14:16:14Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/pooled-eval-comparison-qjqz
  - work/typed-acceptances-cjkl
decisions:
  - decisions/fixtures-without-generated-files-svb6
  - decisions/all-follow-ups-here-jeil
criteria:
  - id: c1
    text: "No verdict of an evaluation fixture holds an integer worktree hash, and the output of `plan-bundle.py validate --format json` over every fixture bundle differs from its output before the change only in the six bundles that held one, where each integer-hash finding gives way to the missing `verdicts/index.md` finding it hid."
    verification: "`plan-bundle.py validate --format json` over every fixture bundle before and after the change, compared bundle by bundle."
  - id: c2
    text: "The parity suite passes under its stated relation over the changed fixtures."
    verification: "`npx moon run shared-workflow-go:ci-integration --force` in the Nix shell."
  - id: c3
    text: "The output baselines of preparing-delivery, validating-work-item, recording-handoff and settling-questions are recorded again from their changed directories within a spend cap the operator approves before the run, and each passes the pooled comparison within tolerance."
    verification: "`agent-eval output` for the four skills with `--max-cost-usd` set to the approved cap, then `agent-eval baseline compare`, with the cost of each run read from `.agent-eval/results/cost-history.json`."
skills_to_consult:
  - evaluating-skills
---

# Objective

The skills under evaluation read a worktree hash that is text, as every real verdict holds it, and their baselines measure the fixtures as they are now.
