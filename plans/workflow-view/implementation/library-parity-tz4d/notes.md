---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the library parity
description: The typed model of shared-workflow-go decodes every typed key and the roadmap of a family, and the library holds the keys it reads with a check against the schemas, in commit 82e11f0b.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T17:00:34Z}
work: work/library-parity-tz4d
worktree: ../xonovex-platform-feature-library-parity-tz4d
branch: xonovex-platform/feature/library-parity-tz4d
tasks:
  - id: model
    concern: typed model
    summary: Decoded every key of the restated key set and the change hash keys into typed fields with named enum types, and decoded the roadmap into workflow.Roadmap, returned by open.Family with its findings.
  - id: key-list
    concern: key list and contract check
    summary: Added workflow.ReadKeys with a unit test that keeps it equal to the keys the decoders read, schema.Registry.Undefined, contract.Check and a parity test over the schemas of the skills.
decision_notes:
  - decision: decisions/schema-contract-check-bmnf
    location: packages/library/shared-workflow-go/pkg/schema/keys.go:20
    note: A property whose schema is the absent definition of common defines nothing, because the oneOf alternatives declare a key as absent where it does not apply, and such a declaration alone would hide a removed key.
  - decision: decisions/schema-contract-check-bmnf
    location: packages/library/shared-workflow-go/pkg/workflow/keys.go:82
    note: The list is data in the package that decodes the keys, so the unit test can compare it with every key a decoder reads in both directions.
  - decision: decisions/typed-roadmap-765n
    location: packages/library/shared-workflow-go/pkg/workflow/roadmap.go:33
    note: The roadmap decodes from the document that the family check already read, so a family is read once.
checks:
  - command: npx moon run shared-workflow-go:ci-check shared-workflow-go:go-test-integration agent-cli-go:ci-check
    result: passed, 76 tasks
  - command: npx moon run agent-cli-go:ci-integration
    result: passed, 2 tasks
  - command: go test -tags integration -overlay with a copy of the schemas whose critique schema lacks findings[].review
    result: "TestTheSchemasDefineEveryKeyTheLibraryReads fails: Workflow Critique (workflow/critique/1): the schema does not define the key findings[].review"
self_check:
  - criterion: c2
    result: met
  - criterion: c3
    result: met
---

# Summary

Any Go consumer reads every typed key and the roadmap of a family as typed values, and the parity suite fails when a schema no longer defines a key the library reads. Two exported names changed with no shim, as the line is unreleased: `VerdictSource` is now `CheckSource`, which the close-out shares, and the close-out criterion type is `CloseOutCriterion`, so `SuccessCriterion` names the criterion of a plan.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                       | State |
| --------- | ------------------------------------------------------------------------------------------------------------------------------ | ----- |
| `c2`      | `go test ./pkg/workflow/... ./pkg/open/...` passes at 100 percent coverage over in-memory bundles with every key and a roadmap | met   |
| `c3`      | The parity test failed on a schema copy without `findings[].review` and passes on the schemas of the skills                    | met   |
