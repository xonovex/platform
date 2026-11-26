---
type: Workflow Decision
schema: workflow/decision/1
title: Watching proven by manual slow gates
description: Linux and macOS watch for changes and Windows polls, and the integration tests run as manual slow gates on Linux and macOS with their results in the verdicts, with no CI job added.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T00:19:58Z}
verified: {by: human:deorder, at: 2026-11-26T00:19:58Z}
state: settled
status: deprecated
superseded_by: decisions/linux-slow-gates-mdi7
depends_on:
  - decisions/change-detection-pwxh
supersedes:
  - decisions/watch-platforms-njnv
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-two-terg.md
    title: Viewer plan, round two
  - id: ci
    resource: xonovex-platform@d9fe8af9:.github/workflows/ci.yml
    title: CI workflow
answers:
  - research: research/whole-bundle-view-4hki
    question: change-detection
---

# Decision

When `agent-cli workflow serve` runs on Linux or macOS, it shall detect changes with the watching adapter, and on Windows only with the polling adapter, which polls once a second wherever it runs; the integration tests of `shared-workflow-go` and `agent-cli-go`, including the watching tests and the update bound on a family of twenty bundles, shall run as manual slow gates in the Nix shell on Linux and on macOS, with their results recorded in the verdicts of the work items, and this change shall add no CI job.

# Reason

The superseded decision claimed integration tests in CI on Linux and a macOS job, but the only CI job runs `:ci-check` and every `ci-integration` task is set not to run in CI;[^ci][^critique] the operator chose to keep the repository's rule that slow gates run by hand once the change is implemented, so the proof is a recorded run on each platform rather than a continuous job.

# Options considered

| Option                                                                    | Gains                                       | Costs                                                                                           |
| ------------------------------------------------------------------------- | ------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| B. Manual slow gates on Linux and macOS, results in the verdicts (chosen) | No CI change; follows the current gate rule | The macOS run needs a Mac at hand; a later regression is caught only when someone runs the gate |
| A. A CI integration job on Linux and macOS for the two projects           | The claims keep holding after delivery      | Longer CI runs; Python in the CI shell                                                          |
| C. Every project's integration tasks in CI                                | The widest coverage                         | Unrelated slow tests and tools the CI shell may lack                                            |

[^critique]: Viewer plan, round two, findings 4 and 32

[^ci]: CI workflow, lines 30 and 57
