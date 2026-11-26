---
type: Workflow Work Item
schema: workflow/work-item/1
title: Typed model and key contract
description: shared-workflow-go decodes every new key and the roadmap into its typed model and holds the list of keys it reads.
generated: {by: defining-work-items/7.0.0, at: 2026-11-26T01:03:34Z}
verified: {by: human:deorder, at: 2026-11-26T01:03:34Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/typed-bundle-keys-tx6x
  - work/typed-roadmap-okbb
decisions:
  - decisions/key-set-restated-np4y
  - decisions/typed-roadmap-765n
  - decisions/schema-contract-check-bmnf
  - decisions/change-proof-fp4h
criteria:
  - id: c2
    text: "The typed model exposes every new key, the change hash keys and the roadmap of a family."
    verification: "go test ./pkg/workflow/... ./pkg/open/... in shared-workflow-go over in-memory bundles."
  - id: c3
    text: "The library holds the list of keys it reads, and the parity suite fails when a schema no longer defines one of them."
    verification: "Run npx moon run shared-workflow-go:go-test-integration once with a schema that lacks a listed key and read the failure."
---

# Objective

Any Go consumer reads the new keys and the roadmap as typed values, and knows which keys it depends on.
