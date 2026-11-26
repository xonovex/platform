---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the typed bundle keys
description: The schemas, both checkers, the unchanged findings, the research actor and the FIXME rule pass, and the evaluation comparison fails with 12 of 20 comparisons beyond the tolerance.
generated: {by: validating-work-item/7.0.0, at: 2026-11-26T16:02:00Z}
work: work/typed-bundle-keys-tx6x
worktree_hash: 07cabe554ca20f59bad842358816e507c9b8d137
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "git diff ab7beb82 1a009692 on the schemas and templates of the workflow skills, read against decisions key-set-restated-np4y, change-proof-fp4h and required-keys-oneof-7wtm; a walk over every schema keyword finds none outside SCHEMA_KEYWORDS of plan-bundle.py, which equals the keyword map of shared-workflow-go pkg/schema/registry.go:51."
  - criterion: c2
    result: pass
    evidence: "npx moon run shared-workflow-go:go-test-integration exits 0; TestTheLibraryAgreesWithTheValidatorOnBrokenBundles holds a passing mutation case for each new rule, and a research question that no decision answers gives no finding in either checker."
  - criterion: c3
    result: pass
    evidence: "plan-bundle.py validate --format json on the 77 bundles of the repository, with the script and schemas of commit 574ad0db and of the current tree: the 231 output, exit code and error files are byte-identical."
  - criterion: c5
    result: pass
    evidence: "packages/runtime/plugin/plugin-workflow/skills/researching-change/assets/templates/research.md:11 and references/research-file.md:34 and :64 name researching-change/<version> and the log skill researching-change; no bare researching actor remains in the skills."
  - criterion: c6
    result: fail
    evidence: "agent-eval baseline compare of the 20 runs of the ten changed skills against plans/workflow-view/evaluations/<protocol>-<skill>.json: 8 exit 0 and 12 exit 1, for example output-validating-work-item case-reports-a-failure-and-fixes-nothing with the skill 0.50 to 0.00."
  - criterion: c7
    result: pass
    evidence: "packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/ids-and-write-rules.md:35 holds the one definition and revising-plan/references/inputs.md calls plan-bundle.py fixme; on a fixture with eight note forms and ten mentions that are no note, the command lists exactly the eight notes."
change_hash: dc98ccf23f19426682bd73b84677c93022031a0d
change_hash_method: git
---

# Result

Five of six criteria pass; c6 fails, because 12 of the 20 evaluation comparisons show a case that dropped by more than the tolerance of 0.1.

# Criteria

## c1

- Command: `git diff ab7beb82 1a009692 -- 'packages/runtime/plugin/plugin-workflow/skills/*/assets/schemas' 'packages/runtime/plugin/plugin-workflow/skills/*/assets/templates'`, `go test -count=1 ./pkg/schema/...` and a walk over every keyword of the schemas.
- Observed: every key of the restated set and the change hash keys are in the version 1 schema of their type and in its template; a key that applies in some cases only is a `oneOf` on a `const` of the same document; the set of unsupported keywords is empty.
- Limits: the Go schema tests use inline schemas, so the load of the real schemas by the library is shown only through the parity run of c2; the templates hold placeholders and were read, not validated.

## c2

- Command: `npx moon run shared-workflow-go:go-test-integration`, and both checkers on a copy of one bundle with an unanswered research question, through a test overlay outside the repository.
- Observed: exit 0; the parity suite compared 75 bundles and passed 55 mutation cases, 23 of them for the new rules; neither checker reports the unanswered question.
- Limits: the parity relation requires the findings of the library to be a subset of the findings of the validator, not equal; the unanswered question was checked on one fixture.

## c3

- Command: `plan-bundle.py validate <bundle> --format json` for each bundle in a worktree of commit 574ad0db and in the current tree, then `diff -r`.
- Observed: no difference; 37 bundles exit 0 and 40 exit 1 in both trees, with 228 findings in each.
- Limits: the earlier output was rebuilt from commit 574ad0db; the check covers the validator, not the library.

## c5

- Command: `rg` for a bare `researching` actor over the skills, and a read of the research template and reference.
- Observed: the template and the reference name `researching-change/<version>`; the reference names the log skill `researching-change`; nothing names the old actor.
- Limits: the template names no log skill, so the two files agree only where both speak.

## c6

- Command: `agent-eval baseline compare .agent-eval/results/<run>/results.json --file plans/workflow-view/evaluations/<protocol>-<skill>.json` for each of the 20 runs.
- Observed: no regression for the trigger and output runs of recording-handoff, the trigger runs of critiquing-plan, researching-change, revising-plan, settling-questions and writing-plan, and the output run of preparing-delivery; a regression in the output runs of critiquing-plan, implementing-work-item, researching-change, revising-plan, settling-questions, validating-work-item, validating-work-package and writing-plan, and in the trigger runs of implementing-work-item, preparing-delivery, validating-work-item and validating-work-package.
- Limits: the validator started no model run, so it could not tell a real drop from sampling noise; it did not confirm that the runs measured the skill text of this tree.

## c7

- Command: `plan-bundle.py fixme` and `--format json` on a fixture bundle under `/tmp`.
- Observed: the command lists the comment, multi-line comment, spaced comment, line, indented line and three list-marker forms, and none of the mentions in a sentence, struck text, inline code, a fence, the frontmatter or a log file.
- Limits: an unclosed comment, a nested fence and a file with CRLF line ends were not tested; no revising-plan session ran.

# Could not check

- Whether the drops of c6 are real or sampling noise, which needs repeated runs.
- That the c6 runs measured the skill text of this tree: the inputs digest covered the skill text only from commit ab7beb82 on.
- The load of the real schemas through the Go schema tests alone.
