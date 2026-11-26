---
type: Workflow Work Item
schema: workflow/work-item/1
title: The workflow serve command
description: agent-cli workflow serve runs a loopback server with an instance session that pushes changes to open pages and keeps every file response inert.
generated: {by: defining-work-items/7.0.0, at: 2026-11-26T01:03:34Z}
verified: {by: human:deorder, at: 2026-11-26T01:03:34Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/cli-snapshot-oj2g
  - work/change-detection-wga3
decisions:
  - decisions/web-viewer-only-uffo
  - decisions/instance-session-rrra
  - decisions/inert-files-jefx
  - decisions/isolated-tree-check-jwsu
  - decisions/manual-slow-gates-lkqu
criteria:
  - id: c1
    text: "The server listens only on 127.0.0.1 and prints a URL with a one-time token."
    verification: "An integration test that starts the command and reads its output and listening address."
  - id: c2
    text: "The first request with the token sets an HttpOnly, SameSite=Strict cookie whose name holds the port and redirects to a URL without the token, and a request without that cookie, with another Host header, with a Sec-Fetch-Site other than same-origin or none, or with a method other than GET is refused, also when two instances run at once."
    verification: "An integration test with an HTTP client against two instances."
  - id: c3
    text: "A change to a file of a family of twenty bundles reaches an open page as a server-sent event within two seconds on Linux and on macOS."
    verification: "An integration test with an event-stream client on a generated family, run as a manual slow gate on Linux and on macOS."
  - id: c4
    text: "Every response sets Referrer-Policy no-referrer, and a tree check is answered for a GET request."
    verification: "An integration test of the response headers and the tree-check request."
  - id: c5
    text: "Only regular files inside a bundle's diagrams directory are served, without following links, each with the sandbox policy, nosniff and attachment headers, and a script inside an SVG opened directly does not run."
    verification: "An integration test of the file responses, and a headless Chromium test of a direct SVG request on Linux."
---

# Objective

A person opens a live view of a bundle or family in the browser without publishing anything or exposing the session to other pages.
