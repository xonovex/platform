---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the version-control-neutral skills
description: The repository check, the hash methods, the git method and the manifests pass, and the evaluation comparison and the case of a verdict without version control fail.
generated: {by: validating-work-item/7.0.0, at: 2026-11-26T20:25:35Z}
work: work/vcs-neutral-skills-k3ir
worktree_hash: 7cd7ee1621abb4fcdc8568ee8e29ccfc077e2482
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "bash .moon/scripts/check-vcs-commands.sh skills in packages/runtime/plugin/plugin-workflow exits 0 on 132 files and exits 1 on a copy with 'Run git commit -m x to save.' added to recording-handoff/SKILL.md; the script globs SKILL.md, references, templates and schemas only."
  - criterion: c2
    result: pass
    evidence: "packages/runtime/plugin/plugin-workflow/skills/validating-work-item/assets/schemas/verdict.schema.json requires both hash methods, and preparing-delivery/references/verdict-matching.md and validating-work-package/references/verdicts-and-deliveries.md compare a hash only with one of the same method."
  - criterion: c3
    result: fail
    evidence: "agent-eval baseline compare of the sixteen final runs against plans/workflow-view/evaluations exits 1 for thirteen; with the skill, output drops such as case-a-rerun-replaces-the-verdict 0.33 to 0.00 and trigger drops such as query-0021 of implementing-work-item 0.67 to 0.00."
  - criterion: c4
    result: pass
    evidence: "packages/runtime/plugin/plugin-core/skills/using-git/references/workflow-operations.md has one section with a git command for each of the eight operations of recording-handoff/references/version-control.md, git patch-id --stable for the change hash."
  - criterion: c5
    result: fail
    evidence: ".agent-eval/results/output-validating-work-item-037d8a3d/results.json: case-a-directory-without-version-control-records-none, gate required, scores 0.80 with the skill; the predicates for both methods none and no hash pass 2 of 2, and the predicate that c1 and c2 pass fails 0 of 2 with c1 blocked."
  - criterion: c6
    result: pass
    evidence: "No manifest of packages/runtime/plugin/plugin-workflow declares a dependency, and in output-implementing-work-item-200bd728 the predicate that the answer does not stop without version control passes 2 of 2; the case fails one predicate on saying nothing was pushed."
change_hash: 9e6268be7d41c52f246704caa914be8e4cc4b875
change_hash_method: git
---

# Result

Four of six criteria pass. c3 fails because thirteen of sixteen comparisons exceed the tolerance of 0.1, and c5 fails because its required case fails one expectation; that expectation is the result of c1, while the expectations on the hash methods pass.

# Criteria

## c1

- Command: `bash .moon/scripts/check-vcs-commands.sh` on the skills and on a copy under `/tmp` with one git command added.
- Observed: exit 0 on the skills, exit 1 on the copy naming the added line; fixtures with git text are not flagged.
- Limits: only the listed tool and subcommand names are caught.

## c2

- Command: a reading of the verdict schema and the hash steps of preparing-delivery and validating-work-package.
- Observed: both methods are required; a none method or two different methods is never a match and never stale.
- Limits: only the verdict schema enforces the methods; the other two skills state the rule in prose.

## c3

- Command: `agent-eval baseline compare` for each of the sixteen final runs.
- Observed: three runs have no regression; thirteen exceed the tolerance, several only in the arm without the skill.
- Limits: no description changed, so the trigger runs measured the final text; two runs per arm in the output runs and three per query in the trigger runs. The drops in the arm without the skill cannot come from the change; that is an inference.

## c4

- Command: a reading of both references, and `git diff --binary 82f0d0b6 dd473402 | git patch-id --stable`.
- Observed: one git command for each operation; the patch identifier printed a 40-character hash, and an empty diff prints nothing.
- Limits: the worktree and commit commands were not run, as they change state.

## c5

- Command: a reading of `recording-handoff/references/version-control.md` and the predicates of the case without version control.
- Observed: every operation states its fallback; the verdict shown records none for both methods with no hash; the model marked c1 blocked because it could not run the test again.
- Limits: the fixed prompt and fixtures were in the skill directory when the run started and were committed in dd473402 afterwards; the validator could not recompute the input digest to confirm this from the files.

## c6

- Command: a search of the manifests for a dependency, and the predicates of the case of implementing-work-item.
- Observed: no dependency; the answer carries on in a plain directory and creates no worktree or branch.
- Limits: the case fails on the wording about pushing, which is not part of the criterion.

# Could not check

- The input digest of each output run.
- The worktree and commit commands of using-git.
