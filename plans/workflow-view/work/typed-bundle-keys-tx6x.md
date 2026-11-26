---
type: Workflow Work Item
schema: workflow/work-item/1
title: Typed bundle keys in the skills and both checkers
description: The skills write the required keys, and the reference validator and shared-workflow-go enforce each new rule together, with parity cases.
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
  - decisions/typed-facts-rule-loqf
  - decisions/required-keys-oneof-7wtm
  - decisions/key-set-restated-np4y
  - decisions/page-corrections-nxhr
  - decisions/answers-key-t2vh
  - decisions/change-proof-fp4h
  - decisions/parity-relation-vjk6
  - decisions/fixme-marker-6vcd
  - decisions/pooled-eval-comparison-ob4n
criteria:
  - id: c1
    text: "Every key of decision key-set-restated-np4y and the change hash keys of decision change-proof-fp4h are defined in the version 1 schema of their type, required where they apply through oneOf alternatives keyed by a const value, using no keyword either checker lacks, and filled by the template of their writer."
    verification: "Review each schema and template against the two decisions, and load every schema with plan-bundle.py validate and go test ./pkg/schema/... in shared-workflow-go."
  - id: c2
    text: "plan-bundle.py and shared-workflow-go both report a missing required key, a duplicate id, an answers entry that names no question of a current research file and every other unresolved reference, and neither reports a research question that no decision answers."
    verification: "npx moon run shared-workflow-go:go-test-integration passes with one mutation case for each rule under the relation of decision parity-relation-vjk6."
  - id: c3
    text: "Every bundle in this repository reports the same findings under the new schemas as it did after the key migration."
    verification: "Run plan-bundle.py validate --format json on every bundle and compare with the output recorded by work/key-migration-672g."
  - id: c5
    text: "The research template and research-file reference of researching-change name the same generated.by actor and log skill."
    verification: "Read both files."
  - id: c6
    text: "The evaluations of every changed skill show no drop beyond tolerance against their baseline under the pooled comparison."
    verification: "Run agent-eval baseline compare with the pooled comparison on six runs of every case, after the operator approves the paid runs and their cap; the runs are those of work/pooled-eval-comparison-qjqz."
  - id: c7
    text: "recording-handoff defines the FIXME marker of decision fixme-marker-6vcd once, and the search of revising-plan finds exactly the notes that rule defines."
    verification: "Read both skills, and run the revising-plan search on a fixture bundle that holds each note form and each kind of mention."
skills_to_consult:
  - writing-python
  - authoring-skills
---

# Objective

The workflow skills record every fact the viewer counts or links as a required, validated key, and both checkers enforce each rule from the same commit on.
