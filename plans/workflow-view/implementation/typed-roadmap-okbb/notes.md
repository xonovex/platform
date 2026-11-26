---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the typed roadmap
description: Typed the roadmap of a family, checked it in both checkers with parity cases, made starting a change in a family add it to the roadmap and keep the existing entries, and ran the recording-handoff evaluations with a control run, in commits b86360e2 and 53d05a0a.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T17:09:04Z}
work: work/typed-roadmap-okbb
worktree: ../xonovex-platform-feature-typed-roadmap-okbb
branch: xonovex-platform/feature/typed-roadmap-okbb
tasks:
  - id: contract
    concern: schema, template, skill text and validator
    summary: Added the roadmap schema and template to recording-handoff, the family rules to plan-bundle.py with 25 unit specs, the roadmap step to Start a change, the typed roadmap to layout.md and validator.md, the fixture family transit-fares and one evaluation case.
  - id: go-port
    concern: shared-workflow-go and agent-cli
    summary: Ported the family rules to pkg/check, returned the roadmap findings from open.Family as FamilyResult, printed them in agent-cli workflow status, and added 13 family mutation cases to the parity suite.
  - id: evaluation
    concern: evaluation runs
    summary: Ran the trigger and output evaluations of recording-handoff on Sonnet 5.5; after the runs, rewrote the expectations of the new case for a read-only run, added the rule that keeps the existing roadmap entries, widened one expectation that rejected index and log on the family directory, and ran the output evaluation at commit f422ef3d as a control, for 7.59 US dollars in five runs.
decision_notes:
  - decision: decisions/typed-roadmap-765n
    location: packages/runtime/plugin/plugin-workflow/skills/recording-handoff/scripts/plan-bundle.py:3011
    note: The roadmap is read as a one-file document through the conformance and schema layers, never through the cross-file rules, because its depends_on holds bundle names, not concept IDs.
  - decision: decisions/parity-relation-vjk6
    location: packages/library/shared-workflow-go/pkg/check/cycles.go:14
    note: The work item and roadmap cycle rules share one cycle search, as plan-bundle.py does with dependency_cycles, so both checkers name a cycle the same way.
  - decision: decisions/typed-roadmap-765n
    location: packages/library/shared-workflow-go/pkg/open/open.go:61
    note: One call returns the roadmap findings with the member results, so a family is read once.
checks:
  - command: npx moon run plugin-workflow:ci-check shared-workflow-go:ci-check shared-workflow-go:go-test-integration agent-cli-go:ci-check
    result: passed, 179 tasks
  - command: npx moon run agent-cli-go:ci-integration
    result: passed, 2 tasks
  - command: uv run plan-bundle.py validate on the fixture family transit-fares
    result: 0 findings
  - command: uv run plan-bundle.py validate --format json on the 77 bundles of the repository, compared with main before the change
    result: identical
  - command: agent-eval baseline compare of trigger-recording-handoff-9217eb6e
    result: no regression
  - command: agent-eval baseline compare of output-recording-handoff-38a40e4d, the run of the final text
    result: case-new-decision-file 0.83 to 0.67 with the skill and 0.33 to 0.00 without it; the new family case scores 1.00 with the skill
  - command: agent-eval baseline compare of output-recording-handoff-3aa7c004, the control run at commit f422ef3d before the change
    result: case-new-decision-file 0.83 to 0.33 with the skill
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
  - criterion: c3
    result: met
  - criterion: c4
    result: not-met
  - criterion: c5
    result: met
---

# Summary

The roadmap of a family is a typed document of the contract, both checkers report the same five family rules and its schema findings, and starting a change in a family adds the change to the roadmap and keeps the entries that exist. Criterion c4 is not met: case-new-decision-file drops beyond the tolerance, and it drops as far in a control run made before the change.

# Evaluation

| Run                               | Text                                       | case-new-decision-file with / without the skill | Family case with / without the skill |
| --------------------------------- | ------------------------------------------ | ----------------------------------------------- | ------------------------------------ |
| Baseline                          | before typed-bundle-keys                   | 0.83 / 0.33                                     | none                                 |
| output-recording-handoff-f5d73d48 | b86360e2, first expectations               | 0.67 / 0.17                                     | 0.33 / 0.17                          |
| output-recording-handoff-46fd9de7 | b86360e2, expectations for a read-only run | 0.50 / 0.17                                     | 0.83 / 0.67                          |
| output-recording-handoff-0b28062b | the rule that keeps the entries            | 0.00 / 0.33                                     | 0.83 / 0.83                          |
| output-recording-handoff-3aa7c004 | control at f422ef3d, before the change     | 0.33 / 0.33                                     | none                                 |
| output-recording-handoff-38a40e4d | 53d05a0a, final                            | 0.67 / 0.00                                     | 1.00 / 0.67                          |

The model of a run has only the Read tool, so the expectations of the new case ask the answer to state or show its writes, as the existing cases do. The first run failed every write expectation because they required real writes. The third run failed one expectation that rejected index and log on the family directory, which the skill allows; commit 53d05a0a widens it.

Inference: the drop of case-new-decision-file is drift of the model or of the judge, not an effect of the change, because the control run on the text before the change drops as far, and its failed expectations name a placeholder suffix and a log entry that a read-only run cannot write.

# Self-check against the criteria

| Criterion | Evidence                                                                                         | State   |
| --------- | ------------------------------------------------------------------------------------------------ | ------- |
| `c1`      | `shared-workflow-go:go-test-integration` passes with 13 family mutation cases, one for each rule | met     |
| `c2`      | The new case with the skill passes every expectation in output-recording-handoff-38a40e4d        | met     |
| `c3`      | references/layout.md:30 and :46 name the Workflow Roadmap type and its owner                     | met     |
| `c4`      | case-new-decision-file dropped by more than 0.1, as far as in the control run                    | not met |
| `c5`      | `plan-bundle.py validate` on the fixture family reports 0 findings                               | met     |
