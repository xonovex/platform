---
type: Workflow Work Item
schema: workflow/work-item/1
title: Change detection port
description: agent-cli learns of bundle changes through a port with a watching adapter on Linux and macOS and a polling adapter.
generated: {by: defining-work-items/7.0.0, at: 2026-11-26T01:03:34Z}
verified: {by: human:deorder, at: 2026-11-26T01:03:34Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/cli-snapshot-oj2g
decisions:
  - decisions/change-detection-pwxh
  - decisions/manual-slow-gates-lkqu
criteria:
  - id: c1
    text: "A file written in a new subdirectory of a bundle, or replaced by a rename, is reported within two seconds by the watching adapter on Linux and on macOS."
    verification: "npx moon run agent-cli-go:ci-integration as a manual slow gate on Linux and on macOS, with the results in the verdict."
  - id: c2
    text: "When watching fails, including at the system's watch or descriptor limit, the polling adapter takes over and reports the next change."
    verification: "A unit test with a failing watcher, and a slow-gate test on macOS with a family of twenty bundles."
  - id: c3
    text: "On Windows the server uses only the polling adapter, which polls once a second."
    verification: "A unit test of the adapter selection and the polling interval."
---

# Objective

The server knows when a bundle changed on every platform agent-cli ships for.
