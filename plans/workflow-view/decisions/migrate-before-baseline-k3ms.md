---
type: Workflow Decision
schema: workflow/decision/1
title: Migrate the fixtures before the baseline
description: The evaluation fixtures gain the new keys under the old schemas and skill text, the baseline is recorded on them, and only then do the schemas and skills change.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T00:01:28Z}
verified: {by: human:deorder, at: 2026-11-26T00:01:28Z}
state: settled
depends_on:
  - decisions/key-migration-j3ja
  - decisions/eval-baselines-377x
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-two-terg.md
    title: Viewer plan, round two
answers: []
---

# Decision

When this change migrates the evaluation fixtures, it shall add the new keys to every fixture while the version 1 schemas and the skill text are still unchanged, record the evaluation baselines on the migrated fixtures, and only then change the schemas and the skill text, so that the comparison after the change runs on the same inputs as the baseline.

# Reason

The migration only adds keys and no current schema forbids extra keys, so the migrated fixtures still validate under the old skills; recording the baseline on them leaves the skill text as the only difference between the baseline and the comparison, which is what the evaluations judge.[^critique]

# Options considered

| Option                                    | Gains                                                            | Costs                                                  |
| ----------------------------------------- | ---------------------------------------------------------------- | ------------------------------------------------------ |
| A. Migrate the fixtures first (chosen)    | The comparison measures only the skill change on the same inputs | The migration moves ahead of the schema work it serves |
| B. Compare across both changes            | Measures the whole before and after                              | A drop cannot be attributed                            |
| C. Baseline only after everything changed | One paid run fewer                                               | Nothing to compare against                             |

[^critique]: Viewer plan, round two, finding 8
