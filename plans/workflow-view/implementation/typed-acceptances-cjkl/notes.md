---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for typed acceptances
description: A settled decision that a person verified accepts failed or blocked criteria in an accepts key, which both checkers validate, the library marks, the attention list leaves out, and the pages and status show as accepted.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-27T13:55:53Z}
work: work/typed-acceptances-cjkl
worktree: ../xonovex-platform-feature-typed-acceptances-cjkl
branch: xonovex-platform/feature/typed-acceptances-cjkl
tasks:
  - id: code
    concern: schema, checkers, library, viewer and status
    summary: Added the accepts key to the decision schema with a shared criterion id definition, the same four cross-file rules to plan-bundle.py and the Go checker with five parity mutation cases, AcceptedBy on the progress of a criterion, the attention rule, the accepted marks on the work item, verdict and decision pages, and the accepted criteria in the text and JSON of status, with a new fixture bundle store-credit and goldens; done by a worker on the most capable model.
  - id: text
    concern: skill text
    summary: Described the accepts key in the decision template and the frontmatter reference of recording-handoff and in the records reference of settling-questions; done by a worker on a mid-tier model.
  - id: review
    concern: review
    summary: The supervisor read the diff, rewrapped one package comment, shortened the two reference additions and raised their word budgets in budgets.json after the workspace check reported them, and re-ran every gate.
decision_notes:
  - decision: decisions/acceptance-on-a-decision-rtgt
    location: packages/library/shared-workflow-go/pkg/progress/progress.go:110
    note: An acceptance holds only on a settled decision that is not deprecated and that a person verified, so superseding the decision withdraws it.
  - decision: decisions/stage-unchanged-44vw
    location: packages/tooling/cli/agent-cli-go/internal/workflow/status.go:78
    note: The accepted criteria are an added key that is left out when empty, so the stage and every output of a bundle without an acceptance stay the same.
  - decision: decisions/acceptance-on-a-decision-rtgt
    location: packages/tooling/cli/agent-cli-go/internal/workflow/snapshot/attention.go:57
    note: An accepted criterion leaves the attention list while its failed outcome stays on the progress and the pages.
checks:
  - command: nix develop --offline --command npx moon run shared-workflow-go:ci-check --force
    result: passed, 18 tasks
  - command: nix develop --offline --command npx moon run agent-cli-go:ci-check --force
    result: passed, 63 tasks
  - command: nix develop --offline --command npx moon run plugin-workflow:ci-check --force
    result: passed, 136 tasks
  - command: nix develop --offline --command npx moon run shared-workflow-go:ci-integration --force
    result: passed, 7 tasks, with the five new mutation cases
  - command: nix develop --offline --command npx moon run agent-cli-go:ci-integration --force
    result: passed, 2 tasks
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
  - criterion: c3
    result: met
  - criterion: c4
    result: met
  - criterion: c5
    result: met
  - criterion: c6
    result: not-met
---

# Summary

A decision now carries the criteria it accepts, and the viewer and status show them as accepted beside their failed result. Choices that no decision covered: an empty accepts list is no finding, because it accepts nothing; when two decisions accept one criterion the first in concept ID order is named; a missing work item is the schema's finding, as for answers.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                                                                                                                  | State   |
| --------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------- |
| `c1`      | class `Accepts` in the Python unit tests, `TestRelationsOfAcceptances` in the Go checker, and five mutation cases in the parity suite                                                                                                                     | met     |
| `c2`      | `TestAcceptedCriteria` covers failed and blocked accepted criteria, a passing or uncovered named criterion, deprecated, unsettled and agent-verified decisions and another work item, and asserts that the outcome, the stage and the proof stay the same | met     |
| `c3`      | `TestTheAttentionListLeavesOutAnAcceptedCriterion` and the page goldens accepted-work-item, accepted-verdict, accepting-decision and withdrawn-acceptance over the store-credit fixture                                                                   | met     |
| `c4`      | the goldens of order-refunds and shop are unchanged, and the new store-credit goldens show `accepted c2` and `"accepted": ["c2"]`                                                                                                                         | met     |
| `c5`      | the three reference and template edits name settling-questions as the only writer, the settled and verified decision, and the withdrawal by supersession                                                                                                  | met     |
| `c6`      | needs the decision that supersedes decisions/baselines-failure-kept-2bel; a worker saw the expected output on a temporary copy of the bundle with such a decision                                                                                         | not-met |

The self-check is not a validation.
