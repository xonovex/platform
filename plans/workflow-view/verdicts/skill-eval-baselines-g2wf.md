---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the evaluation baselines
description: The baselines exist for all 13 skills and both protocols and compare clean, and the cost criterion fails because spend went beyond the caps.
generated: {by: validating-work-item/7.0.0, at: 2026-11-26T12:01:19Z}
work: work/skill-eval-baselines-g2wf
worktree_hash: d4d0d1a69ae6300170d3985e5e73ae4c72c6c004
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "agent-eval baseline compare of each complete run against plans/workflow-view/evaluations/<protocol>-<skill>.json: no regression for all 26 baselines; git log d97e87d9..HEAD on the workflow skills and using-git is empty."
  - criterion: c2
    result: fail
    evidence: "The authorization of plans/workflow-view/log/2026-11-26-implementing-work-item-fgdu.md:9 records an approval for each paid step, but per-case costs in .agent-eval/results exceed the caps of the evaluation tasks in .moon/tasks/tag-skill.yml:138 and :158 (output-researching-change 0.476 against 0.20 US dollars), and agent-eval cost reports 29.50 US dollars for the complete runs only."
change_hash: d0512e67973bd8dd218e3908966de8be539533e1
change_hash_method: git
---

# Result

One of two criteria passes; c2 fails, because the spend went beyond the cost caps, and no fix can change spend that already happened.

# Criteria

## c1

- Command: `agent-eval baseline compare .agent-eval/results/<run>/results.json --file plans/workflow-view/evaluations/<protocol>-<skill>.json` for every run, and `git log --oneline d97e87d9..HEAD -- packages/runtime/plugin/plugin-workflow/skills packages/runtime/plugin/plugin-core/skills/using-git`.
- Observed: 26 baseline files, trigger and output for the 12 workflow skills and using-git; every complete run reports no regression; the five incomplete or invalid runs cannot be compared, and each has a complete run of the same evaluation; the log is empty.
- Limits: the check does not prove that each baseline came from the run it was compared with, and it does not diff the fixtures against the skill text. The commit 246c310e, which changed only fixtures, is before the recording commit.

## c2

- Command: `agent-eval cost`, a read of `costUsd` for each case in `.agent-eval/results/*/results.json`, and a read of the authorization of the log entry.
- Observed: the authorization names the approvals "Calibrate, then ask", "Use Sonnet 5.5", "Approve, cap $30", "Add a per-run budget flag" and "Finish it, cap $1 more"; cases exceed the task caps of `.moon/tasks/tag-skill.yml`, which are 0.05 US dollars for a trigger invocation and 0.20 for an output invocation, for example 0.073 for a trigger case of critiquing-plan; `agent-eval cost` reports 30 runs, 341 model runs and 29.50 US dollars.
- Limits: `agent-eval cost` counts complete runs only, so it leaves out the invalid runs and the Fable calibration; the validator could not read the operator's messages, and did not read the per-case cost of six trigger runs.

# Could not check

- The operator's approval messages, which are not in the repository.
- The per-case cost of the trigger runs after trigger-recording-handoff.
