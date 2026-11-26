---
type: Workflow Work Item
schema: workflow/work-item/1
title: Tree check port with a git adapter
description: agent-cli checks a verdict against its worktree or its delivered change through a version-control port whose git adapter writes nothing.
generated: {by: defining-work-items/7.0.0, at: 2026-11-26T01:03:34Z}
verified: {by: human:deorder, at: 2026-11-26T01:03:34Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/cli-snapshot-oj2g
  - work/vcs-neutral-skills-k3ir
decisions:
  - decisions/isolated-tree-check-jwsu
  - decisions/change-proof-fp4h
  - decisions/vcs-neutral-workflow-4lqm
  - decisions/unserved-operations-rfr2
  - decisions/manual-slow-gates-lkqu
criteria:
  - id: c1
    text: "The git adapter returns the same hash as the validator's routine for a worktree with modified, untracked, deleted, LFS and line-ending-normalized files."
    verification: "An integration test on a scratch repository, run as a slow gate."
  - id: c2
    text: "A check of a worktree that changed after its verdict leaves the repository's files, LFS store included, unchanged apart from modification times."
    verification: "An integration test that lists the git directory's files and sizes before and after a check, run as a slow gate."
  - id: c3
    text: "A hash made by another method, or by the method none, reports not checked or not checkable with the reason."
    verification: "Unit tests of the core with fake adapters."
  - id: c4
    text: "When the worktree no longer exists, a delivery rebased onto a main line that moved shows the commit whose change hash equals the verdict's, and a conflict-resolved rebase shows not provable."
    verification: "Integration tests on scratch repositories, run as a slow gate."
skills_to_consult:
  - using-git
---

# Objective

A person can see whether each verdict still describes the code it checked, also after delivery and whatever the version-control technology.
