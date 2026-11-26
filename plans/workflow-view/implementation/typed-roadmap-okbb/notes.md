---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the typed roadmap
description: Typed the roadmap of a family, checked it in both checkers with parity cases, made starting a change in a family add it to the roadmap, and ran the recording-handoff evaluations, in commit b86360e2.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T16:28:52Z}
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
    summary: Ran the trigger and output evaluations of recording-handoff on Sonnet 5.5, rewrote the expectations of the new case after the first run, and reran the output evaluation, for 3.38 US dollars.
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
  - command: agent-eval baseline compare of trigger-recording-handoff-9217eb6e and output-recording-handoff-46fd9de7
    result: trigger without a regression; output with case-new-decision-file 0.83 to 0.50 with the skill and 0.33 to 0.17 without it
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

The roadmap of a family is a typed document of the contract, both checkers report the same five family rules and its schema findings, and starting a change in a family adds the change to the roadmap. Criterion c4 is not met, because case-new-decision-file dropped beyond the tolerance in both arms.

# Evaluation

The first output run failed every write expectation of the new case in both arms: the model of a run has only the Read tool, and the expectations required real writes and a script run. The existing cases ask the answer to state or show its writes, so the new case now does the same, and the second output run measured it.

| Case                                         | With the skill                                                                      | Without it                                                                 |
| -------------------------------------------- | ----------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| case-a-new-change-joins-the-family-roadmap   | 0.83: every expectation passes but the statement that the existing entries are kept | 0.67: no statement that the entries are kept, and no run of plan-bundle.py |
| case-new-decision-file, against the baseline | 0.83 to 0.50                                                                        | 0.33 to 0.17                                                               |

Inference: the drop of case-new-decision-file is not caused by the change. Its failed expectations name a placeholder suffix and a log entry that a read-only run cannot write, the change did not touch the decision text of the skill, and the arm without the skill dropped too.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                 | State   |
| --------- | ------------------------------------------------------------------------------------------------------------------------ | ------- |
| `c1`      | `shared-workflow-go:go-test-integration` passes with 13 family mutation cases, one for each rule                         | met     |
| `c2`      | The new case with the skill passes the bundle path, the log entry, the roadmap entry and the script steps in 2 of 2 runs | met     |
| `c3`      | references/layout.md:30 and :46 name the Workflow Roadmap type and its owner                                             | met     |
| `c4`      | case-new-decision-file dropped by more than 0.1 in both arms                                                             | not met |
| `c5`      | `plan-bundle.py validate` on the fixture family reports 0 findings                                                       | met     |
