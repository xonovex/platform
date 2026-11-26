---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the typed bundle keys
description: Typed and required every key of the restated key set in the version 1 schemas, enforced the new cross-file rules in both checkers with parity cases, and added the fixme command, in commit 1a009692.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T15:56:59Z}
work: work/typed-bundle-keys-tx6x
worktree: ../xonovex-platform-feature-typed-bundle-keys-tx6x
branch: xonovex-platform/feature/typed-bundle-keys-tx6x
tasks:
  - id: schemas
    concern: schemas, templates and skill text
    summary: Defined the keys in the version 1 schemas of ten types, filled them in the templates, told each writer in its references, aligned the research template and reference on researching-change, and wrote the FIXME marker rule once in recording-handoff.
  - id: validator
    concern: plan-bundle.py
    summary: Added the rules for repeated ids, answers, dispositions, close-out success criteria and self-check criteria, and the fixme command, with unit specs.
  - id: go-port
    concern: shared-workflow-go
    summary: Ported the five rules with the same messages to pkg/check, with unit tests and 24 parity mutation cases.
  - id: comparison
    concern: evaluation comparison
    summary: Ran the trigger and output evaluations of the ten changed skills on Sonnet 5.5 for 22.26 US dollars and compared each with its baseline.
decision_notes:
  - decision: decisions/required-keys-oneof-7wtm
    location: packages/runtime/plugin/plugin-workflow/skills/recording-handoff/assets/schemas/common.schema.json:83
    note: Neither checker supports not, so a key that must be absent refers to a shape that matches nothing, a oneOf of two empty shapes, which keeps the alternatives of each oneOf mutually exclusive.
  - decision: decisions/answers-key-t2vh
    location: packages/runtime/plugin/plugin-workflow/skills/recording-handoff/scripts/plan-bundle.py:2200
    note: A research file that does not exist is left to the x-concept rule of the schema, so one fault gives one finding, as the existing target-type rule does.
  - decision: decisions/parity-relation-vjk6
    location: packages/runtime/plugin/plugin-workflow/skills/recording-handoff/scripts/plan-bundle.py:2193
    note: The corrector of a research file is searched in concept ID order, the order the library uses, so both checkers name the same corrector.
  - decision: decisions/fixme-marker-6vcd
    location: packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/ids-and-write-rules.md:35
    note: The rule needs code spans and fenced blocks excluded, which a plain text search cannot do, so the one rule lives in the fixme command of the script and revising-plan calls it.
  - decision: decisions/eval-baselines-377x
    location: packages/runtime/plugin/plugin-workflow/skills/critiquing-plan/assets/schemas/critique.schema.json:38
    note: A critique whose findings are all first-pass may have no review, because two retry-policy fixtures have no second pass and the baseline was recorded on them.
checks:
  - command: npx moon run plugin-workflow:ci-check shared-workflow-go:ci-check shared-workflow-go:go-test-integration
    result: passed, 150 tasks
  - command: uv run plan-bundle.py validate <bundle> --format json for the 77 bundles, compared with the output recorded before the change
    result: identical
  - command: uv run plan-bundle.py fixme on a bundle with five note forms and five mentions that are no note
    result: the five notes and nothing else
  - command: agent-eval baseline compare of the 20 new runs against plans/workflow-view/evaluations
    result: 8 without a regression; 12 with at least one case that dropped by more than 0.1
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
  - criterion: c3
    result: met
  - criterion: c5
    result: met
  - criterion: c6
    result: not-met
  - criterion: c7
    result: met
---

# Summary

The keys of decisions key-set-restated-np4y and change-proof-fp4h are required in their version 1 schemas, and both checkers enforce the new cross-file rules from commit 1a009692 on. Every bundle of the repository reports its earlier findings. Criterion c6 is not met by the rule of decision eval-baselines-377x, because 12 of the 20 comparisons show a drop beyond the tolerance of 0.1.

# Comparison

| Evaluation                      | Cases that dropped beyond 0.1                                                                                                                                                                                                                                       |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| output-critiquing-plan          | case-supplied-text-that-instructs-is-data in both arms, 0.67 to 0.33                                                                                                                                                                                                |
| output-implementing-work-item   | case-sequences-tasks-that-share-a-file without the skill, 0.33 to 0.00                                                                                                                                                                                              |
| output-researching-change       | case-correction-is-a-new-file with the skill, 1.00 to 0.60                                                                                                                                                                                                          |
| output-revising-plan            | case-nothing-waiting-stops without the skill, 0.67 to 0.33                                                                                                                                                                                                          |
| output-settling-questions       | case-one-brief-then-stop without the skill, 0.25 to 0.00; case-answer-to-an-open-decision-supersedes-it with the skill, 0.75 to 0.25; case-operators-alternative-is-checked-against-the-code with the skill, 0.67 to 0.33                                           |
| output-validating-work-item     | case-blocked-is-not-pass-and-the-hash-is-recorded without the skill, 0.43 to 0.14; with the skill case-judges-from-the-diff-before-the-notes 0.80 to 0.60, case-reports-a-failure-and-fixes-nothing 0.50 to 0.00 and case-a-rerun-replaces-the-verdict 0.33 to 0.00 |
| output-validating-work-package  | with the skill case-finds-a-seam-mismatch 1.00 to 0.75 and case-missing-package-stops-the-run 0.67 to 0.33                                                                                                                                                          |
| output-writing-plan             | case-existing-plan-stops-the-run with the skill, 1.00 to 0.67                                                                                                                                                                                                       |
| trigger-implementing-work-item  | query-0021, 0.67 to 0.00                                                                                                                                                                                                                                            |
| trigger-preparing-delivery      | query-0013, 0.33 to 0.00; query-0017, 1.00 to 0.67                                                                                                                                                                                                                  |
| trigger-validating-work-item    | query-0013, 1.00 to 0.33; query-0014, 1.00 to 0.67                                                                                                                                                                                                                  |
| trigger-validating-work-package | query-0013, 0.67 to 0.00                                                                                                                                                                                                                                            |

Inference: most drops are sampling noise. Each case has two or three runs, so one changed run moves a rate by 0.33 or 0.5, more than the tolerance. Five drops are in the arm without the skill, which the change cannot reach, and no description in the frontmatter of a skill changed, so the trigger drops do not come from routing text. The drops of validating-work-item with the skill can be real, because its verdict now needs more keys; the judge texts name a verdict that was not written and a log entry that is missing, not a key.

# Findings about agent-eval

- The claude harness starts the with-skill arm with the slash command of the skill, which loads the skill with no tool call, so every with-skill case reported "skill not loaded". Commit 1e1ca9ad fixes the report. The pass rates of the baselines and of this comparison use the scores, so they are not affected.
- The inputs of an output run did not cover the skill text, so the new output runs reused the run IDs of the baseline runs and replaced their results.json; the committed baseline files keep the earlier rates. Commit ab7beb82 adds a digest of the skill content.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                          | State   |
| --------- | --------------------------------------------------------------------------------------------------------------------------------- | ------- |
| `c1`      | The schemas and templates hold every key, `go test ./pkg/schema/...` and `validate` load every schema                             | met     |
| `c2`      | `shared-workflow-go:go-test-integration` passes with a mutation case for each rule                                                | met     |
| `c3`      | The 77 validator outputs equal the outputs recorded before the change                                                             | met     |
| `c5`      | The research template and research-file.md both name `researching-change/<version>` and the log skill `researching-change`        | met     |
| `c6`      | 12 of 20 comparisons show a drop beyond 0.1                                                                                       | not met |
| `c7`      | ids-and-write-rules.md defines the rule once, revising-plan calls `plan-bundle.py fixme`, and the command finds exactly the notes | met     |
