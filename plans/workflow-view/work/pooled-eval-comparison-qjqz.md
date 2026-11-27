---
type: Workflow Work Item
schema: workflow/work-item/1
title: Pooled comparison of the skill evaluations
description: agent-eval compares a run with its baseline by the pooled with-skill pass rate at one-sided 95 percent confidence, and every skill this change touches is compared on six runs within the operator cap.
generated: {by: revising-plan/7.0.0, at: 2026-11-27T07:52:53Z}
verified: {by: human:deorder, at: 2026-11-27T07:52:53Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/skill-eval-baselines-g2wf
  - work/vcs-neutral-skills-k3ir
decisions:
  - decisions/pooled-eval-comparison-ob4n
  - decisions/migrate-before-baseline-k3ms
criteria:
  - id: c1
    text: "Each case result and each baseline case records its passed and total trials, counting query runs for the trigger protocol and assertion runs of the with-skill arm for the output protocol."
    verification: "Run the unit tests of agent-eval-go internal/baseline and internal/protocol with in-memory results, and validate a recorded baseline against the baseline schema of shared-contract-go."
  - id: c2
    text: "agent-eval baseline compare fails a skill and protocol only when the one-sided 95 percent lower bound of the Newcombe score interval of the current minus the baseline pass rate is at or below minus the tolerance; it pools only the cases present in both, ignores the arm without the skill, and reports the bound, the counts, the loaded fraction and the added and missing cases."
    verification: "Run unit tests with fixed counts and independently computed bounds: a drop just inside the tolerance passes, a drop just beyond it fails, and a change in the arm without the skill changes nothing."
  - id: c3
    text: "agent-eval output can run the with-skill arm only, and then starts no trial without the skill."
    verification: "Run a unit test with a harness double that counts the trials of each arm."
  - id: c4
    text: "26 baselines exist in plans/workflow-view/evaluations/, one for each touched skill and protocol, recorded with six runs of every case from the skill text of commit d97e87d9."
    verification: "Read the trial counts of each baseline file and diff the skill directories of the recording worktree against d97e87d9."
  - id: c5
    text: "No touched skill, using-git included, fails the pooled comparison of six runs of the current skill text against its baseline."
    verification: "Run agent-eval baseline compare for each of the 26 runs of the current text."
  - id: c6
    text: "Every paid run started after the operator approved it and the total stayed within the approved cap of 135 US dollars, which the operator raised from 100 US dollars before the total reached 100."
    verification: "Read the authorization of the log entry of each run and the total that agent-eval cost reports."
skills_to_consult:
  - evaluating-skills
  - authoring-tests
---

# Objective

The workflow change can show that no skill it touched got worse, with a comparison that tells a regression from the noise of a few runs.

# Notes

- The operator approved a cap of 100 US dollars for the runs of c4 and c5, with the with-skill arm only, and raised it to 135 US dollars on 2026-11-27, after the first baseline pass spent 53.16 US dollars and six of its output halves were voided by infrastructure faults.
- The baselines and the comparison use the same model, harness and plugin directory layout as the runs of commit d97e87d9, with six runs of every case.
