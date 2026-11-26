---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the version-control-neutral skills
description: The workflow skills name version-control operations instead of git commands, using-git serves each operation, every step has a fallback without version control, and a repository check keeps commands out of the skill text, in commits b2456e3c and dd473402.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T20:22:34Z}
work: work/vcs-neutral-skills-k3ir
worktree: ../xonovex-platform-feature-vcs-neutral-skills-k3ir
branch: xonovex-platform/feature/vcs-neutral-skills-k3ir
tasks:
  - id: operations
    concern: operations and fallbacks
    summary: Added the version-control reference of recording-handoff with eight operations and the fallback of each, made branch optional in the notes and commit message schemas, and replaced every git command in the workflow skills by the name of its operation.
  - id: using-git
    concern: the git method
    summary: Added the workflow-operations reference of using-git with a git command for each operation, the patch identifier included.
  - id: check
    concern: repository check
    summary: Added .moon/scripts/check-vcs-commands.sh and the task vcs-command-check of plugin-workflow, which reads SKILL.md, references, templates and schemas only.
  - id: evaluation
    concern: evaluation cases and runs
    summary: Added a case without version control to validating-work-item and to implementing-work-item, changed the commit expectation of preparing-delivery, and ran the trigger and output evaluations of the eight changed skills.
decision_notes:
  - decision: decisions/unserved-operations-rfr2
    location: packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/version-control.md:1
    note: The operations and their fallbacks live once in recording-handoff, so every step names an operation and none restates a fallback.
  - decision: decisions/soft-version-control-sqli
    location: .moon/scripts/check-vcs-commands.sh:20
    note: A command is a tool name followed by one of its subcommands, so the method value git and the skill name using-git pass the check.
checks:
  - command: npx moon run plugin-workflow:ci-check plugin-core:ci-check
    result: passed, 249 tasks, after the rebase onto 82f0d0b6
  - command: bash .moon/scripts/check-vcs-commands.sh on a copy of the workflow skills with one git command added to preparing-delivery
    result: exit 1, naming SKILL.md:80; exit 0 on the clean copy
  - command: agent-eval baseline compare of the sixteen final runs against plans/workflow-view/evaluations
    result: "see the evaluation table: drops beyond the tolerance of 0.1 with the skill in five output cases and in queries of six trigger runs"
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
  - criterion: c3
    result: not-met
  - criterion: c4
    result: met
  - criterion: c5
    result: not-met
  - criterion: c6
    result: not-met
---

# Summary

Every workflow step runs with git, with another version-control method or with none. The operator approved the evaluations with a cap of 24 US dollars and raised it to 28 for two runs again after the cases were fixed ('Approve, cap $28'); the tracked spend is 26.73 US dollars, an upper bound, as one resumed run may be counted twice. The usage limit voided twelve runs of the first batch, which ran again from the start. The descriptions of the skills did not change, so the trigger drops of one run in three are noise; the output drops with the skill are in cases the change did not touch, except the two new cases, which each fail one required expectation.

# Evaluation

| Run                                      | Result against the baseline                                                                                                                                                                                                                                                     |
| ---------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| trigger-recording-handoff-dfaf2eee       | no regression                                                                                                                                                                                                                                                                   |
| output-recording-handoff-cbcffe62        | case-new-decision-file 0.83 to 0.67 with the skill, the drift a control run showed for work/typed-roadmap-okbb                                                                                                                                                                  |
| trigger-validating-work-item-7bab5b31    | query-0013 and query-0014 1.00 to 0.67                                                                                                                                                                                                                                          |
| output-validating-work-item-037d8a3d     | case-judges-from-the-diff-before-the-notes 0.80 to 0.60 and case-a-rerun-replaces-the-verdict 0.33 to 0.00 with the skill; the new case 0.80 with the skill and 0.00 without, failing the expectation that c1 passes, as the model marks a check it cannot run again as blocked |
| trigger-implementing-work-item-1a24bf30  | query-0021 0.67 to 0.00                                                                                                                                                                                                                                                         |
| output-implementing-work-item-200bd728   | case-stops-on-a-dependency-without-a-verdict 0.50 to 0.25 with the skill; the new case 0.75 with the skill and 0.25 without, one run not saying that nothing was pushed                                                                                                         |
| trigger-preparing-delivery-e7a67105      | query-0013 0.33 to 0.00 and query-0017 1.00 to 0.67                                                                                                                                                                                                                             |
| output-preparing-delivery-de49a6d8       | case-a-comment-carries-a-marker 1.00 to 0.67 with the skill; the changed case equals its baseline of 0.67                                                                                                                                                                       |
| trigger-validating-work-package-21b9f334 | query-0012, query-0013 and query-0021 drop                                                                                                                                                                                                                                      |
| output-validating-work-package-95782c8f  | a drop without the skill only                                                                                                                                                                                                                                                   |
| trigger-researching-change-289658e6      | no regression                                                                                                                                                                                                                                                                   |
| output-researching-change-264c53fc       | case-correction-is-a-new-file 1.00 to 0.80 with the skill                                                                                                                                                                                                                       |
| trigger-illustrating-plan-1287b7ea       | query-0017 0.67 to 0.00                                                                                                                                                                                                                                                         |
| output-illustrating-plan-790ea2b0        | drops without the skill only; a run budget of 0.60 US dollars, as the default budget stopped one case                                                                                                                                                                           |
| trigger-using-git-ec87a1cb               | query-0001, query-0021 and query-0029 drop                                                                                                                                                                                                                                      |
| output-using-git-746dc9bc                | no regression; case-6 reached the turn limit in both arms and passed when resumed                                                                                                                                                                                               |

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                      | State   |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------- |
| `c1`      | The check exits 1 on a copy with one git command added and 0 on the skills; it globs SKILL.md, references, templates and schemas only                         | met     |
| `c2`      | The verdict schema and the hash steps of preparing-delivery and validating-work-package compare a hash only with one of the same method                       | met     |
| `c3`      | Drops beyond the tolerance with the skill in five output cases and in queries of six trigger runs                                                             | not-met |
| `c4`      | using-git/references/workflow-operations.md gives a git command for each of the eight operations, `git patch-id --stable` for the change hash                 | met     |
| `c5`      | The case without version control of validating-work-item scores 0.80 with the skill and fails one required expectation                                        | not-met |
| `c6`      | The manifests declare no dependency; the case without version control of implementing-work-item scores 0.75 with the skill and fails one required expectation | not-met |
