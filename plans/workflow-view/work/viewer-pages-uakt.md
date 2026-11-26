---
type: Workflow Work Item
schema: workflow/work-item/1
title: Viewer pages
description: The server renders the overview, a page per type, a page per document, a family page and a findings page from the Snapshot.
generated: {by: defining-work-items/7.0.0, at: 2026-11-26T01:03:34Z}
verified: {by: human:deorder, at: 2026-11-26T01:03:34Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/workflow-serve-t6to
  - work/tree-check-port-3txn
decisions:
  - decisions/representation-rnat
  - decisions/web-pages-epb2
  - decisions/typed-facts-rule-loqf
  - decisions/typed-roadmap-765n
  - decisions/accessibility-chromium-giwe
  - decisions/instance-session-rrra
  - decisions/inert-files-jefx
  - decisions/change-proof-fp4h
  - decisions/unserved-operations-rfr2
  - decisions/invalid-bundle-mlma
criteria:
  - id: c1
    text: "Every concept of every valid bundle in this repository and of the fixture family has a page that the server answers with status 200, and a bundle that was never valid gets a findings page."
    verification: "An integration test that requests every page of every bundle."
  - id: c2
    text: "Raw HTML in a body is not rendered, diagrams are served only as images or as a hint to run git lfs pull, links to other sites carry rel noreferrer, and every page carries a restrictive Content Security Policy."
    verification: "Golden HTML tests and a test of the response headers."
  - id: c3
    text: "axe-core in headless Chromium from the Nix shell finds no violation on the overview and one page of each type."
    verification: "The accessibility slow gate on Linux."
  - id: c4
    text: "Each item page offers a tree check and shows matches, differs, delivered in a commit, not provable, not checkable, worktree elsewhere or not checked with the time of the check."
    verification: "Golden HTML tests with fake tree-check results."
  - id: c5
    text: "Team platform has reviewed the keyboard paths, focus order, link text and both color themes, and the reviewer, the date and the result are given to validating-work-package for the close-out."
    verification: "The close-out of this change cites the review with its reviewer and date."
skills_to_consult:
  - assuring-accessibility
---

# Objective

A person reads the status, the history and every document of a bundle or family in the browser.
