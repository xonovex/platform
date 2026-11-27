---
type: Workflow Work Item
schema: workflow/work-item/1
title: Snapshot of a bundle in agent-cli
description: The agent-cli workflow core checks the schema contract, builds one Snapshot with phases and attention and keeps the last valid one.
generated: {by: revising-plan/7.0.0, at: 2026-11-27T12:02:53Z}
verified: {by: human:deorder, at: 2026-11-27T12:02:53Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/library-derivations-grhm
decisions:
  - decisions/run-in-progress-signal-3inw
  - decisions/derivation-placement-wigl
  - decisions/invalid-bundle-mlma
  - decisions/fixme-marker-6vcd
  - decisions/representation-rnat
  - decisions/typed-facts-rule-loqf
  - decisions/schema-contract-check-bmnf
  - decisions/stage-unchanged-44vw
  - decisions/page-corrections-nxhr
  - decisions/answers-key-t2vh
  - decisions/typed-roadmap-765n
criteria:
  - id: c1
    text: "A read that yields a failing finding returns the last valid Snapshot of that bundle marked with the time it went out of date and the findings, each member of a family on its own, and a bundle that was never valid yields a findings Snapshot."
    verification: "go test ./internal/workflow/... in agent-cli-go with a fake host over a bundle and a family."
  - id: c2
    text: "Every count on the overview equals the count its rule defines for a fixture bundle."
    verification: "Golden tests of the Snapshot over a fixture bundle."
  - id: c3
    text: "With schemas that lack a key the library reads, agent-cli stops before reading a bundle and names the plugin to update."
    verification: "An integration test with a skills directory whose schema lacks a listed key."
  - id: c4
    text: "agent-cli workflow status prints the same text and JSON as before this change for named fixture bundles that hold self-check, failing and changed verdicts."
    verification: "A golden test of the status command over those fixtures."
  - id: c5
    text: "The attention list holds every open decision, failing criterion, undispositioned finding, unanswered research question, page correction without a disposition and FIXME note without a disposition, and a family Snapshot orders its bundles by the roadmap."
    verification: "Golden tests of the Snapshot over a fixture bundle and the fixture family."
  - id: c6
    text: "When a bundle file other than a log entry, index.md or log.md changes between two reads after the bundle's latest log entry, the Snapshot marks a run in progress until a log entry that is not older than the newest change appears."
    verification: "Unit tests of the Snapshot over sequences of reads, one of them through a fake host with file times."
---

# Objective

The viewer renders one immutable Snapshot that holds the facts, the phases and what needs the person.
