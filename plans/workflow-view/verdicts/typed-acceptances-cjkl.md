---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for typed acceptances
description: Both checkers validate the accepts key of a decision, the library marks accepted criteria, the attention list leaves them out, pages and status show them beside the failed result, and this bundle shows c2 of the evaluation baselines as accepted; all six criteria pass at the delivered commit b8d1cf76.
generated: {by: validating-work-item/7.0.0, at: 2026-11-27T14:10:59Z}
work: work/typed-acceptances-cjkl
worktree_hash: 30bc5785dcca75cc292ff8f0678a69fb5f394b7f
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "decision.schema.json lines 24 to 34 require work and criterion; the 8 tests of class Accepts in test_plan_bundle_cross_file.py and the cases of pkg/check/references_test.go lines 71 to 110 pass; go test -tags integration ./internal/parity/ -v passes the 5 acceptance mutation cases of mutations_integration_test.go lines 135 to 139."
  - criterion: c2
    result: pass
    evidence: "go test ./pkg/progress/ -v in shared-workflow-go passes TestAcceptedCriteria with 5 subtests, covering accepted failed and blocked criteria, passing or uncovered named criteria, and deprecated, unsettled, agent-verified and other-work decisions; the diff of b8d1cf76 leaves Stage() and proof.go unchanged."
  - criterion: c3
    result: pass
    evidence: "TestTheAttentionListLeavesOutAnAcceptedCriterion and TestAnAcceptedCriterionShowsAsAcceptedBesideItsFailedResult pass in agent-cli-go; accepted-work-item.golden line 74 shows fail, accepted and a link to the accepting decision, and the withdrawn-acceptance golden shows c3 blocked and not accepted."
  - criterion: c4
    result: pass
    evidence: 'go test ./internal/cmd -run Golden -v passes TestWorkflowStatusKeepsItsOutput for order-refunds, shop and store-credit in text and JSON; git show --stat b8d1cf76 adds only the store-credit goldens, which read ''accepted c2'' and "accepted": ["c2"].'
  - criterion: c5
    result: pass
    evidence: "recording-handoff/assets/templates/decision.md lines 24 and 64 and settling-questions/references/records.md line 29 name settling-questions as the writer, the settled decision the operator verified and the work item criterion it accepts; plugin-workflow:ci-check passes, 136 tasks."
  - criterion: c6
    result: pass
    evidence: 'agent-cli workflow status plans/workflow-view --skills packages/runtime/plugin/plugin-workflow/skills prints ''work/skill-eval-baselines-g2wf  ready  failing  1/2  Evaluation baselines of the changed skills  accepted c2'', the JSON has "accepted":["c2"], and workflow serve shows ''Nothing needs you now.'' on the overview and c2 as fail, accepted with a link to decisions/baselines-failure-accepted-l3bv on the work page.'
change_hash: 2e0c750e8f30df44e71bb7ea7bdc029864c58504
change_hash_method: git
---

# Result

All six criteria pass at the delivered commit b8d1cf76, with the bundle at 23da16c5, on Linux.

# Criteria

## c1

- Command: the Python and Go checker unit tests and the parity suite with the integration tag.
- Observed: the error texts agree between the checkers, for example "accepts names criteria but state is not settled".
- Limits: a missing work item is the schema's finding through x-concept, and the parity case shows that both checkers agree on it.

## c2

- Command: `go test ./pkg/progress/ -v`.
- Observed: `AcceptedBy` is set only for a failed or blocked criterion and a decision in force.
- Limits: that Stage() and the outcome are unchanged is read from the diff and the existing tests, not from outputs of the parent commit.

## c3

- Command: the Snapshot and page tests of agent-cli-go.
- Observed: the attention list holds only the unaccepted blocked criterion of the fixture.
- Limits: the goldens cover the work item, verdict and two decision pages, not every page that shows criteria.

## c4

- Command: the status golden tests.
- Observed: the old goldens are not in the change, and the new one adds the accepted criteria.
- Limits: no text output of the parent binary was compared.

## c5

- Command: a read of the template and the references against decisions/acceptance-on-a-decision-rtgt, and `plugin-workflow:ci-check`.
- Observed: the template says that only settling-questions writes the key; the records reference says when settling-questions writes it.
- Limits: the schema states only the structure of an entry, because the schemas of the repository carry no prose; the rule on the writer lives in the template.

## c6

- Command: `agent-cli workflow status` in text and JSON, and `agent-cli workflow serve` read with curl.
- Observed: c2 shows as accepted and the overview lists nothing that needs a person.
- Limits: the server has no raw Snapshot route, so the attention list was read from the overview page; the attention list of the bundle was empty, so the page alone does not isolate c2 beyond the unit test of c3.

# Could not check

- The output of the parent commit's binary on the golden fixtures.
- A raw Snapshot of the bundle.
