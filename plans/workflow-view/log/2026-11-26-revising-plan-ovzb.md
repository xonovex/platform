---
type: Workflow Log Entry
schema: workflow/log-entry/1
title: Revise the plan after the first critique
description: Folded the twenty-six findings of the first critique, the decisions settled after it and one research correction into the plan and the work files.
generated: {by: revising-plan/7.0.0, at: 2026-11-25T23:40:42Z}
skill: revising-plan
action: Creation
touched:
  - plan
  - work/skill-eval-baselines-g2wf
  - work/typed-bundle-keys-tx6x
  - work/typed-roadmap-okbb
  - work/vcs-neutral-skills-k3ir
  - work/library-parity-tz4d
  - work/library-derivations-grhm
  - work/cli-snapshot-oj2g
  - work/tree-check-port-3txn
  - work/change-detection-wga3
  - work/workflow-serve-t6to
  - work/viewer-pages-uakt
  - work/dependency-graphs-e5dp
dispositions:
  - source: critiques/viewer-plan-round-one-phue
    item: f1
    disposition: applied
    rationale: "Decision isolated-tree-check-jwsu redirects the object directory and the LFS store, and work/tree-check-port-3txn c2 now tests a changed worktree with LFS files."
    touched:
      - work/tree-check-port-3txn
  - source: critiques/viewer-plan-round-one-phue
    item: f2
    disposition: applied
    rationale: "Decisions marketplace-preview-whla and key-migration-j3ja settle it, and work/typed-bundle-keys-tx6x c3 and c4 migrate every bundle here."
    touched:
      - work/typed-bundle-keys-tx6x
  - source: critiques/viewer-plan-round-one-phue
    item: f3
    disposition: applied
    rationale: "Decision stage-unchanged-44vw is applied by work/library-derivations-grhm c4, work/cli-snapshot-oj2g c4 and a plan success criterion."
    touched:
      - plan
      - work/library-derivations-grhm
      - work/cli-snapshot-oj2g
  - source: critiques/viewer-plan-round-one-phue
    item: f4
    disposition: not-applied
    rationale: "The second pass refuted it: decision invalid-bundle-mlma and work/cli-snapshot-oj2g c1 already cover it."
    touched: []
  - source: critiques/viewer-plan-round-one-phue
    item: f5
    disposition: applied
    rationale: Decision delivered-proof-vkm6 is applied by work/tree-check-port-3txn c4 and the states of work/viewer-pages-uakt c4.
    touched:
      - work/tree-check-port-3txn
      - work/viewer-pages-uakt
  - source: critiques/viewer-plan-round-one-phue
    item: f6
    disposition: partly-applied
    rationale: "The plan gained a variants table and links all 25 current decisions; the sequence lives in the depends_on of the work files and the plan template has no dependencies section, and the plan's one team owns every step."
    touched:
      - plan
  - source: critiques/viewer-plan-round-one-phue
    item: f7
    disposition: applied
    rationale: "Decision schema-contract-check-bmnf is applied by work/library-parity-tz4d c3, work/cli-snapshot-oj2g c3 and a plan success criterion."
    touched:
      - plan
      - work/library-parity-tz4d
      - work/cli-snapshot-oj2g
  - source: critiques/viewer-plan-round-one-phue
    item: f8
    disposition: applied
    rationale: "Decision vcs-operations-wuoh names every operation, and work/vcs-neutral-skills-k3ir c1 now names the repository check."
    touched:
      - work/vcs-neutral-skills-k3ir
  - source: critiques/viewer-plan-round-one-phue
    item: f9
    disposition: applied
    rationale: "Decision vcs-operations-wuoh makes using-git the git method, now in scope and in work/vcs-neutral-skills-k3ir c4."
    touched:
      - plan
      - work/vcs-neutral-skills-k3ir
  - source: critiques/viewer-plan-round-one-phue
    item: f10
    disposition: not-applied
    rationale: "The second pass refuted it: work/tree-check-port-3txn c1 tests the adapter against the validator's routine."
    touched: []
  - source: critiques/viewer-plan-round-one-phue
    item: f11
    disposition: applied
    rationale: Decision guarded-local-server-5lls is applied by work/workflow-serve-t6to c2 and c4 and work/viewer-pages-uakt c2.
    touched:
      - work/workflow-serve-t6to
      - work/viewer-pages-uakt
  - source: critiques/viewer-plan-round-one-phue
    item: f12
    disposition: not-applied
    rationale: "The second pass refuted it: decision isolated-tree-check-jwsu defines each state with the time of the check."
    touched: []
  - source: critiques/viewer-plan-round-one-phue
    item: f13
    disposition: applied
    rationale: "Decision watch-platforms-njnv is applied by work/change-detection-wga3 c1 and c3, the variants table and the family-of-twenty criterion."
    touched:
      - plan
      - work/change-detection-wga3
  - source: critiques/viewer-plan-round-one-phue
    item: f14
    disposition: applied
    rationale: work/typed-roadmap-okbb c3 changes the layout reference and work/library-parity-tz4d c1 covers family rules; no prose roadmap exists to move.
    touched:
      - work/typed-roadmap-okbb
      - work/library-parity-tz4d
  - source: critiques/viewer-plan-round-one-phue
    item: f15
    disposition: applied
    rationale: "Decision typed-facts-rule-loqf restricts outlines to navigation, and the objective and scope now say so."
    touched:
      - plan
  - source: critiques/viewer-plan-round-one-phue
    item: f16
    disposition: applied
    rationale: work/typed-bundle-keys-tx6x c3 requires a broken fixture to keep exactly its earlier findings.
    touched:
      - work/typed-bundle-keys-tx6x
  - source: critiques/viewer-plan-round-one-phue
    item: f17
    disposition: applied
    rationale: "Decisions accessibility-proof-3ghk and eval-baselines-377x are applied by work/viewer-pages-uakt c3 and c5, the new work/skill-eval-baselines-g2wf and the comparison criteria of the skill items."
    touched:
      - work/skill-eval-baselines-g2wf
      - work/viewer-pages-uakt
  - source: critiques/viewer-plan-round-one-phue
    item: f18
    disposition: not-applied
    rationale: "The second pass refuted it: work/tree-check-port-3txn c3 drives the core with a fake method."
    touched: []
  - source: critiques/viewer-plan-round-one-phue
    item: f19
    disposition: applied
    rationale: Decision key-migration-j3ja is applied by work/typed-bundle-keys-tx6x c3 and a plan success criterion.
    touched:
      - plan
      - work/typed-bundle-keys-tx6x
  - source: critiques/viewer-plan-round-one-phue
    item: f20
    disposition: applied
    rationale: "Decision typed-facts-rule-loqf superseded typed-facts-23x3, and every work file now cites the successor."
    touched: []
  - source: critiques/viewer-plan-round-one-phue
    item: f21
    disposition: applied
    rationale: Decision answers-key-t2vh is applied by work/typed-bundle-keys-tx6x c2 and work/library-derivations-grhm c5.
    touched:
      - work/typed-bundle-keys-tx6x
      - work/library-derivations-grhm
  - source: critiques/viewer-plan-round-one-phue
    item: f22
    disposition: applied
    rationale: "Decision marketplace-preview-whla records the preview channel and the exception, and the scope excludes bundles outside this repository."
    touched:
      - plan
  - source: critiques/viewer-plan-round-one-phue
    item: f23
    disposition: applied
    rationale: "Every current decision is now in the decisions of at least one work file, and the tree-check request belongs to work/workflow-serve-t6to c4 and work/viewer-pages-uakt c4."
    touched:
      - work/workflow-serve-t6to
      - work/viewer-pages-uakt
  - source: critiques/viewer-plan-round-one-phue
    item: f24
    disposition: not-applied
    rationale: "Decisions are append-only and the superseded_by of schema-additions-ytau leads to its successor, so the dependency stays as history."
    touched: []
  - source: critiques/viewer-plan-round-one-phue
    item: f25
    disposition: applied
    rationale: work/workflow-serve-t6to c3 now bounds the update end to end on a family of twenty bundles.
    touched:
      - work/workflow-serve-t6to
  - source: critiques/viewer-plan-round-one-phue
    item: f26
    disposition: applied
    rationale: The objective and success criteria now state outcomes and link the decisions through the generated block.
    touched:
      - plan
  - source: research/whole-bundle-view-4hki
    item: p1
    disposition: applied
    rationale: "This change edits the researching-change template anyway, so work/typed-bundle-keys-tx6x c5 makes the two agree."
    touched:
      - work/typed-bundle-keys-tx6x
---

Processed 27 items: 21 applied, 1 partly applied and 5 not applied, adding an evaluation baseline work item, a variants table and the decisions of the second settling run to the plan and the work files.

| Item                                                                                                                                                                                                 | Disposition    | Rationale                                                                                                                                                                                                               |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `critiques/viewer-plan-round-one-phue` finding 1: "A tree check changes the git directory"                                                                                                           | Applied        | Decision isolated-tree-check-jwsu redirects the object directory and the LFS store, and work/tree-check-port-3txn c2 now tests a changed worktree with LFS files.                                                       |
| `critiques/viewer-plan-round-one-phue` finding 2: "New required keys break existing bundles"                                                                                                         | Applied        | Decisions marketplace-preview-whla and key-migration-j3ja settle it, and work/typed-bundle-keys-tx6x c3 and c4 migrate every bundle here.                                                                               |
| `critiques/viewer-plan-round-one-phue` finding 3: "Changing the library's stage changes status"                                                                                                      | Applied        | Decision stage-unchanged-44vw is applied by work/library-derivations-grhm c4, work/cli-snapshot-oj2g c4 and a plan success criterion.                                                                                   |
| `critiques/viewer-plan-round-one-phue` finding 4: "The live page has no defined behavior for a transient invalid bundle"                                                                             | Not applied    | The second pass refuted it: decision invalid-bundle-mlma and work/cli-snapshot-oj2g c1 already cover it.                                                                                                                |
| `critiques/viewer-plan-round-one-phue` finding 5: "Delivered items can never be proven, and other repositories cannot be found"                                                                      | Applied        | Decision delivered-proof-vkm6 is applied by work/tree-check-port-3txn c4 and the states of work/viewer-pages-uakt c4.                                                                                                   |
| `critiques/viewer-plan-round-one-phue` finding 6: "The plan lacks work, dependency, sequence and variant sections and links no decision"                                                             | Partly applied | The plan gained a variants table and links all 25 current decisions; the sequence lives in the depends_on of the work files and the plan template has no dependencies section, and the plan's one team owns every step. |
| `critiques/viewer-plan-round-one-phue` finding 7: "The CLI and the plugin release on separate lines"                                                                                                 | Applied        | Decision schema-contract-check-bmnf is applied by work/library-parity-tz4d c3, work/cli-snapshot-oj2g c3 and a plan success criterion.                                                                                  |
| `critiques/viewer-plan-round-one-phue` finding 8: "The version-control criterion covers more commands than the methods own"                                                                          | Applied        | Decision vcs-operations-wuoh names every operation, and work/vcs-neutral-skills-k3ir c1 now names the repository check.                                                                                                 |
| `critiques/viewer-plan-round-one-phue` finding 9: "The worktree method duplicates or changes using-git"                                                                                              | Applied        | Decision vcs-operations-wuoh makes using-git the git method, now in scope and in work/vcs-neutral-skills-k3ir c4.                                                                                                       |
| `critiques/viewer-plan-round-one-phue` finding 10: "The hash is computed in two places without a parity criterion"                                                                                   | Not applied    | The second pass refuted it: work/tree-check-port-3txn c1 tests the adapter against the validator's routine.                                                                                                             |
| `critiques/viewer-plan-round-one-phue` finding 11: "Security criteria omit sanitizing, the token's leak and the side effect of a check"                                                              | Applied        | Decision guarded-local-server-5lls is applied by work/workflow-serve-t6to c2 and c4 and work/viewer-pages-uakt c2.                                                                                                      |
| `critiques/viewer-plan-round-one-phue` finding 12: "The unchecked state of proof is undefined"                                                                                                       | Not applied    | The second pass refuted it: decision isolated-tree-check-jwsu defines each state with the time of the check.                                                                                                            |
| `critiques/viewer-plan-round-one-phue` finding 13: "File watching and the two-second bound are proven on one platform only"                                                                          | Applied        | Decision watch-platforms-njnv is applied by work/change-detection-wga3 c1 and c3, the variants table and the family-of-twenty criterion.                                                                                |
| `critiques/viewer-plan-round-one-phue` finding 14: "The typed roadmap changes the bundle contract without saying so"                                                                                 | Applied        | work/typed-roadmap-okbb c3 changes the layout reference and work/library-parity-tz4d c1 covers family rules; no prose roadmap exists to move.                                                                           |
| `critiques/viewer-plan-round-one-phue` finding 15: "The objective's typed-key rule conflicts with body outlines and activity"                                                                        | Applied        | Decision typed-facts-rule-loqf restricts outlines to navigation, and the objective and scope now say so.                                                                                                                |
| `critiques/viewer-plan-round-one-phue` finding 16: "Fixture bundles may be deliberately invalid"                                                                                                     | Applied        | work/typed-bundle-keys-tx6x c3 requires a broken fixture to keep exactly its earlier findings.                                                                                                                          |
| `critiques/viewer-plan-round-one-phue` finding 17: "Evaluation and accessibility checks have no threshold or tool"                                                                                   | Applied        | Decisions accessibility-proof-3ghk and eval-baselines-377x are applied by work/viewer-pages-uakt c3 and c5, the new work/skill-eval-baselines-g2wf and the comparison criteria of the skill items.                      |
| `critiques/viewer-plan-round-one-phue` finding 18: "No criterion proves a second method can be added"                                                                                                | Not applied    | The second pass refuted it: work/tree-check-port-3txn c3 drives the core with a fake method.                                                                                                                            |
| `critiques/viewer-plan-round-one-phue` finding 19: "The change's own bundle becomes invalid under its new keys"                                                                                      | Applied        | Decision key-migration-j3ja is applied by work/typed-bundle-keys-tx6x c3 and a plan success criterion.                                                                                                                  |
| `critiques/viewer-plan-round-one-phue` finding 20: "Two current decisions contradict each other on older bundles"                                                                                    | Applied        | Decision typed-facts-rule-loqf superseded typed-facts-23x3, and every work file now cites the successor.                                                                                                                |
| `critiques/viewer-plan-round-one-phue` finding 21: "The answers rule has no trigger a schema can see"                                                                                                | Applied        | Decision answers-key-t2vh is applied by work/typed-bundle-keys-tx6x c2 and work/library-derivations-grhm c5.                                                                                                            |
| `critiques/viewer-plan-round-one-phue` finding 22: "The version 1 schemas already shipped through the marketplace"                                                                                   | Applied        | Decision marketplace-preview-whla records the preview channel and the exception, and the scope excludes bundles outside this repository.                                                                                |
| `critiques/viewer-plan-round-one-phue` finding 23: "Decisions have no work item that owns them"                                                                                                      | Applied        | Every current decision is now in the decisions of at least one work file, and the tree-check request belongs to work/workflow-serve-t6to c4 and work/viewer-pages-uakt c4.                                              |
| `critiques/viewer-plan-round-one-phue` finding 24: "Two decisions depend on a deprecated decision"                                                                                                   | Not applied    | Decisions are append-only and the superseded_by of schema-additions-ytau leads to its successor, so the dependency stays as history.                                                                                    |
| `critiques/viewer-plan-round-one-phue` finding 25: "No work item owns the two-second update"                                                                                                         | Applied        | work/workflow-serve-t6to c3 now bounds the update end to end on a family of twenty bundles.                                                                                                                             |
| `critiques/viewer-plan-round-one-phue` finding 26: "Plan sentences restate decisions and work criteria"                                                                                              | Applied        | The objective and success criteria now state outcomes and link the decisions through the generated block.                                                                                                               |
| `research/whole-bundle-view-4hki` correction: "researching-change: the template frontmatter says generated.by researching-change, but its fill-in rules and research-file reference say researching" | Applied        | This change edits the researching-change template anyway, so work/typed-bundle-keys-tx6x c5 makes the two agree.                                                                                                        |
