---
type: Workflow Plan
schema: workflow/plan/1
title: Live web viewer of a Workflow bundle
description: A live, read-only web viewer shows everything a Workflow bundle or family holds, built on typed bundle data and a workflow independent of version control.
generated: {by: revising-plan/7.0.0, at: 2026-11-27T11:32:54Z}
verified: {by: human:deorder, at: 2026-11-27T11:32:54Z}
status: stable
owners:
  - platform
repositories:
  - name: xonovex-platform
    resource: https://github.com/xonovex/platform
skills_to_consult:
  - applying-hexagonal-architecture
  - applying-orthogonality
  - authoring-tests
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
success_criteria:
  - id: s1
    text: "Every real bundle and every valid fixture in this repository validates under the new schemas, every fixture that is invalid on purpose reports exactly its earlier findings, and the parity suite passes under its stated relation with one mutation case for each new rule."
  - id: s2
    text: "`agent-cli workflow serve` answers every page of every valid bundle in this repository and of the fixture family with status 200, and shows a findings page for a bundle that was never valid, checked by an integration test."
  - id: s3
    text: "A request from another site, another local port, another instance or without the session is refused, no response or outgoing link reveals the token, and no bundle file runs a script in the viewer's origin, checked by integration tests."
  - id: s4
    text: "A change to a file of a family of twenty bundles reaches an open page within two seconds on Linux, checked by manual slow gates whose results are in the verdicts."
  - id: s5
    text: "The viewer shows no self-checked, failing, changed or uncheckable verdict as proven, checked by tests over fixture bundles with each kind of verdict."
  - id: s6
    text: "A tree check of a worktree that changed after its verdict leaves the repository's content unchanged, checked by a slow-gate integration test."
  - id: s7
    text: "`agent-cli workflow status` prints the same text and JSON as before the change for fixture bundles with self-check, failing and changed verdicts, checked by a golden test."
  - id: s8
    text: "With older schemas loaded, agent-cli stops before reading a bundle and names the plugin to update, checked by an integration test."
  - id: s9
    text: "No workflow skill names a version-control command, checked by the repository check, the workflow runs a step in a directory without version control, and no changed skill drops beyond tolerance against its evaluation baseline under the pooled comparison of its with-skill runs."
  - id: s10
    text: "axe-core finds no violation on the overview and one page of each type on Linux, and the platform team's dated review of the remaining WCAG 2.2 AA criteria is cited in the close-out."
  - id: s11
    text: "A bundle that no run writes to shows no run-in-progress mark when the viewer opens it, and a write to a document of a bundle while the viewer runs shows the mark until a newer log entry appears, checked by unit tests over sequences of reads and an integration test of the server."
---

# Objective

A person runs `agent-cli workflow serve` on a bundle or a family and reads, in a browser on the same machine, where the change stands, what needs them, what can be trusted and why each decision was made; the page follows the bundle while the workflow skills write to it, marks a run in progress, and keeps the last valid state on screen with its age while a write leaves the bundle invalid. Every count and link the viewer shows comes from typed keys that the reference validator and `shared-workflow-go` enforce under one parity relation, apart from the FIXME marker, and whether a verdict still describes its work can be checked on request without changing the repository's content. The workflow skills reach version control only through named operations that a version-control skill, a script or nobody may serve, so they also run in a plain directory, and `agent-cli workflow status` keeps its output.

# Scope

In scope:

- Required typed keys for plan success criteria, decision answers, dispositions, critique findings, page corrections, close-out structure, verdict hash methods and change hashes, implementation self-checks and inline comment decisions, in the schemas, templates and skill text, enforced by both checkers from the same commit.
- Key migrations of every bundle in this repository, before the evaluation baselines and in revertible commits.
- A typed family roadmap owned by recording-handoff, with a fixture family and an evaluation case.
- One rule in recording-handoff for what marks a FIXME note, used by revising-plan and the viewer.
- The version-control operations of the workflow in recording-handoff with a fallback for each, the git method in using-git without a plugin dependency, and a repository check that keeps commands out of the workflow skills.
- The typed model of the new keys, the list of keys the library reads, and pure library derivations of proof, next steps, traces, provenance, activity and body outlines for navigation.
- The agent-cli Snapshot with its schema contract check, its ports for files, schemas, clock, tree checks and change detection, and their adapters.
- The `agent-cli workflow serve` command, its pages, its findings page and the dependency graphs of work and of a family with their text equivalents.
- Evaluation baselines of every changed skill and an accessibility check with Chromium in the Nix shell on Linux.

Out of scope:

- A terminal view, a line output and a static export of the viewer.
- Changes to `agent-cli workflow status`, which keeps its output apart from the roadmap check in the JSON of a family.
- A version-control skill other than using-git, and a tree-check adapter other than git; the operations and the port make them possible, and each is its own change.
- A CI job for the integration tests, which run as manual slow gates.
- Migrating bundles outside this repository.
- Editing a bundle from the viewer, or starting a workflow step from it.
- Dispatching work items to agent runs.

# Current state

- `agent-cli workflow status` prints the packages and work items of a bundle, and `shared-workflow-go` returns a typed model only when no finding fails.[^research]
- Plan success criteria, critique findings, dispositions and close-out structure exist only as body text, and a verdict's hash is a git tree id computed by a git routine.[^research]
- The library's stage of an item ignores the verdict source and its tree hash.[^research]
- A family's roadmap is prose outside the skills' contract.[^research]

# Differences between variants

| Behavior            | Linux                                 | macOS (arm64)                         | Windows               | macOS (x64)                           | Decided by                                                                               |
| ------------------- | ------------------------------------- | ------------------------------------- | --------------------- | ------------------------------------- | ---------------------------------------------------------------------------------------- |
| Change detection    | Watching, polling when watching fails | Watching, polling when watching fails | Polling once a second | Watching, polling when watching fails | [Slow gates on Linux only](/decisions/linux-slow-gates-mdi7.md)                          |
| Proof               | Manual slow gate                      | Not tested                            | Unit tests of polling | Not tested                            | [Slow gates on Linux only](/decisions/linux-slow-gates-mdi7.md)                          |
| Accessibility check | Manual slow gate with Chromium        | Not run                               | Not run               | Not run                               | [Accessibility proven on Linux with Chromium](/decisions/accessibility-chromium-giwe.md) |

# Success criteria

- Every real bundle and every valid fixture in this repository validates under the new schemas, every fixture that is invalid on purpose reports exactly its earlier findings, and the parity suite passes under its stated relation with one mutation case for each new rule.
- `agent-cli workflow serve` answers every page of every valid bundle in this repository and of the fixture family with status 200, and shows a findings page for a bundle that was never valid, checked by an integration test.
- A request from another site, another local port, another instance or without the session is refused, no response or outgoing link reveals the token, and no bundle file runs a script in the viewer's origin, checked by integration tests.
- A change to a file of a family of twenty bundles reaches an open page within two seconds on Linux, checked by manual slow gates whose results are in the verdicts.
- The viewer shows no self-checked, failing, changed or uncheckable verdict as proven, checked by tests over fixture bundles with each kind of verdict.
- A tree check of a worktree that changed after its verdict leaves the repository's content unchanged, checked by a slow-gate integration test.
- `agent-cli workflow status` prints the same text and JSON as before the change for fixture bundles with self-check, failing and changed verdicts, checked by a golden test.
- With older schemas loaded, agent-cli stops before reading a bundle and names the plugin to update, checked by an integration test.
- No workflow skill names a version-control command, checked by the repository check, the workflow runs a step in a directory without version control, and no changed skill drops beyond tolerance against its evaluation baseline under the pooled comparison of its with-skill runs.
- axe-core finds no violation on the overview and one page of each type on Linux, and the platform team's dated review of the remaining WCAG 2.2 AA criteria is cited in the close-out.
- A bundle that no run writes to shows no run-in-progress mark when the viewer opens it, and a write to a document of a bundle while the viewer runs shows the mark until a newer log entry appears, checked by unit tests over sequences of reads and an integration test of the server.

[^research]: Whole-bundle view facts, sections workflow-skills and workflow-library

<!-- generated:begin -->

## Decisions

- [Facts in the library, view rules in the CLI](/decisions/derivation-placement-wigl.md)
- [A web viewer only](/decisions/web-viewer-only-uffo.md)
- [Server-rendered HTML from Go](/decisions/web-pages-epb2.md)
- [Overview, type pages and document pages](/decisions/representation-rnat.md)
- [Keep the last valid state, marked](/decisions/invalid-bundle-mlma.md)
- [A change port with watching and polling adapters](/decisions/change-detection-pwxh.md)
- [A workflow independent of version control](/decisions/vcs-neutral-workflow-4lqm.md)
- [A typed roadmap with intent only](/decisions/typed-roadmap-765n.md)
- [The marketplace on main is a preview channel](/decisions/marketplace-preview-whla.md)
- [Typed facts, with outlines for navigation only](/decisions/typed-facts-rule-loqf.md)
- [Answers on every decision, possibly empty](/decisions/answers-key-t2vh.md)
- [An isolated tree check through a version-control port](/decisions/isolated-tree-check-jwsu.md)
- [Stage and status stay unchanged](/decisions/stage-unchanged-44vw.md)
- [Workflow operations provided by version-control skills](/decisions/vcs-operations-wuoh.md)
- [A schema contract check in agent-cli](/decisions/schema-contract-check-bmnf.md)
- [Pooled comparison of skill evaluations](/decisions/pooled-eval-comparison-ob4n.md)
- [A defined FIXME marker](/decisions/fixme-marker-6vcd.md)
- [Required keys in version 1, conditions by oneOf](/decisions/required-keys-oneof-7wtm.md)
- [The existing parity relation, stated](/decisions/parity-relation-vjk6.md)
- [Migrate the fixtures before the baseline](/decisions/migrate-before-baseline-k3ms.md)
- [Tracked page corrections](/decisions/page-corrections-nxhr.md)
- [The complete key set, restated](/decisions/key-set-restated-np4y.md)
- [Key migrations until delivery](/decisions/key-migrations-76c4.md)
- [Slow gates on Linux only](/decisions/linux-slow-gates-mdi7.md)
- [Proof of delivered work by its change](/decisions/change-proof-fp4h.md)
- [A live local server with an instance session](/decisions/instance-session-rrra.md)
- [Inert file responses](/decisions/inert-files-jefx.md)
- [Accessibility proven on Linux with Chromium](/decisions/accessibility-chromium-giwe.md)
- [Version control as a soft dependency](/decisions/soft-version-control-sqli.md)
- [Operations without version control](/decisions/unserved-operations-rfr2.md)
- [Roadmap check in the status of a family](/decisions/status-roadmap-key-snfc.md)
- [The run-in-progress fix in this change, the rest in a new one](/decisions/follow-up-scope-lkvj.md)
- [A run in progress is a change the server saw](/decisions/run-in-progress-signal-3inw.md)
- [The cost failure of the evaluation baselines stays on record](/decisions/baselines-failure-kept-2bel.md)

## Work

- [Key migration of the bundles in this repository](/work/key-migration-672g.md)
- [Evaluation baselines of the changed skills](/work/skill-eval-baselines-g2wf.md)
- [Typed bundle keys in the skills and both checkers](/work/typed-bundle-keys-tx6x.md)
- [Typed family roadmap](/work/typed-roadmap-okbb.md)
- [Typed model and key contract](/work/library-parity-tz4d.md)
- [Library derivations of the skills' rules](/work/library-derivations-grhm.md)
- [Snapshot of a bundle in agent-cli](/work/cli-snapshot-oj2g.md)
- [Change detection port](/work/change-detection-wga3.md)
- [Version-control operations in the workflow skills](/work/vcs-neutral-skills-k3ir.md)
- [Tree check port with a git adapter](/work/tree-check-port-3txn.md)
- [The workflow serve command](/work/workflow-serve-t6to.md)
- [Viewer pages](/work/viewer-pages-uakt.md)
- [Dependency graphs](/work/dependency-graphs-e5dp.md)
- [Pooled comparison of the skill evaluations](/work/pooled-eval-comparison-qjqz.md)
- [A run in progress from the changes the server saw](/work/run-in-progress-mark-zesa.md)

<!-- generated:end -->
