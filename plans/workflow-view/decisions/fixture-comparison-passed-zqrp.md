---
type: Workflow Decision
schema: workflow/decision/1
title: The comparison of validating-work-item passed, so nothing is accepted
description: Criterion c3 of work item fixture-hashes-43sa passed after more halves, and the acceptance of its failure is withdrawn.
generated: {by: settling-questions/7.0.0, at: 2026-11-27T17:54:26Z}
verified: {by: human:deorder, at: 2026-11-27T17:54:26Z}
state: settled
supersedes:
  - decisions/fixture-comparison-accepted-ymll
depends_on:
  - decisions/acceptance-on-a-decision-rtgt
sources:
  - id: verdict
    resource: xonovex-platform@d4ad1b69:plans/workflow-view/verdicts/fixture-hashes-43sa.md
    title: Verdict for the quoted fixture hashes
answers: []
---

# Decision

When the close-out of this change, `agent-cli workflow status` or the viewer reports work item fixture-hashes-43sa, they shall report criterion c3 by its verdict alone, with no acceptance of the operator.

# Reason

With five current halves the pooled comparison of validating-work-item passes with a lower bound of -0.0885 against -0.10, and the verdict records c3 as passed,[^verdict] so an acceptance of its failure would state what is not true.

# Options considered

| Option                  | Gains                        | Costs                                                              |
| ----------------------- | ---------------------------- | ------------------------------------------------------------------ |
| A. Withdraw it (chosen) | The record states only facts | One more decision file                                             |
| B. Keep the acceptance  | No new file                  | A settled decision says c3 failed while its verdict says it passed |

[^verdict]: Verdict for the quoted fixture hashes, criterion c3
