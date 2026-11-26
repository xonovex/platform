---
type: Workflow Decision
schema: workflow/decision/1
title: Accessibility proven on Linux with Chromium
description: axe-core runs in headless Chromium, added to the Nix shell on Linux only, as a Linux slow gate, beside the text equivalents of graphs and the platform team's review.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T00:31:07Z}
verified: {by: human:deorder, at: 2026-11-26T00:31:07Z}
state: settled
depends_on:
  - decisions/representation-rnat
  - decisions/web-pages-epb2
  - decisions/manual-slow-gates-lkqu
supersedes:
  - decisions/accessibility-proof-3ghk
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-two-terg.md
    title: Viewer plan, round two
  - id: flake
    resource: xonovex-platform@d9fe8af9:flake.nix
    title: Root flake
answers: []
---

# Decision

When the viewer's pages are checked for WCAG 2.2 AA, axe-core shall run in headless Chromium driven by Playwright, which the Nix module adds to the development shell on Linux systems only, against the served overview and one page of each type as a slow gate on Linux; every dependency graph shall have an equivalent text list on the same page; and team `platform` shall review once before close-out the criteria no tool can see (keyboard paths, focus order, link text and both color themes), with the result recorded in the close-out.

# Reason

The flake builds one shell for Linux and for aarch64-darwin, and in the locked nixpkgs Chromium and the Playwright browsers exist only for Linux, so an unconditional browser would break the macOS shell; axe-core's result depends on the HTML and the engine, not on the host, so one platform proves the pages.[^flake][^critique] The graph text lists and the review are kept from the superseded decision.

# Options considered

| Option                             | Gains                                                             | Costs                                                                |
| ---------------------------------- | ----------------------------------------------------------------- | -------------------------------------------------------------------- |
| A. Chromium on Linux only (chosen) | The best-supported axe-core path; the macOS shell stays unchanged | The gate cannot run on a Mac                                         |
| B. Firefox on every system         | Runs on either platform                                           | An unverified WebDriver setup on macOS; two platforms for one result |

[^critique]: Viewer plan, round two, finding 15

[^flake]: Root flake, lines 16 and 56 to 58
