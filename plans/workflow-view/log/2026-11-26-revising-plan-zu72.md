---
type: Workflow Log Entry
schema: workflow/log-entry/1
title: Revise the plan after the second critique
description: Folded the thirty-three findings of the second critique and the thirteen decisions settled after it into the plan and the work files.
generated: {by: revising-plan/7.0.0, at: 2026-11-26T00:39:58Z}
skill: revising-plan
action: Creation
touched:
  - plan
  - work/key-migration-672g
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
  - source: critiques/viewer-plan-round-two-terg
    item: f1
    disposition: applied
    rationale: "The first success criterion now separates real bundles, valid fixtures and fixtures invalid on purpose, and work/typed-bundle-keys-tx6x c3 compares with the findings after the migration."
    touched:
      - work/typed-bundle-keys-tx6x
  - source: critiques/viewer-plan-round-two-terg
    item: f2
    disposition: applied
    rationale: "Decision parity-relation-vjk6 states the relation, and the plan and work/typed-bundle-keys-tx6x c2 and work/typed-roadmap-okbb c1 use it."
    touched:
      - plan
      - work/typed-bundle-keys-tx6x
      - work/typed-roadmap-okbb
  - source: critiques/viewer-plan-round-two-terg
    item: f3
    disposition: applied
    rationale: "The second pass refuted the core; the objective now says the repository's content stays unchanged, matching the criterion."
    touched:
      - plan
  - source: critiques/viewer-plan-round-two-terg
    item: f4
    disposition: applied
    rationale: "Decision manual-slow-gates-lkqu replaces every CI claim with manual slow gates, and the plan and work criteria now say so."
    touched:
      - plan
  - source: critiques/viewer-plan-round-two-terg
    item: f5
    disposition: not-applied
    rationale: "The second pass refuted it with decision stage-unchanged-44vw; work/cli-snapshot-oj2g c4 now names self-check, failing and changed fixtures."
    touched: []
  - source: critiques/viewer-plan-round-two-terg
    item: f6
    disposition: not-applied
    rationale: "Decision marketplace-preview-whla treats the marketplace on main as a preview, which covers the 7.0.0 version commit as well, and decision key-migrations-76c4 gives the way back inside this repository."
    touched: []
  - source: critiques/viewer-plan-round-two-terg
    item: f7
    disposition: applied
    rationale: Decisions instance-session-rrra and inert-files-jefx are applied by work/workflow-serve-t6to c2 and c5 and work/viewer-pages-uakt c2.
    touched:
      - work/workflow-serve-t6to
      - work/viewer-pages-uakt
  - source: critiques/viewer-plan-round-two-terg
    item: f8
    disposition: applied
    rationale: Decision migrate-before-baseline-k3ms puts work/key-migration-672g before work/skill-eval-baselines-g2wf.
    touched:
      - work/key-migration-672g
      - work/skill-eval-baselines-g2wf
  - source: critiques/viewer-plan-round-two-terg
    item: f9
    disposition: applied
    rationale: "Decision soft-version-control-sqli declares no dependency, applied by work/vcs-neutral-skills-k3ir c6."
    touched:
      - work/vcs-neutral-skills-k3ir
  - source: critiques/viewer-plan-round-two-terg
    item: f10
    disposition: applied
    rationale: "The objective and the out-of-scope list now name the tree-check adapter separately, and decision unserved-operations-rfr2 covers hashes made by no method."
    touched:
      - plan
  - source: critiques/viewer-plan-round-two-terg
    item: f11
    disposition: not-applied
    rationale: The second pass refuted it with decision typed-roadmap-765n and the family criteria.
    touched: []
  - source: critiques/viewer-plan-round-two-terg
    item: f12
    disposition: applied
    rationale: "work/cli-snapshot-oj2g c1 keeps each family member's state on its own with its age, and c6 marks a run in progress when a file is newer than the latest log entry."
    touched:
      - work/cli-snapshot-oj2g
  - source: critiques/viewer-plan-round-two-terg
    item: f13
    disposition: applied
    rationale: "work/change-detection-wga3 c1 and c2 add rename writes, new directories and the descriptor limit on macOS."
    touched:
      - work/change-detection-wga3
  - source: critiques/viewer-plan-round-two-terg
    item: f14
    disposition: partly-applied
    rationale: "The variants table now states the support of each platform, with Intel macOS not tested, because no slow gate has such a machine."
    touched:
      - plan
  - source: critiques/viewer-plan-round-two-terg
    item: f15
    disposition: applied
    rationale: "Decision accessibility-chromium-giwe limits Chromium to Linux, in the variants table and work/viewer-pages-uakt c3."
    touched:
      - plan
      - work/viewer-pages-uakt
  - source: critiques/viewer-plan-round-two-terg
    item: f16
    disposition: not-applied
    rationale: The second pass refuted it with the states of decision isolated-tree-check-jwsu.
    touched: []
  - source: critiques/viewer-plan-round-two-terg
    item: f17
    disposition: applied
    rationale: work/vcs-neutral-skills-k3ir c1 names the files it reads and exempts the fixtures and sources.json.
    touched:
      - work/vcs-neutral-skills-k3ir
  - source: critiques/viewer-plan-round-two-terg
    item: f18
    disposition: applied
    rationale: "The objective now names the FIXME marker as the one exception to typed, enforced data."
    touched:
      - plan
  - source: critiques/viewer-plan-round-two-terg
    item: f19
    disposition: partly-applied
    rationale: "The generated block links all 30 decisions and 13 work items and their depends_on is the sequence; the plan template has no dependencies section, and decision key-migrations-76c4 is the way back."
    touched:
      - plan
  - source: critiques/viewer-plan-round-two-terg
    item: f20
    disposition: applied
    rationale: work/viewer-pages-uakt c5 has the reviewer and date given to validating-work-package for the close-out to cite.
    touched:
      - work/viewer-pages-uakt
  - source: critiques/viewer-plan-round-two-terg
    item: f21
    disposition: applied
    rationale: "Decision required-keys-oneof-7wtm uses oneOf with const, applied by work/typed-bundle-keys-tx6x c1."
    touched:
      - work/typed-bundle-keys-tx6x
  - source: critiques/viewer-plan-round-two-terg
    item: f22
    disposition: applied
    rationale: work/viewer-pages-uakt c1 covers valid bundles and gives a never-valid bundle a findings page.
    touched:
      - work/viewer-pages-uakt
  - source: critiques/viewer-plan-round-two-terg
    item: f23
    disposition: applied
    rationale: work/typed-bundle-keys-tx6x and work/typed-roadmap-okbb now deliver each rule in both checkers with its parity case.
    touched:
      - work/typed-bundle-keys-tx6x
      - work/typed-roadmap-okbb
  - source: critiques/viewer-plan-round-two-terg
    item: f24
    disposition: applied
    rationale: "Decision key-set-restated-np4y supersedes the old list, and every work file cites it."
    touched: []
  - source: critiques/viewer-plan-round-two-terg
    item: f25
    disposition: applied
    rationale: Decision change-proof-fp4h is applied by work/tree-check-port-3txn c4 and work/typed-bundle-keys-tx6x c1.
    touched:
      - work/typed-bundle-keys-tx6x
      - work/tree-check-port-3txn
  - source: critiques/viewer-plan-round-two-terg
    item: f26
    disposition: applied
    rationale: Decision instance-session-rrra is applied by work/workflow-serve-t6to c2 with two instances.
    touched:
      - work/workflow-serve-t6to
  - source: critiques/viewer-plan-round-two-terg
    item: f27
    disposition: not-applied
    rationale: "Decisions are append-only and each superseded file names its successor, so the citations stay as history; no work file cites a superseded decision."
    touched: []
  - source: critiques/viewer-plan-round-two-terg
    item: f28
    disposition: applied
    rationale: work/library-derivations-grhm c6 now links decision fixme-marker-6vcd instead of restating it.
    touched:
      - work/library-derivations-grhm
  - source: critiques/viewer-plan-round-two-terg
    item: f29
    disposition: applied
    rationale: "Decision page-corrections-nxhr renames the key, and the scope and work files use page_corrections."
    touched:
      - plan
  - source: critiques/viewer-plan-round-two-terg
    item: f30
    disposition: applied
    rationale: work/typed-roadmap-okbb c5 creates the fixture family and c2 judges the new case by its own expectations.
    touched:
      - work/typed-roadmap-okbb
  - source: critiques/viewer-plan-round-two-terg
    item: f31
    disposition: applied
    rationale: Decision inert-files-jefx is applied by work/workflow-serve-t6to c5.
    touched:
      - work/workflow-serve-t6to
  - source: critiques/viewer-plan-round-two-terg
    item: f32
    disposition: applied
    rationale: work/workflow-serve-t6to c3 names the Linux and macOS slow gates.
    touched:
      - work/workflow-serve-t6to
  - source: critiques/viewer-plan-round-two-terg
    item: f33
    disposition: applied
    rationale: Decision key-migrations-76c4 is applied by work/key-migration-672g c3.
    touched:
      - work/key-migration-672g
---

Processed 33 items: 26 applied, 2 partly applied and 5 not applied, adding a key migration item, joining each validator rule to its library port and rewriting the plan's objective, variants and success criteria.

| Item                                                                                                                                                 | Disposition    | Rationale                                                                                                                                                                                                 |
| ---------------------------------------------------------------------------------------------------------------------------------------------------- | -------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `critiques/viewer-plan-round-two-terg` finding 1: "Fixture bundles invalid today"                                                                    | Applied        | The first success criterion now separates real bundles, valid fixtures and fixtures invalid on purpose, and work/typed-bundle-keys-tx6x c3 compares with the findings after the migration.                |
| `critiques/viewer-plan-round-two-terg` finding 2: "Parity criterion asks for equality, the design allows a subset"                                   | Applied        | Decision parity-relation-vjk6 states the relation, and the plan and work/typed-bundle-keys-tx6x c2 and work/typed-roadmap-okbb c1 use it.                                                                 |
| `critiques/viewer-plan-round-two-terg` finding 3: "A tree check writes into the object store"                                                        | Applied        | The second pass refuted the core; the objective now says the repository's content stays unchanged, matching the criterion.                                                                                |
| `critiques/viewer-plan-round-two-terg` finding 4: "Integration tests in CI do not run in CI"                                                         | Applied        | Decision manual-slow-gates-lkqu replaces every CI claim with manual slow gates, and the plan and work criteria now say so.                                                                                |
| `critiques/viewer-plan-round-two-terg` finding 5: "status cannot keep its output and also stop calling self-checks proven"                           | Not applied    | The second pass refuted it with decision stage-unchanged-44vw; work/cli-snapshot-oj2g c4 now names self-check, failing and changed fixtures.                                                              |
| `critiques/viewer-plan-round-two-terg` finding 6: "Bundles outside this repository fail after the release, with no way back"                         | Not applied    | Decision marketplace-preview-whla treats the marketplace on main as a preview, which covers the 7.0.0 version commit as well, and decision key-migrations-76c4 gives the way back inside this repository. |
| `critiques/viewer-plan-round-two-terg` finding 7: "Bundle content is rendered in a page that holds a session"                                        | Applied        | Decisions instance-session-rrra and inert-files-jefx are applied by work/workflow-serve-t6to c2 and c5 and work/viewer-pages-uakt c2.                                                                     |
| `critiques/viewer-plan-round-two-terg` finding 8: "Evaluation baselines have no time, owner or budget"                                               | Applied        | Decision migrate-before-baseline-k3ms puts work/key-migration-672g before work/skill-eval-baselines-g2wf.                                                                                                 |
| `critiques/viewer-plan-round-two-terg` finding 9: "Moving the git method to using-git needs a dependency between plugins"                            | Applied        | Decision soft-version-control-sqli declares no dependency, applied by work/vcs-neutral-skills-k3ir c6.                                                                                                    |
| `critiques/viewer-plan-round-two-terg` finding 10: "Another technology needs only a version-control skill is not true for agent-cli and the schemas" | Applied        | The objective and the out-of-scope list now name the tree-check adapter separately, and decision unserved-operations-rfr2 covers hashes made by no method.                                                |
| `critiques/viewer-plan-round-two-terg` finding 11: "A typed family roadmap and family graphs break the current layout rule"                          | Not applied    | The second pass refuted it with decision typed-roadmap-765n and the family criteria.                                                                                                                      |
| `critiques/viewer-plan-round-two-terg` finding 12: "Last valid state has no limit and does not mean consistent"                                      | Applied        | work/cli-snapshot-oj2g c1 keeps each family member's state on its own with its age, and c6 marks a run in progress when a file is newer than the latest log entry.                                        |
| `critiques/viewer-plan-round-two-terg` finding 13: "The latency criterion leaves out known failure cases of file watching"                           | Applied        | work/change-detection-wga3 c1 and c2 add rename writes, new directories and the descriptor limit on macOS.                                                                                                |
| `critiques/viewer-plan-round-two-terg` finding 14: "Windows and Intel macOS ship without proof"                                                      | Partly applied | The variants table now states the support of each platform, with Intel macOS not tested, because no slow gate has such a machine.                                                                         |
| `critiques/viewer-plan-round-two-terg` finding 15: "An accessibility check in the Nix shell needs a browser that nixpkgs builds only for Linux"      | Applied        | Decision accessibility-chromium-giwe limits Chromium to Linux, in the variants table and work/viewer-pages-uakt c3.                                                                                       |
| `critiques/viewer-plan-round-two-terg` finding 16: "A changed verdict can be shown as proven before anyone requests a check"                         | Not applied    | The second pass refuted it with the states of decision isolated-tree-check-jwsu.                                                                                                                          |
| `critiques/viewer-plan-round-two-terg` finding 17: "The repository check on commands has no defined scope"                                           | Applied        | work/vcs-neutral-skills-k3ir c1 names the files it reads and exempts the fixtures and sources.json.                                                                                                       |
| `critiques/viewer-plan-round-two-terg` finding 18: "Text-derived data is outside the parity guarantee"                                               | Applied        | The objective now names the FIXME marker as the one exception to typed, enforced data.                                                                                                                    |
| `critiques/viewer-plan-round-two-terg` finding 19: "The plan has no Work, Dependencies, Sequence or Decisions sections"                              | Partly applied | The generated block links all 30 decisions and 13 work items and their depends_on is the sequence; the plan template has no dependencies section, and decision key-migrations-76c4 is the way back.       |
| `critiques/viewer-plan-round-two-terg` finding 20: "A human review is placed in a close-out written by an agent"                                     | Applied        | work/viewer-pages-uakt c5 has the reviewer and date given to validating-work-package for the close-out to cite.                                                                                           |
| `critiques/viewer-plan-round-two-terg` finding 21: "Both schema checkers reject if/then"                                                             | Applied        | Decision required-keys-oneof-7wtm uses oneOf with const, applied by work/typed-bundle-keys-tx6x c1.                                                                                                       |
| `critiques/viewer-plan-round-two-terg` finding 22: "A 200 page for every concept cannot pass on fixtures that are broken on purpose"                 | Applied        | work/viewer-pages-uakt c1 covers valid bundles and gives a never-valid bundle a findings page.                                                                                                            |
| `critiques/viewer-plan-round-two-terg` finding 23: "The work split separates a validator rule from its library port"                                 | Applied        | work/typed-bundle-keys-tx6x and work/typed-roadmap-okbb now deliver each rule in both checkers with its parity case.                                                                                      |
| `critiques/viewer-plan-round-two-terg` finding 24: "Two current decisions contradict each other on answers"                                          | Applied        | Decision key-set-restated-np4y supersedes the old list, and every work file cites it.                                                                                                                     |
| `critiques/viewer-plan-round-two-terg` finding 25: "The premise of delivered proof does not hold with this repository's merge style"                 | Applied        | Decision change-proof-fp4h is applied by work/tree-check-port-3txn c4 and work/typed-bundle-keys-tx6x c1.                                                                                                 |
| `critiques/viewer-plan-round-two-terg` finding 26: "The session cookie is not tied to its port"                                                      | Applied        | Decision instance-session-rrra is applied by work/workflow-serve-t6to c2 with two instances.                                                                                                              |
| `critiques/viewer-plan-round-two-terg` finding 27: "Current decisions cite superseded decisions"                                                     | Not applied    | Decisions are append-only and each superseded file names its successor, so the citations stay as history; no work file cites a superseded decision.                                                       |
| `critiques/viewer-plan-round-two-terg` finding 28: "The FIXME rule drifted when it was copied"                                                       | Applied        | work/library-derivations-grhm c6 now links decision fixme-marker-6vcd instead of restating it.                                                                                                            |
| `critiques/viewer-plan-round-two-terg` finding 29: "Two research keys with nearly the same name mean different things"                               | Applied        | Decision page-corrections-nxhr renames the key, and the scope and work files use page_corrections.                                                                                                        |
| `critiques/viewer-plan-round-two-terg` finding 30: "A family fixture and a family evaluation are named as proof but do not exist"                    | Applied        | work/typed-roadmap-okbb c5 creates the fixture family and c2 judges the new case by its own expectations.                                                                                                 |
| `critiques/viewer-plan-round-two-terg` finding 31: "Diagrams served as files run in the viewer's origin"                                             | Applied        | Decision inert-files-jefx is applied by work/workflow-serve-t6to c5.                                                                                                                                      |
| `critiques/viewer-plan-round-two-terg` finding 32: "The plan's latency criterion is not traced to a CI job in the work"                              | Applied        | work/workflow-serve-t6to c3 names the Linux and macOS slow gates.                                                                                                                                         |
| `critiques/viewer-plan-round-two-terg` finding 33: "The key migration is not reversible as a step"                                                   | Applied        | Decision key-migrations-76c4 is applied by work/key-migration-672g c3.                                                                                                                                    |
