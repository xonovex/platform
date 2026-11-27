---
type: Workflow Close-out Record
schema: workflow/close-out/1
title: Close-out of the workflow viewer
description: All thirteen success criteria of the plan are met at 449a0795, typed acceptances and the quoted fixture hashes included, with the code unchanged at 7b39ab8d; what stands between the plan and a release is publication by the operator, and four chunks of follow-up work outside the plan.
generated: {by: validating-work-package/7.0.0, at: 2026-11-27T17:58:46Z}
plan: plan
result: met
source: independent
criteria:
  - criterion: "Every real bundle and every valid fixture in this repository validates under the new schemas, every fixture that is invalid on purpose reports exactly its earlier findings apart from the integer worktree hashes that are now quoted, and the parity suite passes under its stated relation with one mutation case for each new rule."
    success_criterion: s1
    status: met
    evidence: "plan-bundle.py validate --format json over all 85 bundle directories at 449a0795 gives the findings recorded before the migration at 1587dd3f and at 49581c7c, except in the six shop-retry fixtures, where the integer-hash finding gives way to the missing verdicts/index.md it hid; shared-workflow-go:ci-integration passes at 449a0795, 7 tasks, comparing 81 bundles, with the five mutation cases of the accepts key."
  - criterion: "`agent-cli workflow serve` answers every page of every valid bundle in this repository and of the fixture family with status 200, and shows a findings page for a bundle that was never valid, checked by an integration test."
    success_criterion: s2
    status: met
    evidence: "agent-cli-go:ci-integration passes at 449a0795, 2 tasks; the crawl of 85 valid bundles and the test of a bundle that was never valid pass with -count=1."
  - criterion: "A request from another site, another local port, another instance or without the session is refused, no response or outgoing link reveals the token, and no bundle file runs a script in the viewer's origin, checked by integration tests."
    success_criterion: s3
    status: met
    evidence: "The admission, host, cookie, two-instance, referrer and inert-file tests pass in agent-cli-go:ci-integration at 449a0795, agent-cli-go:ci-e2e passes 12 of 12 in Chromium with the diagram script test, and a live workflow serve refuses a request without the cookie and a cross-site request with 403."
  - criterion: "A change to a file of a family of twenty bundles reaches an open page within two seconds on Linux, checked by manual slow gates whose results are in the verdicts."
    success_criterion: s4
    status: met
    evidence: "The twenty-bundle serve test passes at 449a0795 with the event 122.55 ms after the change; the change-detection, serve and tree-check code is unchanged from eceecd30, so the slow-gate results in the verdicts of work/change-detection-wga3 and work/workflow-serve-t6to still apply."
  - criterion: "The viewer shows no self-checked, failing, changed or uncheckable verdict as proven, checked by tests over fixture bundles with each kind of verdict."
    success_criterion: s5
    status: met
    evidence: "TestOnlyAnIndependentPassingVerdictThatMatchesItsWorkShowsAsProven passes uncached in agent-cli-go:ci-check at 449a0795, 63 tasks; the accepted failure of work/skill-eval-baselines-g2wf shows as fail, accepted and is not counted as proven."
  - criterion: "A tree check of a worktree that changed after its verdict leaves the repository's content unchanged, checked by a slow-gate integration test."
    success_criterion: s6
    status: met
    evidence: "TestACheckOfAChangedWorktreeWritesNothingToTheRepository passes uncached at 449a0795."
  - criterion: "`agent-cli workflow status` prints the same text and JSON as before the change for fixture bundles with self-check, failing and changed verdicts, checked by a golden test."
    success_criterion: s7
    status: met
    evidence: "TestWorkflowStatusKeepsItsOutput passes at 449a0795 for all six goldens, and the goldens of order-refunds and shop are unchanged from eceecd30; only the store-credit goldens were added."
  - criterion: "With older schemas loaded, agent-cli stops before reading a bundle and names the plugin to update, checked by an integration test."
    success_criterion: s8
    status: met
    evidence: "TestWorkflowStatusStopsOnSchemasThatLackAKey and TestOutdatedSchemasStopRunBeforeItListens pass at 449a0795."
  - criterion: "No workflow skill names a version-control command, checked by the repository check, the workflow runs a step in a directory without version control, and no changed skill drops beyond tolerance against its evaluation baseline under the pooled comparison of its with-skill runs."
    success_criterion: s9
    status: met
    evidence: "plugin-workflow:ci-check passes at 449a0795, 136 tasks, with no version-control command in 132 files; the plain-directory step does not stop; agent-eval baseline compare passes for every skill changed after eceecd30: recording-handoff against its baseline of the text at d97e87d9 (lower bound -0.0863), settling-questions against 623fbecf (-0.0550), validating-work-item with five halves (-0.0885) and preparing-delivery (-0.0244); no SKILL.md changed, so the other pairs keep their passes."
  - criterion: "axe-core finds no violation on the overview and one page of each type on Linux, and the platform team's dated review of the remaining WCAG 2.2 AA criteria is cited in the close-out."
    success_criterion: s10
    status: met
    evidence: "agent-cli-go:ci-e2e passes 12 of 12 at 449a0795 with axe-core in light and dark; human:deorder of team platform reviewed the keyboard paths, the focus order, the link text and both color themes on 2026-11-26 with the result pass."
  - criterion: "A bundle that no run writes to shows no run-in-progress mark when the viewer opens it, and a write to a document of a bundle while the viewer runs shows the mark until a newer log entry appears, checked by unit tests over sequences of reads and an integration test of the server."
    success_criterion: s11
    status: met
    evidence: "The fold tests of the Snapshot and TestTheViewerMarksARunInProgressFromAWrittenDocumentUntilANewerLogEntry pass at 449a0795, and a live workflow serve of plans/workflow-view shows no run-in-progress mark on the overview."
  - criterion: "A failed or blocked criterion that a settled, verified decision accepts is left out of the attention list and shows as accepted beside its failed result on the viewer's pages and in `agent-cli workflow status`, an acceptance that names a missing work item or criterion is a finding of both checkers, and status prints the same text and JSON as before for bundles without an acceptance, checked by unit tests, a parity mutation case and golden tests."
    success_criterion: s12
    status: met
    evidence: "TestAcceptedCriteria, TestTheAttentionListLeavesOutAnAcceptedCriterion, TestAnAcceptedCriterionShowsAsAcceptedBesideItsFailedResult, TestStatusListsTheAcceptedCriteriaOfAnItem and five parity mutation cases pass at 449a0795; agent-cli workflow status prints accepted c2 for work/skill-eval-baselines-g2wf, and the pages show fail, accepted with the overview saying Nothing needs you now."
  - criterion: "Every verdict in an evaluation fixture holds its worktree hash as text, every other fixture finding stays as before apart from the missing generated file that an integer hash hid, and the output baselines of the skills whose fixtures changed are recorded again and pass the pooled comparison within tolerance, checked by `plan-bundle.py validate` over every fixture and `agent-eval baseline compare`."
    success_criterion: s13
    status: met
    evidence: "No fixture verdict holds an all-digit worktree_hash, the fixture findings differ only as stated, the four output baselines recorded in 534dfead carry the digest of the final skill text, agent-eval baseline compare passes for all four (lowest bound -0.0885 for validating-work-item over five halves), and the runs cost 36.68 of the approved 50 US dollars; the verdict of work/fixture-hashes-43sa passes all three criteria."
blockers:
  - name: publication
    kind: human-gate
    owner: human:deorder
    gates:
      - the release of the viewer and of the skills
register: []
seeds:
  - title: Plain-directory records
  - title: Accessibility of the accepted state
  - title: Double flag error
  - title: Run mark of a family
sources:
  - id: parity
    resource: xonovex-platform@7b39ab8d:packages/library/shared-workflow-go/internal/parity/mutations_integration_test.go
    title: Parity mutation cases
  - id: pages
    resource: xonovex-platform@7b39ab8d:packages/tooling/cli/agent-cli-go/test/integration/pages_test.go
    title: Page crawl integration test
  - id: serve
    resource: xonovex-platform@7b39ab8d:packages/tooling/cli/agent-cli-go/test/integration/serve_test.go
    title: Server integration tests
  - id: proof
    resource: xonovex-platform@7b39ab8d:packages/tooling/cli/agent-cli-go/internal/workflow/pages/proof_test.go
    title: Proof display test
  - id: treecheck
    resource: xonovex-platform@7b39ab8d:packages/tooling/cli/agent-cli-go/internal/workflow/treecheck/git/git_integration_test.go
    title: Tree check integration test
  - id: status
    resource: xonovex-platform@7b39ab8d:packages/tooling/cli/agent-cli-go/test/integration/workflow_test.go
    title: Status golden and schema tests
  - id: axe
    resource: xonovex-platform@7b39ab8d:packages/tooling/cli/agent-cli-go/test/specs/e2e/accessibility.test.ts
    title: Accessibility gate
  - id: running
    resource: xonovex-platform@7b39ab8d:packages/tooling/cli/agent-cli-go/internal/workflow/snapshot/run.go
    title: Run-in-progress rule of the Snapshot
  - id: accepted
    resource: xonovex-platform@7b39ab8d:packages/library/shared-workflow-go/pkg/progress/progress.go
    title: Accepted criteria of the progress
  - id: fixtures
    resource: xonovex-platform@7b39ab8d:plans/workflow-view/verdicts/fixture-hashes-43sa.md
    title: Verdict for the quoted fixture hashes
  - id: prechange
    resource: xonovex-platform@7b39ab8d:plans/workflow-view/evaluations/pre-change/output-recording-handoff.json
    title: Baseline of the recording-handoff text at d97e87d9
---

# Independence

The assessment ran in a fresh read-only context that implemented none of the work, at 449a0795 with tree 96403bf4 before and after its checks, and again at adb8c9bc for s9 and s13 after more evaluation halves. The lead ran the slow gates at 449a0795 and re-ran every pooled comparison behind s9 and s13; the assessor ran the uncached ci-check of shared-workflow-go, agent-cli-go and plugin-workflow (217 tasks, no failure), the Go tests with -count=1 and a live `workflow serve`. From 449a0795 to 7b39ab8d only files under `plans/workflow-view` changed.

# Status

The plan is met: all thirteen success criteria are met and evidenced at 449a0795, and the code is the same at 7b39ab8d. The record replaces the close-out of e92ac56d, which held eleven criteria and two register entries; both entries are settled and delivered as s12 and s13. Nothing in the criteria waits; what decides the release is publication: 17 commits on local main are not pushed, and a release goes only through the reviewed version-packages pull request.

## Met and evidenced

| Criterion                                                                                                                       | Evidence                                                                                                                                                                                                                                                                         |
| ------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Every bundle validates, on-purpose fixtures keep their findings apart from the hidden missing file, and the parity suite passes | `plan-bundle.py validate --format json` over all 85 bundle directories at 449a0795 against 1587dd3f and 49581c7c; `npx moon run shared-workflow-go:ci-integration --force`, 7 tasks, 81 bundles compared[^parity]                                                                |
| `workflow serve` answers every page with 200 and a findings page for a bundle that was never valid                              | `npx moon run agent-cli-go:ci-integration --force` in `nix develop`, the crawl of 85 valid bundles and the never-valid bundle test[^pages]                                                                                                                                       |
| Requests from other origins or without the session are refused, the token stays hidden, no bundle script runs                   | The admission, referrer and inert-file tests in ci-integration, `agent-cli-go:ci-e2e` 12 of 12, and 403 from a live server for a request without the cookie and a cross-site request[^serve]                                                                                     |
| A change reaches an open page within two seconds on Linux                                                                       | The serve test reports 122.55 ms; the code is unchanged from eceecd30, and the slow-gate results are in the verdicts of work/change-detection-wga3 and work/workflow-serve-t6to[^serve]                                                                                          |
| No self-checked, failing, changed or uncheckable verdict shows as proven                                                        | `TestOnlyAnIndependentPassingVerdictThatMatchesItsWorkShowsAsProven` in `agent-cli-go:ci-check`, uncached; an accepted failure is not counted as proven[^proof]                                                                                                                  |
| A tree check leaves the repository unchanged                                                                                    | `TestACheckOfAChangedWorktreeWritesNothingToTheRepository` in ci-integration[^treecheck]                                                                                                                                                                                         |
| `workflow status` keeps its text and JSON                                                                                       | The golden test passes for six goldens, and the goldens of order-refunds and shop are unchanged from eceecd30[^status]                                                                                                                                                           |
| Older schemas stop agent-cli and name the plugin                                                                                | `TestWorkflowStatusStopsOnSchemasThatLackAKey` in ci-integration[^status]                                                                                                                                                                                                        |
| No version-control command in the skills, a step runs without version control, no drop under the pooled comparison              | `plugin-workflow:ci-check`, 136 tasks, 132 files; `agent-eval baseline compare` passes for each skill changed after eceecd30, recording-handoff against the baseline of its earlier text[^prechange], settling-questions, validating-work-item and preparing-delivery[^fixtures] |
| axe-core finds no violation, and the dated platform review is cited                                                             | `agent-cli-go:ci-e2e`, 12 of 12, axe-core with the WCAG 2.2 AA tags in light and dark[^axe]. Review: human:deorder, team platform, 2026-11-26, result pass, covering the keyboard paths, the focus order, the link text and both color themes                                    |
| A fresh bundle shows no run-in-progress mark, and a write shows it until a newer log entry                                      | The fold tests of the Snapshot and `TestTheViewerMarksARunInProgressFromAWrittenDocumentUntilANewerLogEntry`; a live server shows no mark on the overview of plans/workflow-view[^running]                                                                                       |
| An accepted criterion leaves the attention list and shows as accepted, a wrong acceptance is a finding, status keeps its output | The unit tests of the progress, the Snapshot and the pages, five parity mutation cases and the status goldens; `workflow status` prints `accepted c2` for work/skill-eval-baselines-g2wf[^accepted]                                                                              |
| Fixture hashes are text, other fixture findings stay, and the changed baselines are recorded again and pass                     | `rg` finds no all-digit `worktree_hash`; four baselines in 534dfead with the digest of the final text; `agent-eval baseline compare` passes for all four; 36.68 of the approved 50 US dollars[^fixtures]                                                                         |

## Gated

None.

## Open

None.

# Integration

- Schemas, checkers and library: the `accepts` key is in the decision schema, plan-bundle.py, the Go checker and the key contract of the library, and `TestTheSchemasDefineEveryKeyTheLibraryReads` passes.
- Library, status and viewer: status and the pages agree on the accepted criterion of work/skill-eval-baselines-g2wf; the withdrawn acceptance of work/fixture-hashes-43sa shows nowhere, and its successor decision accepts nothing.
- Verdicts and delivered commits: the change hash of each verdict of 2026-11-27 equals the patch-id of its commit on main, among them 2e0c750e for b8d1cf76 and 4ea71b8b for 48571831.
- Fixtures and parity: the stage record holds the six bundles that yield a model once their hash is text, and the stage test compares 79 bundles.
- Skill text and baselines: the typed acceptances changed the references of recording-handoff and settling-questions, and the fixture change touched preparing-delivery and validating-work-item; each is compared with a baseline of the text before its change, or of the final text where its fixtures changed.
- Coverage: every success criterion has a work item that covers it.

# Blockers and gates

One thing stops the change from reaching users. It is not code.

## Blocker 1: publication

- Kind: human gate
- Owner: human:deorder
- Gates: the release of the viewer and of the skills
- Detail: local main is 17 commits ahead of origin/main at e92ac56d. A direct push to main bypasses the pull-request rule, so the operator chooses the route; a release goes only through the reviewed version-packages pull request.

## No longer a blocker

- Register entry 1 of the previous close-out, fixtures without generated files: settled by decisions/fixtures-without-generated-files-svb6 and delivered by work/fixture-hashes-43sa in 48571831.
- Register entry 2, the record of an acceptance: settled by decisions/acceptance-on-a-decision-rtgt and delivered by work/typed-acceptances-cjkl in b8d1cf76.
- The failed pooled comparisons of validating-work-item and of the recording-handoff text after b8d1cf76: both pass with the halves the operator approved.

# Decision register

None. All active decisions of the bundle are settled and verified by human:deorder.

# Open points and residue

- work/skill-eval-baselines-g2wf c2 failed on the per-case costs of its caps; accepted by human:deorder as a typed acceptance in decisions/baselines-failure-accepted-l3bv, so `workflow status` shows the item as failing 1 of 2 with c2 accepted.
- The slow gates ran on Linux only; accepted by human:deorder ('Accept Linux only') and settled by decisions/linux-slow-gates-mdi7.
- The approvals of the caps of 35 and 50 US dollars were given in the session before the runs, but their log entries were written after the runs, so the files do not show the order; owner human:deorder.
- The passes of validating-work-item and of the recording-handoff text rest on halves added after a bound failed, with no stopping rule set in advance; the four halves of the current recording-handoff text include the two that produced its new baseline; owner human:deorder.
- The review of s10 predates the accepted state of the pages, and axe-core checks only the pages of order-refunds; owner team platform, seed accessibility of the accepted state.
- The plain-directory cases fail as wholes in the evaluation runs; owner team platform, seed plain-directory records.
- A flag error of any agent-cli command prints two error lines, which predates the change; owner team platform, seed double flag error.
- The results of the voided evaluation halves, 1.79 of the 36.68 US dollars of this round, and the run results in general are in the ignored `.agent-eval/results/pooled/`; the baselines and the pre-change baseline of recording-handoff are in the bundle.

# Follow-up seeds

| Seed                                | Start | Gated on                            | Independent of                      |
| ----------------------------------- | ----- | ----------------------------------- | ----------------------------------- |
| Plain-directory records             | now   | paid runs approved by human:deorder | all others                          |
| Accessibility of the accepted state | now   | nothing                             | all others                          |
| Double flag error                   | now   | nothing                             | all others                          |
| Run mark of a family                | now   | nothing                             | accessibility of the accepted state |

## Plain-directory records

- Objective: implementing-work-item and validating-work-item write complete notes and verdicts in a directory without version control.
- Why it exists: the plain-directory cases fail as wholes in the pooled runs.
- Start: now

### Current state, evidenced

In `.agent-eval/results/pooled/rebase-43sa/current/`, the validating-work-item case `a-directory-without-version-control-records-none` passes 30 of 45 trials over five halves.

### What is open

- Should notes in a plain directory name it as `worktree`?
- Should the fixture of validating-work-item use a criterion a read-only session can check?

### Known traps

- Any fixture or prompt change voids the output baseline of its skill.

### Success criteria sketch

- Both cases pass in six runs, checked by `agent-eval output --with-skill-only` and `baseline compare`.

### Validation

`agent-eval output <skill> --with-skill-only --runs 3` twice, then `agent-eval baseline compare`.

### Gated on

Paid runs approved by human:deorder.

### Skills to consult

evaluating-skills, authoring-skills

## Accessibility of the accepted state

- Objective: the pages that show an accepted criterion pass the accessibility gate and the dated review.
- Why it exists: axe-core checks only the pages of order-refunds, which hold no acceptance, and the review of 2026-11-26 predates the accepted state.
- Start: now

### Current state, evidenced

The accessibility gate lists the pages of order-refunds only; the store-credit fixture holds the accepted work item, verdict and decision pages.

### What is open

- Which store-credit pages join the page list?

### Known traps

- The gate runs in light and dark, so each new page is checked twice.

### Success criteria sketch

- axe-core finds no violation on the accepted work item, verdict and decision pages, and a dated review covers the accepted marks.

### Validation

`npx moon run agent-cli-go:ci-e2e --force`, and a review by team platform.

### Gated on

Nothing.

### Skills to consult

assuring-accessibility

## Double flag error

- Objective: a flag error of agent-cli prints one error line.
- Why it exists: the double message, which predates the change.
- Start: now

### Current state, evidenced

`agent-cli workflow status --bogus` prints "Error: unknown flag" and "[ERROR] unknown flag" with exit 1.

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
- Why it exists: only member pages show the mark; no criterion asks for it.
- Start: now

### Current state, evidenced

The layout template shows the mark on the pages of a bundle; the family page has no mark.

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
- The paid runs themselves beyond their recorded results and digests.
- The trigger baselines of recording-handoff and settling-questions after their reference edits: no SKILL.md changed, and the trigger plans do not include the reference files.
- The viewer pages after the withdrawal of the acceptance of work/fixture-hashes-43sa: only status was checked.
- The manual WCAG review: a human review, cited from the operator.
- The release and marketplace manifests: outside the plan's criteria.

[^parity]: Parity mutation cases

[^pages]: Page crawl integration test

[^serve]: Server integration tests

[^proof]: Proof display test

[^treecheck]: Tree check integration test

[^status]: Status golden and schema tests

[^axe]: Accessibility gate

[^running]: Run-in-progress rule of the Snapshot

[^accepted]: Accepted criteria of the progress

[^fixtures]: Verdict for the quoted fixture hashes

[^prechange]: Baseline of the recording-handoff text at d97e87d9
