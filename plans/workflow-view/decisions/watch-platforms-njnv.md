---
type: Workflow Decision
schema: workflow/decision/1
title: Watching on Linux and macOS, polling on Windows
description: The watch tests run on Linux and macOS in the Nix shell, Windows uses the polling adapter, polling runs once a second, and the update bound is tested on a family of twenty bundles.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:26:41Z}
verified: {by: human:deorder, at: 2026-11-25T23:26:41Z}
state: settled
status: deprecated
superseded_by: decisions/manual-slow-gates-lkqu
depends_on:
  - decisions/change-detection-pwxh
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
  - id: ci
    resource: xonovex-platform@d9fe8af9:.github/workflows/ci.yml
    title: CI workflow
answers:
  - research: research/whole-bundle-view-4hki
    question: change-detection
---

# Decision

When `agent-cli workflow serve` runs on Linux or macOS, it shall detect changes with the watching adapter, whose integration tests run in CI on Linux and on a macOS job, both in the Nix shell; when it runs on Windows, it shall use only the polling adapter, which unit tests cover; the polling adapter shall poll once a second wherever it runs; and the bound on how fast a change reaches an open page shall be tested on a family of twenty bundles.

# Reason

File watching behaves differently on each operating system, CI tests only Linux, and the Nix shell, the repository's only provider of build tools, runs on macOS but not on Windows; polling behaves the same everywhere and is testable without a real file system, and a re-read of a large family takes longer than one bundle, so the bound needs a stated size.[^ci][^critique]

# Options considered

| Option                                           | Gains                                                                            | Costs                                                                          |
| ------------------------------------------------ | -------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| A. Linux and macOS watch, Windows polls (chosen) | Every platform runs a tested path; no tool outside the Nix shell; a stated scale | A macOS CI job; Windows reacts within the polling interval                     |
| B. Linux only in CI                              | No new CI job                                                                    | Watching on macOS and Windows ships untested                                   |
| C. Polling everywhere                            | One fully testable path                                                          | Supersedes the change-detection decision; each interval walks the whole bundle |

[^critique]: Viewer plan, round one, finding 13

[^ci]: CI workflow, lines 28 to 30
