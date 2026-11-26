---
type: Workflow Decision
schema: workflow/decision/1
title: Slow gates on Linux only
description: Linux and macOS watch for changes and Windows polls, and the integration tests run as manual slow gates on Linux only, with their results in the verdicts and no CI job added.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T22:48:13Z}
verified: {by: human:deorder, at: 2026-11-26T22:48:13Z}
state: settled
depends_on:
  - decisions/change-detection-pwxh
supersedes:
  - decisions/manual-slow-gates-lkqu
sources:
  - id: verdicts
    resource: xonovex-platform@120fad2b:plans/workflow-view/verdicts/workflow-serve-t6to.md
    title: Verdict for the workflow server
answers:
  - research: research/whole-bundle-view-4hki
    question: change-detection
---

# Decision

When `agent-cli workflow serve` runs on Linux or macOS, it shall detect changes with the watching adapter, and on Windows only with the polling adapter, which polls once a second wherever it runs; the integration tests of `shared-workflow-go` and `agent-cli-go`, including the watching tests and the update bound on a family of twenty bundles, shall run as manual slow gates in the Nix shell on Linux, with their results recorded in the verdicts of the work items, and this change shall add no CI job.

# Reason

The superseded decision also required a manual run on macOS, which needs a Mac at hand; the slow gates ran on Linux, where the event of the twenty-bundle family arrived within 130 milliseconds,[^verdicts] and the operator chose to prove the bound on Linux only and keep the watching adapter on macOS without a recorded run there.

# Options considered

| Option                                                     | Gains                                  | Costs                                                               |
| ---------------------------------------------------------- | -------------------------------------- | ------------------------------------------------------------------- |
| A. Manual slow gates on Linux only (chosen)                | No device needed; the proof exists now | The watching adapter on macOS runs without a recorded slow-gate run |
| B. Manual slow gates on Linux and macOS, as decided before | Both watching platforms proven         | Needs a Mac and a person; the change stays gated until then         |
| C. A CI job on macOS                                       | The claim keeps holding after delivery | A CI change that this change keeps out of scope                     |

[^verdicts]: Verdict for the workflow server, criterion c3
