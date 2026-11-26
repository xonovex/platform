---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the dependency graphs
description: The work page and the family page draw their dependencies as inline SVG from a layout computed in Go, with an equivalent text list on the same page, in commit 7e2ca2f8.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T22:10:03Z}
work: work/dependency-graphs-e5dp
worktree: ../xonovex-platform-feature-dependency-graphs-e5dp
branch: xonovex-platform/feature/dependency-graphs-e5dp
tasks:
  - id: layout
    concern: graph layout
    summary: Added a pure layout package that layers the nodes by longest path, reduces crossings by the mean position of the neighbors, aligns a dependent under its prerequisite and routes each edge once, in whole numbers and in a stable order.
  - id: render
    concern: graph and list rendering
    summary: Collected each graph once on the work page and the family page and rendered both the inline SVG and the text list of nodes and edges from it, with styles from the existing theme colors.
decision_notes:
  - decision: decisions/web-pages-epb2
    location: packages/tooling/cli/agent-cli-go/internal/workflow/pages/graph/graph.go:94
    note: The layout is computed in Go and holds no markup, so the pages package draws it as inline SVG with no script.
  - decision: decisions/accessibility-chromium-giwe
    location: packages/tooling/cli/agent-cli-go/internal/workflow/pages/dependencies.go:91
    note: One collected graph gives both the drawing and its text list, so the two cannot disagree.
  - decision: decisions/typed-roadmap-765n
    location: packages/tooling/cli/agent-cli-go/internal/workflow/pages/family.go:54
    note: The family graph takes its edges from the roadmap, and a family with no valid roadmap draws no graph, because its dependencies are unknown.
checks:
  - command: npx moon run agent-cli-go:ci-check --force
    result: passed, 63 tasks, the layout package at 100 percent coverage
  - command: PLAYWRIGHT_BROWSERS_PATH=<the browser path of nix/browser.nix> npx moon run agent-cli-go:ci-integration --force
    result: passed
  - command: PLAYWRIGHT_BROWSERS_PATH=<the browser path of nix/browser.nix> npx moon run agent-cli-go:ci-e2e
    result: passed, 4 of 4 tests, with a one-node graph added
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
---

# Summary

A person sees which work waits on which, on the work page of a bundle and on the page of a family, as a drawing and as a list. Choices that no decision covered: rows run from top to bottom and an arrow leads from an item to each item that depends on it, because the chains are deep (ten layers in this bundle); character widths come from a wide estimate, because the browser picks the font; the status word of a work item is its readiness until it has notes and then its stage, and the word of a family change is its furthest phase and status; the drawing holds the same rows as the table plus any dependency outside them; the SVG is an image named by its caption inside a frame that scrolls sideways and takes keyboard focus, and the links are in the list; and the layout also accepts a cycle so that it never fails.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                                                                                         | State |
| --------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----- |
| `c1`      | `graph/graph_test.go` and the golden SVG files under `testdata/golden/graphs/` count one path and one arrowhead for each edge and the title and status of each node, for the fixture bundles, the fixture family and this bundle | met   |
| `c2`      | the golden list files and the full-page goldens of the work, family and member pages                                                                                                                                             | met   |
