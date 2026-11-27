---
type: Workflow Log Entry
schema: workflow/log-entry/1
title: Fold the register decisions into the plan
description: Added the twelfth and thirteenth success criteria and two work rows for typed acceptances and the fixture hashes, restated the first criterion, and linked the three new decisions in the plan.
generated: {by: revising-plan/7.0.0, at: 2026-11-27T13:31:00Z}
skill: revising-plan
action: Update
authorization: "The operator, human:deorder, answered the register questions in this session ('Okay do as recommended', 'A: key on a decision', 'A: intent + fix 6 hashes') and set the goal to finish the plan."
touched:
  - plan
  - work/typed-acceptances-cjkl
  - work/fixture-hashes-43sa
dispositions:
  - source: decisions/all-follow-ups-here-jeil
    item: "This change also delivers the typed record of an operator's acceptance and the recorded intent of evaluation fixtures without generated files before it is closed."
    disposition: applied
    rationale: "The plan gains two scope lines, two success criteria and two work rows, and links the decision in place of the deprecated decisions/follow-up-scope-lkvj."
    touched:
      - plan
      - work/typed-acceptances-cjkl
      - work/fixture-hashes-43sa
  - source: decisions/acceptance-on-a-decision-rtgt
    item: "A settled decision lists the work item criteria it accepts as failed or blocked in an accepts key, and status and the viewer show those criteria as accepted instead of needing a person."
    disposition: applied
    rationale: "Success criterion s12 and work/typed-acceptances-cjkl state it, and the out-of-scope line on status names the accepted criteria as the one addition, which keeps decisions/stage-unchanged-44vw true for bundles without an acceptance."
    touched:
      - plan
      - work/typed-acceptances-cjkl
  - source: decisions/fixtures-without-generated-files-svb6
    item: "The evaluation fixtures leave index.md and log.md out on purpose, the six fixture verdicts with an integer worktree hash quote it, and the output baselines of the two skills they belong to are recorded again."
    disposition: applied
    rationale: "Success criterion s13 and work/fixture-hashes-43sa state it, and s1 no longer counts the integer-hash findings among the earlier findings a fixture keeps."
    touched:
      - plan
      - work/fixture-hashes-43sa
---

Processed three settled decisions; the plan has two new success criteria, a restated first criterion and two new work rows, and returns to draft until the operator confirms it.

| Item                                                                                                                                                                                                                                                                  | Disposition | Rationale                                                                                                                                                                                                                               |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `decisions/all-follow-ups-here-jeil`: "This change also delivers the typed record of an operator's acceptance and the recorded intent of evaluation fixtures without generated files before it is closed."                                                            | Applied     | The plan gains two scope lines, two success criteria and two work rows, and links the decision in place of the deprecated decisions/follow-up-scope-lkvj.                                                                               |
| `decisions/acceptance-on-a-decision-rtgt`: "A settled decision lists the work item criteria it accepts as failed or blocked in an accepts key, and status and the viewer show those criteria as accepted instead of needing a person."                                | Applied     | Success criterion s12 and work/typed-acceptances-cjkl state it, and the out-of-scope line on status names the accepted criteria as the one addition, which keeps decisions/stage-unchanged-44vw true for bundles without an acceptance. |
| `decisions/fixtures-without-generated-files-svb6`: "The evaluation fixtures leave index.md and log.md out on purpose, the six fixture verdicts with an integer worktree hash quote it, and the output baselines of the two skills they belong to are recorded again." | Applied     | Success criterion s13 and work/fixture-hashes-43sa state it, and s1 no longer counts the integer-hash findings among the earlier findings a fixture keeps.                                                                              |
