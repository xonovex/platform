---
type: Workflow Decision
schema: workflow/decision/1
title: The existing parity relation, stated
description: The plan and the work name the parity suite's rules instead of equal findings, and every new rule gets a mutation case under those rules.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T00:00:02Z}
verified: {by: human:deorder, at: 2026-11-26T00:00:02Z}
state: settled
depends_on:
  - decisions/required-keys-oneof-7wtm
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-two-terg.md
    title: Viewer plan, round two
  - id: parity-test
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/internal/parity/parity_integration_test.go
    title: Parity suite
answers: []
---

# Decision

When this change states or tests agreement between `plan-bundle.py validate` and `shared-workflow-go`, it shall use the parity suite's relation: every finding of the library is one the validator reports, every bundle the validator accepts yields a model, a bundle with any error other than a stale generated file yields no model, a YAML syntax finding is compared by its file only, and a model finding is the library's own; every new rule shall add a mutation case under this relation, and the library shall not check whether `index.md` and `log.md` are current.

# Reason

The library leaves the generated files to the writer, and most fixtures that fail today fail only on that check, so equal findings could not pass; the parity suite already enforces this exact relation, and the viewer derives its own lists from the documents and needs no generator.[^parity-test][^critique]

# Options considered

| Option                                              | Gains                                                                 | Costs                                                           |
| --------------------------------------------------- | --------------------------------------------------------------------- | --------------------------------------------------------------- |
| A. Keep the existing relation and state it (chosen) | Matches the library's contract and suite; no generator in the library | Stale generated files stay the writer's and validator's concern |
| B. Full equality with a generator in the library    | One answer from both checkers                                         | A large port the viewer does not need                           |

[^critique]: Viewer plan, round two, finding 2

[^parity-test]: Parity suite, lines 3 to 11
