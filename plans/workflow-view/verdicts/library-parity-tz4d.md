---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the library parity
description: The typed model exposes every typed key, the change hash keys and the roadmap, and the parity suite fails when a schema no longer defines a key the library reads.
generated: {by: validating-work-item/7.0.0, at: 2026-11-26T17:03:00Z}
work: work/library-parity-tz4d
worktree_hash: 2c7f8e78c4bb4cdf66650836f588c1143d079849
worktree_hash_method: git
source: independent
results:
  - criterion: c2
    result: pass
    evidence: "go test -count=1 ./pkg/workflow/... ./pkg/open/... in packages/library/shared-workflow-go passes at 100 percent coverage; workflow_test.go compares every key of decision key-set-restated-np4y, Verdict.ChangeHashMethod and Verdict.ChangeHash, and roadmap_test.go and open_test.go the typed roadmap of a family."
  - criterion: c3
    result: pass
    evidence: "go test -count=1 -tags=integration -overlay with a copy of the schemas that renames worktree_hash_method and page_corrections: TestTheSchemasDefineEveryKeyTheLibraryReads fails with 'Workflow Verdict (workflow/verdict/1): the schema does not define the key worktree_hash_method'; it passes on the schemas of the skills."
change_hash: d10284b8fe4c074b9399b81cdbfa1d392112b0f5
change_hash_method: git
---

# Result

Both criteria pass on the tree of commit 393b96a6.

# Criteria

## c2

- Command: `go test -count=1 -cover ./pkg/workflow/... ./pkg/open/...` in `packages/library/shared-workflow-go`.
- Observed: both packages pass at 100.0 percent; every restated key decodes into a typed field with named enum types; `HashMethod` holds `HashGit` and `HashNone`; `workflow.Roadmap` keeps the changes in file order and `open.FamilyResult.Roadmap` returns them from the family read.
- Limits: the Go enum values were not compared with the enums of the schemas; the tests use in-memory bundles, as the verification asks.

## c3

- Command: `go test -count=1 -tags=integration ./internal/parity/`, then the same with `-overlay` pointing `skillsDirectory` at a copy under `/tmp` whose verdict and research schemas lack `worktree_hash_method` and `page_corrections`.
- Observed: the run on the real schemas passes; the run on the copy fails only `TestTheSchemasDefineEveryKeyTheLibraryReads`, naming the type and each missing key, while the other parity tests pass.
- Limits: the validator ran the `go test` command of the moon task directly; a key removed from one `oneOf` alternative only was not tested.

# Could not check

- Whether the enum values of the Go constants equal the enums of the schemas.
