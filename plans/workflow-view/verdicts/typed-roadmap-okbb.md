---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the typed roadmap
description: The family rules, the roadmap step, the layout reference and the fixture family pass, and the output comparison fails on one case that drops as far in a control run before the change.
generated: {by: validating-work-item/7.0.0, at: 2026-11-26T17:11:28Z}
work: work/typed-roadmap-okbb
worktree_hash: c656a9d98ba03e2733252b898d1805b06155f128
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "npx moon run shared-workflow-go:go-test-integration exits 0; TestTheLibraryAgreesWithTheValidatorOnBrokenRoadmaps passes 13 family mutation cases, and plan-bundle.py validate on mutated copies of the fixture family reports an unlisted member, a missing bundle and a cycle with exit 1."
  - criterion: c2
    result: pass
    evidence: ".agent-eval/results/output-recording-handoff-38a40e4d/results.json: case-a-new-change-joins-the-family-roadmap with the skill passes all six expectations of packages/runtime/plugin/plugin-workflow/skills/recording-handoff/eval-output.json in 2 of 2 runs; without the skill it scores 0.67."
  - criterion: c3
    result: pass
    evidence: "packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/layout.md:34 says the roadmap is a typed document of the contract that recording-handoff owns, and :46 lists the Workflow Roadmap type with its owner."
  - criterion: c4
    result: fail
    evidence: "agent-eval baseline compare of output-recording-handoff-38a40e4d against plans/workflow-view/evaluations/output-recording-handoff.json exits 1: case-new-decision-file with the skill 0.83 to 0.67, without it 0.33 to 0.00; the trigger run trigger-recording-handoff-9217eb6e shows no regression."
  - criterion: c5
    result: pass
    evidence: "uv run -q scripts/plan-bundle.py validate evals/files/a-new-change-joins-the-family-roadmap/plans/transit-fares in the recording-handoff skill reports 0 findings for three bundles and a typed roadmap."
change_hash: 7919275de2f2b96e433fb991181756c15e58a612
change_hash_method: git
---

# Result

Four of five criteria pass; c4 fails, because case-new-decision-file drops beyond the tolerance of 0.1. The control run at f422ef3d, before the change, drops further, from 0.83 to 0.33, and the arm without the skill drops too, so the drop is not an effect of the change; that is an inference. The change hash covers the paths `packages` and `budgets.json` of the diff from f422ef3d to 53d05a0a, because commit f0ee1797 between them belongs to the plan only.

# Criteria

## c1

- Command: `npx moon run shared-workflow-go:go-test-integration`, and `plan-bundle.py validate` on three mutated copies of the fixture family under `/tmp`.
- Observed: exit 0; 13 family mutation cases pass, each requiring a finding from both checkers; the hand mutations report "member bundle is not listed in changes: rider-refunds", "bundle names no member bundle: ghost-bundle" and "depends_on forms a cycle: fare-capping, zone-pricing".
- Limits: two of the six moon tasks were cached dependencies.

## c2

- Command: a read of the predicates of the new case in `output-recording-handoff-38a40e4d` against its six expectations.
- Observed: with the skill, outcome passed, score 1, every predicate 2 of 2; without the skill 0.67, failing the kept entries and the script steps.
- Limits: the judge is a model with two runs per arm; the skill directory digest of 53d05a0a equals that of the current tree, and the run started after the commit, so the run measured that text by inference.

## c3

- Command: `git diff f422ef3d 53d05a0a -- packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/layout.md`.
- Observed: lines 30, 34, 46, 54 and 65 describe the typed roadmap, its owner and who edits it.
- Limits: a reading check of one reference.

## c4

- Command: `agent-eval baseline compare` of the final output run, the control output run `output-recording-handoff-3aa7c004` and the trigger run against their baselines.
- Observed: the final run regresses case-new-decision-file in both arms; the control run regresses it from 0.83 to 0.33 with the skill; the trigger run has no regression.
- Limits: two runs per arm give a resolution of 0.5 or 0.33, above the tolerance; no repeated run was made to separate noise from a drop.

## c5

- Command: `uv run -q scripts/plan-bundle.py validate` on the fixture family.
- Observed: 0 findings, exit 0, members fare-capping, rider-refunds and zone-pricing.
- Limits: the Go library reads the fixture only through the parity run of c1.

# Could not check

- Whether the drop of case-new-decision-file is noise, which needs repeated runs.
