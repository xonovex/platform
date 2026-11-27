---
type: Workflow Work Item
schema: workflow/work-item/1
title: Typed acceptance of a failed criterion
description: A settled decision accepts failed or blocked criteria in a typed key that both checkers validate and that status and the viewer show as accepted.
generated: {by: defining-work-items/7.0.0, at: 2026-11-27T13:37:46Z}
verified: {by: human:deorder, at: 2026-11-27T13:37:46Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/typed-bundle-keys-tx6x
  - work/library-parity-tz4d
  - work/cli-snapshot-oj2g
  - work/viewer-pages-uakt
decisions:
  - decisions/acceptance-on-a-decision-rtgt
  - decisions/all-follow-ups-here-jeil
  - decisions/stage-unchanged-44vw
criteria:
  - id: c1
    text: "The shared decision schema defines `accepts` as a list of entries that each name a `work` item and one of its `criterion` ids, and both checkers report an entry whose work item or criterion does not exist and an entry on a decision that is not settled or has no `human:` verification."
    verification: "Unit tests of plan-bundle.py and of the Go checker over decisions with each kind of entry, and one parity mutation case for each rule in `shared-workflow-go:ci-integration`."
  - id: c2
    text: "The library's progress of a work item marks a criterion accepted when a settled, verified decision that is not deprecated accepts it and the latest verdict gives it `fail` or `blocked`, and `Stage()` and the outcome of the verdict stay as before."
    verification: "Unit tests of `shared-workflow-go/pkg/progress` over fixture models with an accepted, an unaccepted and a passing criterion, and a deprecated accepting decision."
  - id: c3
    text: "The Snapshot's attention list leaves out an accepted criterion, and the pages of the work item, its verdict and the accepting decision show the criterion as accepted beside its failed result, with a link to the decision."
    verification: "Unit tests of the Snapshot and a page golden test in agent-cli-go over a fixture bundle with an accepted and an unaccepted failure."
  - id: c4
    text: "`agent-cli workflow status` prints the same text and JSON as before for every golden fixture without an acceptance, and for a bundle with one adds the accepted criteria to the work item's text line and an `accepted` key to its JSON."
    verification: "The existing golden tests of status unchanged, and a new golden test over a fixture bundle with an acceptance."
  - id: c5
    text: "The decision template and schema of recording-handoff and the records reference of settling-questions say that only settling-questions writes `accepts`, on a settled decision the operator verified, and what it accepts."
    verification: "A read of the changed skill files against decisions/acceptance-on-a-decision-rtgt, and `npx moon run plugin-workflow:ci-check`."
  - id: c6
    text: "With a settled decision that supersedes decisions/baselines-failure-kept-2bel and accepts c2 of work/skill-eval-baselines-g2wf, `agent-cli workflow status` of plans/workflow-view shows that criterion as accepted, and the bundle's attention list leaves it out."
    verification: "`agent-cli workflow status plans/workflow-view` in text and JSON, and the Snapshot of the bundle through `agent-cli workflow serve`."
skills_to_consult:
  - authoring-tests
  - applying-hexagonal-architecture
---

# Objective

A person who accepted a failed criterion no longer sees it as needing them, and every reader still sees that it failed and who accepted it.
