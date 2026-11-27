---
type: Workflow Close-out Record
schema: workflow/close-out/1
title: Close-out of the workflow viewer
description: All eleven success criteria of the plan are met at eceecd30, the run-in-progress mark included; what stands between the plan and a release is publication by the operator, and five chunks of follow-up work outside the plan.
generated: {by: validating-work-package/7.0.0, at: 2026-11-27T12:06:15Z}
plan: plan
result: met
source: independent
criteria:
  - criterion: "Every real bundle and every valid fixture in this repository validates under the new schemas, every fixture that is invalid on purpose reports exactly its earlier findings, and the parity suite passes under its stated relation with one mutation case for each new rule."
    success_criterion: s1
    status: met
    evidence: "plan-bundle.py validate --format json on all 83 bundles at eceecd30 gives the same findings as the 77 bundles recorded before the migration, and shared-workflow-go:ci-integration passes with 57 bundle and 13 roadmap mutation cases."
  - criterion: "`agent-cli workflow serve` answers every page of every valid bundle in this repository and of the fixture family with status 200, and shows a findings page for a bundle that was never valid, checked by an integration test."
    success_criterion: s2
    status: met
    evidence: "agent-cli-go:ci-integration passes at eceecd30 in the Nix shell, with the crawl of 78 valid bundles in 83 subtests and the test of a bundle that was never valid."
  - criterion: "A request from another site, another local port, another instance or without the session is refused, no response or outgoing link reveals the token, and no bundle file runs a script in the viewer's origin, checked by integration tests."
    success_criterion: s3
    status: met
    evidence: "The admission, host, cookie, token, referrer and inert-file tests of agent-cli-go:ci-integration pass at eceecd30, and agent-cli-go:ci-e2e runs the diagram script test in Chromium, 12 of 12 tests."
  - criterion: "A change to a file of a family of twenty bundles reaches an open page within two seconds on Linux, checked by manual slow gates whose results are in the verdicts."
    success_criterion: s4
    status: met
    evidence: "The twenty-bundle serve test passes at eceecd30 with the event 121 ms after the change, and the verdicts of work/change-detection-wga3 and work/workflow-serve-t6to hold the slow-gate results on Linux."
  - criterion: "The viewer shows no self-checked, failing, changed or uncheckable verdict as proven, checked by tests over fixture bundles with each kind of verdict."
    success_criterion: s5
    status: met
    evidence: "TestOnlyAnIndependentPassingVerdictThatMatchesItsWorkShowsAsProven passes in agent-cli-go:ci-check at eceecd30, run with GOFLAGS=-count=1."
  - criterion: "A tree check of a worktree that changed after its verdict leaves the repository's content unchanged, checked by a slow-gate integration test."
    success_criterion: s6
    status: met
    evidence: "TestACheckOfAChangedWorktreeWritesNothingToTheRepository passes in agent-cli-go:ci-integration at eceecd30."
  - criterion: "`agent-cli workflow status` prints the same text and JSON as before the change for fixture bundles with self-check, failing and changed verdicts, checked by a golden test."
    success_criterion: s7
    status: met
    evidence: "TestWorkflowStatusKeepsItsOutput and TestWorkflowStatusKeepsItsOutputUnderThePluginSchemas pass at eceecd30, and agent-cli built before the Snapshot delivery prints byte-identical text and JSON for the fixtures."
  - criterion: "With older schemas loaded, agent-cli stops before reading a bundle and names the plugin to update, checked by an integration test."
    success_criterion: s8
    status: met
    evidence: "TestWorkflowStatusStopsOnSchemasThatLackAKey and TestOutdatedSchemasStopRunBeforeItListens pass at eceecd30 and check the message that names the xonovex-workflow plugin."
  - criterion: "No workflow skill names a version-control command, checked by the repository check, the workflow runs a step in a directory without version control, and no changed skill drops beyond tolerance against its evaluation baseline under the pooled comparison of its with-skill runs."
    success_criterion: s9
    status: met
    evidence: "plugin-workflow:vcs-command-check passes on 132 files at eceecd30, the plain-directory cases do not stop in 6 of 6 runs, and agent-eval baseline compare of the recorded halves in .agent-eval/results/pooled exits 0 for all 26 skill and protocol pairs, the lowest bound -0.0942."
  - criterion: "axe-core finds no violation on the overview and one page of each type on Linux, and the platform team's dated review of the remaining WCAG 2.2 AA criteria is cited in the close-out."
    success_criterion: s10
    status: met
    evidence: "agent-cli-go:ci-e2e passes 12 of 12 at eceecd30 with axe-core in light and dark; human:deorder of team platform reviewed the keyboard paths, the focus order, the link text and both color themes on 2026-11-26 with the result pass."
  - criterion: "A bundle that no run writes to shows no run-in-progress mark when the viewer opens it, and a write to a document of a bundle while the viewer runs shows the mark until a newer log entry appears, checked by unit tests over sequences of reads and an integration test of the server."
    success_criterion: s11
    status: met
    evidence: "The fold tests of the Snapshot and TestTheViewerMarksARunInProgressFromAWrittenDocumentUntilANewerLogEntry pass at eceecd30, and workflow serve on fresh copies of plans/workflow-view, shop and transit-fares shows no mark on 19 pages, the mark after plan.md is written, and none after a log entry dated now."
blockers:
  - name: publication
    kind: human-gate
    owner: human:deorder
    gates:
      - the release of the viewer and of the skills
register:
  - question: Are evaluation fixtures without generated index and log files invalid on purpose?
    owner: human:deorder
    recommendation: "A, record that they leave the generated files out on purpose and fix the six integer hashes, because the generated files carry nothing a fixture tests and new baselines cost paid runs."
    recorded: false
  - question: How is an operator's acceptance of a failed or blocked criterion recorded?
    owner: team platform
    recommendation: A, a typed acceptance key that both checkers and the viewer read, because the viewer counts only typed keys.
    recorded: false
seeds:
  - title: Plain-directory records
  - title: Typed acceptances
  - title: Fixture validity
  - title: Double flag error
  - title: Run mark of a family
sources:
  - id: parity
    resource: xonovex-platform@eceecd30:packages/library/shared-workflow-go/internal/parity/mutations_integration_test.go
    title: Parity mutation cases
  - id: pages
    resource: xonovex-platform@eceecd30:packages/tooling/cli/agent-cli-go/test/integration/pages_test.go
    title: Page crawl integration test
  - id: serve
    resource: xonovex-platform@eceecd30:packages/tooling/cli/agent-cli-go/test/integration/serve_test.go
    title: Server integration tests
  - id: proof
    resource: xonovex-platform@eceecd30:packages/tooling/cli/agent-cli-go/internal/workflow/pages/proof_test.go
    title: Proof display test
  - id: treecheck
    resource: xonovex-platform@eceecd30:packages/tooling/cli/agent-cli-go/internal/workflow/treecheck/git/git_integration_test.go
    title: Tree check integration test
  - id: status
    resource: xonovex-platform@eceecd30:packages/tooling/cli/agent-cli-go/test/integration/workflow_test.go
    title: Status golden and schema tests
  - id: axe
    resource: xonovex-platform@eceecd30:packages/tooling/cli/agent-cli-go/test/specs/e2e/accessibility.test.ts
    title: Accessibility gate
  - id: running
    resource: xonovex-platform@eceecd30:packages/tooling/cli/agent-cli-go/internal/workflow/snapshot/run.go
    title: Run-in-progress rule of the Snapshot
  - id: compare
    resource: xonovex-platform@eceecd30:plans/workflow-view/verdicts/pooled-eval-comparison-qjqz.md
    title: Verdict of the pooled comparison
---

# Independence

The assessment ran in a fresh read-only context that implemented none of the work, at eceecd30 with tree 99a820e18c8f before and after its checks. The lead re-read the logs behind every met mark: the uncached ci-check of eight projects (363 tasks, no failure), the integration and e2e gates, and the 26 pooled comparisons, each with exit 0.

# Status

The plan is met: all eleven success criteria are met and evidenced at eceecd30, and the code is the same at 9565df4d. The record replaces the close-out of c2819e9e, which held ten criteria and the false run-in-progress mark as follow-up work. Nothing in the criteria waits; what decides the release is publication: 85 commits on local main are not pushed, and a release goes only through the reviewed version-packages pull request.

## Met and evidenced

| Criterion                                                                                                          | Evidence                                                                                                                                                                                                                                                                                                                                    |
| ------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Every bundle validates, on-purpose fixtures keep their findings, and the parity suite passes                       | `plan-bundle.py validate --format json` on every bundle on all 83 bundles at eceecd30: the 77 bundles recorded before the migration give the same findings. `npx moon run shared-workflow-go:ci-integration --force` passes with one mutation case for each new rule[^parity]                                                               |
| `workflow serve` answers every page with 200 and a findings page for a bundle that was never valid                 | `npx moon run agent-cli-go:ci-integration --force` in `nix develop`, the crawl of 78 valid bundles and the never-valid bundle test[^pages]                                                                                                                                                                                                  |
| Requests from other origins or without the session are refused, the token stays hidden, no bundle script runs      | The admission, referrer and inert-file tests in ci-integration and the diagram script test in `agent-cli-go:ci-e2e`, 12 of 12[^serve]                                                                                                                                                                                                       |
| A change reaches an open page within two seconds on Linux                                                          | The serve test reports 121 ms; the slow-gate results are in the verdicts of work/change-detection-wga3 and work/workflow-serve-t6to[^serve]                                                                                                                                                                                                 |
| No self-checked, failing, changed or uncheckable verdict shows as proven                                           | `TestOnlyAnIndependentPassingVerdictThatMatchesItsWorkShowsAsProven` in `agent-cli-go:ci-check`, 363 tasks over the eight touched projects, uncached[^proof]                                                                                                                                                                                |
| A tree check leaves the repository unchanged                                                                       | `TestACheckOfAChangedWorktreeWritesNothingToTheRepository` in ci-integration[^treecheck]                                                                                                                                                                                                                                                    |
| `workflow status` keeps its text and JSON                                                                          | The golden test in ci-integration; agent-cli built before the Snapshot delivery prints byte-identical output[^status]                                                                                                                                                                                                                       |
| Older schemas stop agent-cli and name the plugin                                                                   | `TestWorkflowStatusStopsOnSchemasThatLackAKey` in ci-integration[^status]                                                                                                                                                                                                                                                                   |
| No version-control command in the skills, a step runs without version control, no drop under the pooled comparison | `plugin-workflow:vcs-command-check` passes on 132 files; the plain-directory cases of implementing-work-item and validating-work-item do not stop in 6 of 6 runs; `agent-eval baseline compare` reports no regression for 26 of 26 pairs, the lowest bound -0.0942 for the output protocol of critiquing-plan[^compare]                     |
| axe-core finds no violation, and the dated platform review is cited                                                | `agent-cli-go:ci-e2e`, 12 of 12, axe-core with the WCAG 2.2 AA tags in light and dark[^axe]. Review: human:deorder, team platform, 2026-11-26, result pass, covering the keyboard paths, the focus order, the link text and both color themes                                                                                               |
| A fresh bundle shows no run-in-progress mark, and a write shows it until a newer log entry                         | The fold tests of the Snapshot in ci-check and `TestTheViewerMarksARunInProgressFromAWrittenDocumentUntilANewerLogEntry` in ci-integration; `workflow serve` on fresh copies of plans/workflow-view, shop and transit-fares shows no mark on 19 pages, shows it after a write of plan.md and drops it after a log entry dated now[^running] |

## Gated

None.

## Open

None.

# Integration

- Library and CLI: agent-cli-go uses shared-workflow-go through a local replace, and its schema check uses the library's key contract; both suites pass.
- Schemas and migration: the key migration 574ad0db precedes the baselines at d97e87d9, and the 77 bundles that predate the change give identical findings.
- Server and pages: the crawl and the e2e run go through the built binary.
- Tree check and server: the binary wires the git adapter and the watching and polling detectors, and the tree check request test passes.
- Snapshot and server: the run-in-progress rule folds each read of the server into the one before it, so a fresh checkout of the bundles of this repository shows no mark; the family page shows no mark of its own, which no criterion asks for.
- Skills and baselines: the 13 skills changed since 1587dd3f are the 13 skills with baselines, and the cases written after the baselines are reported as new and not pooled.

# Blockers and gates

One thing stops the change from reaching users. It is not code.

## Blocker 1: publication

- Kind: human gate
- Owner: human:deorder
- Gates: the release of the viewer and of the skills
- Detail: local main is 85 commits ahead of origin/main. A direct push to main bypasses the pull-request rule, so the operator chooses the route; a release goes only through the reviewed version-packages pull request.

## No longer a blocker

- The failed comparisons of work/typed-bundle-keys-tx6x c6, work/typed-roadmap-okbb c4 and work/vcs-neutral-skills-k3ir c3: the verdicts of 2026-11-27 pass them with the pooled runs.
- The failed criterion c5 of work/vcs-neutral-skills-k3ir: the new verdict passes it on the criterion's text; the expectation of the case that failed checks the fixture's own criteria.
- The integration failure in a stale direnv shell: the gates pass inside `nix develop`.
- The false run-in-progress mark after a checkout: decisions/run-in-progress-signal-3inw settled the signal, work/run-in-progress-mark-zesa delivered it in 97d9abca with three passes, and work/cli-snapshot-oj2g passes its restated c6 at c9888045.
- The blocked c5 of work/viewer-pages-uakt and c4 of work/key-migration-672g: their new verdicts of 2026-11-27 pass every criterion.

# Decision register

## Are evaluation fixtures without generated index and log files invalid on purpose?

- Why it is open: decisions/follow-up-scope-lkvj moves this question to a new change; 42 bundles under the evaluation fixtures report "generated file is missing", and only a critique, not a decision, says they leave the files out on purpose; six fixtures also hold an all-digit `worktree_hash`.
- Options: A. record that the fixtures leave the generated files out on purpose and fix the six hashes, which keeps the baselines; B. generate the files in every fixture, which makes every fixture valid and voids the baselines of the skills whose fixtures change.
- Recommendation: A, because the generated files carry nothing a fixture tests and a new baseline costs a paid run for every touched skill.
- Owner: human:deorder
- Waits on it: the seed fixture validity
- Call: (unrecorded)

## How is an operator's acceptance of a failed or blocked criterion recorded?

- Why it is open: decisions/follow-up-scope-lkvj moves this question to a new change; acceptances exist only as text in the `authorization` of log entries, so the viewer still lists accepted criteria under what needs a person.
- Options: A. a typed acceptance key that both checkers and the viewer read; B. keep the text and write new verdicts.
- Recommendation: A, because the viewer counts only typed keys.
- Owner: team platform
- Waits on it: the seed typed acceptances
- Call: (unrecorded)

# Open points and residue

- work/skill-eval-baselines-g2wf c2 failed on the per-case costs of its caps; accepted by human:deorder, and decisions/baselines-failure-kept-2bel keeps the failure on record, so `workflow status` shows the item as failing 1 of 2. No success criterion depends on it; the total spend was 128.44 of the approved 135 US dollars.
- The slow gates ran on Linux only; accepted by human:deorder ('Accept Linux only') and settled by decisions/linux-slow-gates-mdi7; the watching adapter on macOS has no recorded run.
- The review of s10 rests on the operator's statement of 2026-11-26 in the session, recorded in log/2026-11-27-validating-work-package-2dpe; it predates the run-in-progress change, which adds no page and changes only when the existing mark shows.
- A log entry of the same second as the newest change ends a run, which the restated c6 of work/cli-snapshot-oj2g states and a unit test pins; a run whose log entry is dated before its last write keeps the mark until the next log entry.
- The plain-directory cases fail as wholes: implementing-work-item writes a `branch` key or no `worktree` key in its notes, and the fixture of validating-work-item has a criterion the read-only session cannot run; owner team platform, seed plain-directory records.
- A flag error of any agent-cli command prints two error lines, at eceecd30 and at 1587dd3f; it predates the change; owner team platform, seed double flag error.
- The results of the nine voided evaluation halves, 5.79 of the 128.44 US dollars, are not in the repository; the kept halves are in `.agent-eval/results/pooled/`, and the total is in the verdict of work/pooled-eval-comparison-qjqz.

# Follow-up seeds

| Seed                    | Start                  | Gated on                            | Independent of                                             |
| ----------------------- | ---------------------- | ----------------------------------- | ---------------------------------------------------------- |
| Plain-directory records | now                    | paid runs approved by human:deorder | all others                                                 |
| Typed acceptances       | after register entry 2 | register entry 2                    | all others                                                 |
| Fixture validity        | after register entry 1 | register entry 1 and paid runs      | typed acceptances, double flag error, run mark of a family |
| Double flag error       | now                    | nothing                             | all others                                                 |
| Run mark of a family    | now                    | nothing                             | all others                                                 |

## Plain-directory records

- Objective: implementing-work-item and validating-work-item write complete notes and verdicts in a directory without version control.
- Why it exists: the plain-directory cases fail as wholes in the pooled runs.
- Start: now

### Current state, evidenced

In `.agent-eval/results/pooled/current/`, the implementing-work-item case passes 19 of 24 trials, with the notes missing `worktree` or carrying `branch`, and the validating-work-item case passes 21 of 30 trials, with the fixture's c1 blocked in every run.

### What is open

- Should notes in a plain directory name it as `worktree`?
- Should the fixture of validating-work-item use a criterion a read-only session can check?

### Known traps

- Any fixture or prompt change voids the baseline of its skill.

### Success criteria sketch

- Both cases pass in six runs, checked by `agent-eval output --with-skill-only` and `baseline compare`.

### Validation

`agent-eval output <skill> --with-skill-only --runs 3` twice, then `agent-eval baseline compare`.

### Gated on

Paid runs approved by human:deorder.

### Skills to consult

evaluating-skills, authoring-skills

## Typed acceptances

- Objective: an accepted failure is a typed fact, and the viewer stops listing it as needing a person.
- Why it exists: register entry 2.
- Start: after register entry 2

### Current state, evidenced

The acceptances are in the `authorization` text of nine log entries of 2026-11-26.

### What is open

- Which document type holds the acceptance, and who may write it?

### Known traps

- Both checkers must agree under the parity relation.

### Success criteria sketch

- The attention list leaves out accepted criteria, checked by a snapshot golden and a parity mutation case.

### Validation

`npx moon run shared-workflow-go:ci-integration agent-cli-go:ci-integration --force`

### Gated on

Register entry 2, owner team platform.

### Skills to consult

authoring-skills, writing-python

## Fixture validity

- Objective: every fixture is valid, or invalid by a recorded intent.
- Why it exists: register entry 1, and the six all-digit hashes.
- Start: after register entry 1

### Current state, evidenced

The bundles under the evaluation fixtures report missing generated files, and six hold an integer `worktree_hash`, with `plan-bundle.py validate` at eceecd30.

### What is open

- Which skills must record their baselines again?

### Known traps

- A fixture edit voids the baselines of its skill.

### Success criteria sketch

- No integer-hash finding remains, and each changed baseline is recorded again.

### Validation

`plan-bundle.py validate` over every bundle, then `agent-eval baseline compare`.

### Gated on

Register entry 1 and paid runs, owner human:deorder.

### Skills to consult

evaluating-skills

## Double flag error

- Objective: a flag error of agent-cli prints one error line.
- Why it exists: the double message, which predates the change.
- Start: now

### Current state, evidenced

`agent-cli workflow status --bogus` prints "Error: unknown flag" and "[ERROR] unknown flag" at eceecd30 and at 1587dd3f.

### What is open

- Which layer keeps the message?

### Known traps

- The exit code must stay 1.

### Success criteria sketch

- One error line and exit 1 for an unknown flag, checked by a unit test.

### Validation

`npx moon run agent-cli-go:ci-check --force`

### Gated on

Nothing.

## Run mark of a family

- Objective: the page of a family shows which of its members a run writes to.
- Why it exists: the close-out assessment found that only member pages show the mark; no criterion asks for it.
- Start: now

### Current state, evidenced

The layout template shows the mark on the pages of a bundle; the family page has no mark, at eceecd30.

### What is open

- Does the family page name the members, or only show that one is written to?

### Known traps

- The family page must stay within its accessibility gate.

### Success criteria sketch

- A write to one member shows that member as written to on the family page, checked by a golden page test and the serve integration test.

### Validation

`npx moon run agent-cli-go:ci-check agent-cli-go:ci-integration agent-cli-go:ci-e2e --force`, one at a time.

### Gated on

Nothing.

### Skills to consult

assuring-accessibility, authoring-tests

# Not checked

- Runs on macOS and Windows: no such system is available here, and the operator accepted Linux only.
- New paid runs: none was approved for the close-out; the pooled runs of 2026-11-27 are the evaluation evidence.
- That each mutation case maps to exactly one new rule: checked by case name only.
- The manual WCAG review: a human review, cited from the operator.
- The inputs digest of the current evaluation halves: not recomputed; no commit changed a skill text after dd473402, before the halves were recorded.
- A run-in-progress mark under the file watcher with changes at the same time, and after a restart of the server, which the decision accepts.
- The release and marketplace manifests: outside the plan's criteria.

[^parity]: Parity mutation cases

[^pages]: Page crawl integration test

[^serve]: Server integration tests

[^proof]: Proof display test

[^treecheck]: Tree check integration test

[^status]: Status golden and schema tests

[^axe]: Accessibility gate

[^running]: Run-in-progress rule of the Snapshot

[^compare]: Verdict of the pooled comparison
