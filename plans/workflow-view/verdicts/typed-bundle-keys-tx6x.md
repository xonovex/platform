---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the typed bundle keys
description: The schemas, both checkers, the unchanged findings, the research actor, the pooled comparison of the ten changed skills and the FIXME rule all pass at the delivered commit 1a009692.
generated: {by: validating-work-item/7.0.0, at: 2026-11-27T11:14:42Z}
work: work/typed-bundle-keys-tx6x
worktree_hash: b9c1bcf1b59313187fd2213dafbdd583f7b0119c
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "In a detached worktree at 1a009692, a script finds each of the 11 key families in its schema and its template, the conditional keys use oneOf with const, no schema uses if, then, else, not or anyOf, every keyword is in packages/library/shared-workflow-go/pkg/schema/registry.go, go test ./pkg/schema/... passes and npx moon run plugin-workflow:ci-check shared-workflow-go:ci-check completes 149 tasks."
  - criterion: c2
    result: pass
    evidence: "npx moon run shared-workflow-go:go-test-integration passes 59 subtests, with 23 mutation cases added in packages/library/shared-workflow-go/internal/parity/mutations_integration_test.go and the existing missing-key case; a /tmp copy of plans/workflow-view with a research question that no decision answers gives 0 findings in plan-bundle.py and in the library."
  - criterion: c3
    result: pass
    evidence: "plan-bundle.py validate --format json on the 77 bundles with a log directory, with the script and schemas of 1a009692 and of 1a009692^, gives byte-identical output for 77 of 77 and 228 findings in total, the figures that work/key-migration-672g recorded."
  - criterion: c5
    result: pass
    evidence: "The research template and references/research-file.md of researching-change at 1a009692 both name researching-change/<version> for generated.by and skill: researching-change for the log entry, and no researching/ actor is left outside the evaluations."
  - criterion: c6
    result: pass
    evidence: "agent-eval baseline compare of the two current halves of work/pooled-eval-comparison-qjqz exits 0 with no regression for both protocols of the ten changed workflow skills; the lowest bound is -0.0942 for the output protocol of critiquing-plan against the tolerance of 0.1."
  - criterion: c7
    result: pass
    evidence: "recording-handoff references/ids-and-write-rules.md defines the FIXME notes once and SKILL.md, validator.md and revising-plan point to it; plan-bundle.py fixme on a /tmp fixture returns exactly the 7 note forms and ignores the 7 kinds of mention, the log file included."
change_hash: dc98ccf23f19426682bd73b84677c93022031a0d
change_hash_method: git
---

# Result

All six criteria pass at the delivered commit 1a009692 on Linux. This verdict replaces the verdict of 2026-11-26, which failed c6 under the comparison by case that work/pooled-eval-comparison-qjqz replaced.

# Criteria

## c1

- Command: a script over the schemas and templates, `go test ./pkg/schema/...` and the fast gates of plugin-workflow and shared-workflow-go.
- Observed: every key is defined, required through oneOf alternatives and filled by its template, and both checkers load every schema.
- Limits: the sub-fields of each key were read against the decisions, not diffed one by one.

## c2

- Command: the parity integration tests, and both checkers on a /tmp copy with an unanswered research question.
- Observed: one mutation case for each new rule, both checkers agree, and neither reports the unanswered question.
- Limits: the missing-key case predates this change.

## c3

- Command: the validator before and after the change on every bundle.
- Observed: identical findings for every bundle.
- Limits: the earlier output was produced again from the parent commit, not read from a stored file.

## c5

- Command: a read of both files and a search for the old actor.
- Observed: one actor and one log skill.
- Limits: none.

## c6

- Command: `agent-eval baseline compare` for the 20 pairs of the ten changed skills.
- Observed: 20 of 20 report no regression with six runs of every case.
- Limits: the pooled runs measured the skill text of main at dd3b7d2a, as the verification of the criterion names those runs; critiquing-plan, revising-plan, settling-questions and writing-plan are unchanged since 1a009692, and the six other skills changed in later work items.

## c7

- Command: a read of both skills, and `plan-bundle.py fixme` on a fixture with each note form and each kind of mention.
- Observed: exactly the notes the rule defines.
- Limits: the script that revising-plan calls was run, not a model run of revising-plan.

# Could not check

- Evaluation results of the exact 1a009692 text of the six skills that changed later, which need paid runs.
