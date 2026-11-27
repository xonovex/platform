---
type: Workflow Decision
schema: workflow/decision/1
title: Fixtures leave the generated files out on purpose, and their hashes are text
description: The evaluation fixtures of the workflow skills leave index.md and log.md out on purpose, the six fixture verdicts with an integer worktree hash quote it, and the output baselines of the two skills they belong to are recorded again.
generated: {by: settling-questions/7.0.0, at: 2026-11-27T13:29:11Z}
verified: {by: human:deorder, at: 2026-11-27T13:29:11Z}
state: settled
depends_on:
  - decisions/all-follow-ups-here-jeil
sources:
  - id: digest
    resource: xonovex-platform@e92ac56d:packages/tooling/cli/agent-eval-go/internal/protocol/output/output.go
    title: Inputs of an output evaluation plan
  - id: catalog
    resource: xonovex-platform@e92ac56d:packages/tooling/cli/agent-eval-go/internal/catalog/catalog.go
    title: Digest of a skill directory
  - id: verdict
    resource: xonovex-platform@e92ac56d:packages/runtime/plugin/plugin-workflow/skills/preparing-delivery/evals/files/a-comment-carries-a-marker/plans/shop-retry/verdicts/retry-from-settings-7k2f.md
    title: A fixture verdict with an integer worktree hash
answers: []
---

# Decision

When a bundle under the `evals/files` directory of a workflow skill has no `index.md` or `log.md`, both checkers shall keep reporting the missing generated files and that finding shall count as intended, while every fixture verdict shall hold its `worktree_hash` as quoted text; the six verdicts of preparing-delivery and validating-work-item that hold it as an integer shall be quoted, and the output baselines of those two skills shall be recorded again within a spend cap the operator approves before the run.

# Reason

No evaluation case reads the generated files of a fixture, so leaving them out changes no result; the six integer hashes are an accident in a key the skills under test read and compare,[^verdict] and the output plan of a skill includes a digest of its whole directory,[^digest][^catalog] so the fix voids exactly the output baselines of the two skills that own those fixtures and leaves the trigger baselines and the four other output baselines in force.

# Options considered

| Option                                                 | Gains                                                           | Costs                                                     |
| ------------------------------------------------------ | --------------------------------------------------------------- | --------------------------------------------------------- |
| A. Record the intent and quote the six hashes (chosen) | No accidental defect remains; four of six output baselines stay | Paid output baselines for two skills                      |
| B. Record the intent and keep the six hashes           | No paid run                                                     | A known defect stays in inputs the skills under test read |
| C. Generate the files and quote the six hashes         | Every fixture is valid with no exception                        | Paid output baselines for six skills                      |

[^digest]: Inputs of an output evaluation plan, line 87

[^catalog]: Digest of a skill directory, line 158

[^verdict]: A fixture verdict with an integer worktree hash, line 8
