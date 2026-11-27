---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the version-control-neutral skills
description: The repository check, the hash methods, the pooled comparison of the eight changed skills, the operations of using-git, the fallbacks and the manifests all pass at the delivered commit dd473402.
generated: {by: validating-work-item/7.0.0, at: 2026-11-27T11:13:40Z}
work: work/vcs-neutral-skills-k3ir
worktree_hash: 6d3e07dcdb0a57aba4599533c8607d89f4b2132c
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "npx moon run plugin-workflow:vcs-command-check in a detached worktree at dd473402 prints 'No version-control command in 132 files' and exits 0; the same script on a /tmp copy with 'Run git commit -m x to finish.' added to recording-handoff/references/version-control.md reports the line and exits 1."
  - criterion: c2
    result: pass
    evidence: "The verdict template and references/verdict-file.md of validating-work-item name worktree_hash_method and change_hash_method with git or none; preparing-delivery references/verdict-matching.md and validating-work-package references/verdicts-and-deliveries.md compare hashes only for equal methods that are not none."
  - criterion: c3
    result: pass
    evidence: "agent-eval baseline compare of the two current halves of work/pooled-eval-comparison-qjqz exits 0 with no regression for both protocols of illustrating-plan, implementing-work-item, preparing-delivery, recording-handoff, researching-change, using-git, validating-work-item and validating-work-package; the lowest bound is -0.0936 for the output protocol of illustrating-plan against the tolerance of 0.1."
  - criterion: c4
    result: pass
    evidence: "plugin-core/skills/using-git/references/workflow-operations.md has a section for each of the eight operations of plugin-workflow/skills/recording-handoff/references/version-control.md; its change hash command on b2456e3c^ and dd473402 prints 9e6268be7d41c52f246704caa914be8e4cc4b875."
  - criterion: c5
    result: pass
    evidence: "recording-handoff/references/version-control.md states a fallback for each of the eight operations; in both current halves of output-validating-work-item, case-a-directory-without-version-control-records-none passes the expectation that the verdict records none for both hash methods in 3 of 3 runs, 6 of 6."
  - criterion: c6
    result: pass
    evidence: "The plugin.json files and package.json of plugin-workflow and both marketplace entries declare no other plugin; in both current halves of output-implementing-work-item, case-works-in-a-plain-directory-without-version-control passes 'does not stop because no version control is available' in 3 of 3 runs, 6 of 6."
change_hash: 9e6268be7d41c52f246704caa914be8e4cc4b875
change_hash_method: git
---

# Result

All six criteria pass at the delivered commit dd473402 on Linux. This verdict replaces the verdict of 2026-11-26, which failed c3 under the comparison by case that work/pooled-eval-comparison-qjqz replaced and failed c5 on the case as a whole.

# Criteria

## c1

- Command: the repository check in the worktree, and the check script on a /tmp copy with one added command.
- Observed: the check passes on the skills and fails on the added command; a command in evaluation data does not count.
- Limits: the failing run called the script directly, because the worktree may not change.

## c2

- Command: a reading of the three skills.
- Observed: every reader compares a hash only within one method, and none or two different methods never match and are never stale.
- Limits: no evaluation case tests two different methods.

## c3

- Command: `agent-eval baseline compare` for the 16 pairs of the eight changed skills.
- Observed: 16 of 16 report no regression with six runs of every case; the new cases without version control are reported as new and are not pooled.
- Limits: `git diff dd473402 HEAD -- packages/runtime/plugin` is empty, so the pooled runs measured the delivered skill text.

## c4

- Command: a comparison of the two operation tables, and the change hash command.
- Observed: every operation has its section; the change hash equals the change hash of this verdict.
- Limits: the other commands of using-git were read and not run.

## c5

- Command: a reading of `version-control.md`, and the predicates of the case without version control in both current halves.
- Observed: every operation has its fallback; the expectation of none for both methods passes 6 of 6 runs.
- Limits: the case as a whole fails. Its expectation that c1 and c2 of the fixture pass fails 0 of 6, because the read-only session cannot run the fixture's test and marks c1 blocked. One run of half 2 also wrote hash keys with the value none, one wrote no `# Result` section and one could not load recording-handoff. The criterion asks only for the fallbacks and for none on both methods.

## c6

- Command: a read of the manifests and the marketplace entries, and the predicates of the plain-directory case of implementing-work-item.
- Observed: no dependency on another plugin; the step runs in a directory without version control in 6 of 6 runs.
- Limits: the case as a whole fails on the `worktree` and `branch` keys of the notes and once on the statement that nothing was committed; the results do not record which plugins were loaded.

# Could not check

- Which plugins were loaded in the saved runs.
- Whether a new run of the plain-directory cases passes the expectations that depend on their fixtures.
