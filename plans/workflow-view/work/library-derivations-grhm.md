---
type: Workflow Work Item
schema: workflow/work-item/1
title: Library derivations of the skills' rules
description: shared-workflow-go derives proof, next steps, traces, provenance, activity and body outlines as pure functions.
generated: {by: defining-work-items/7.0.0, at: 2026-11-26T01:03:34Z}
verified: {by: human:deorder, at: 2026-11-26T01:03:34Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/library-parity-tz4d
decisions:
  - decisions/derivation-placement-wigl
  - decisions/fixme-marker-6vcd
  - decisions/typed-facts-rule-loqf
  - decisions/stage-unchanged-44vw
  - decisions/vcs-neutral-workflow-4lqm
  - decisions/isolated-tree-check-jwsu
  - decisions/change-proof-fp4h
  - decisions/unserved-operations-rfr2
  - decisions/answers-key-t2vh
  - decisions/page-corrections-nxhr
criteria:
  - id: c1
    text: "An item is proven only when its verdict is independent, every result passes and its hash equals a given hash made by the same method, and a verdict whose hash method is none reports freshness as not checkable."
    verification: "go test ./pkg/progress/... in shared-workflow-go with verdicts and hashes of each method."
  - id: c2
    text: "The next step of every item follows the preconditions of the workflow skills, including a dependency without an independent passing verdict."
    verification: "go test of the next-step package over in-memory bundles."
  - id: c3
    text: "No derivation reads the disk, the clock or a version-control tool, and every package edge is in the import table."
    verification: "npx moon run shared-workflow-go:go-test-arch passes."
  - id: c4
    text: "progress.Stage returns the same stage as before for every item of every fixture bundle."
    verification: "A unit test that compares the stages with recorded values."
  - id: c5
    text: "The traces list every research question without an answering decision and every page correction without a disposition."
    verification: "go test of the trace package over bundles with answered and unanswered questions and corrections."
  - id: c6
    text: "The FIXME notes the body package finds are exactly the notes decision fixme-marker-6vcd defines."
    verification: "go test of the body package over documents with each note form and each kind of mention."
---

# Objective

Every consumer of the library gets the workflow's own rules for proof, next steps, traces and provenance from one place.
