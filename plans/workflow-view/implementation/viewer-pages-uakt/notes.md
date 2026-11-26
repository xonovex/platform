---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the viewer pages
description: The workflow server renders the overview, a page for each type and each document, the family page and the findings page from the Snapshot, with an axe-core gate in headless Chromium, in commit 949c0b01.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T22:54:03Z}
work: work/viewer-pages-uakt
worktree: ../xonovex-platform-feature-viewer-pages-uakt
branch: xonovex-platform/feature/viewer-pages-uakt
tasks:
  - id: pages
    concern: page rendering
    summary: Added the pure renderer from the Snapshot to HTML through html/template with embedded templates and stylesheet, for the overview, the ten type pages, each document, the family and its members, and the findings page, with a light and a dark theme.
  - id: markdown
    concern: body rendering
    summary: Added the Markdown renderer on goldmark with raw HTML off, links to other sites marked noreferrer, unsafe schemes reduced to their text, images only from the diagrams of the bundle, and a git lfs pull hint for a pointer file.
  - id: checks
    concern: tree checks and banners
    summary: Showed the tree check of each item with its state and time and a link that starts a new check, and the out-of-date banner and the findings page of an invalid bundle.
  - id: accessibility
    concern: accessibility gate
    summary: Added an e2e gate that runs axe-core in the headless Chromium of the development shell on the overview, every type page, one document of each type and the family pages in both color schemes, and a pause control for live updates.
  - id: close-out-coverage
    concern: coverage of the criteria
    summary: Made the page crawl reach every bundle and family of the repository, added a fixture with a changed and an uncheckable verdict and a test that neither is proven, and added the delivery, close-out, findings, out-of-date and refusal pages to the axe-core gate, in commits 370173f7, 429ce359 and 2c5a729a.
decision_notes:
  - decision: decisions/representation-rnat
    location: packages/tooling/cli/agent-cli-go/internal/workflow/pages/markdown/markdown.go:80
    note: The engine has no unsafe option, so raw HTML in a body becomes a comment that says it was omitted.
  - decision: decisions/invalid-bundle-mlma
    location: packages/tooling/cli/agent-cli-go/internal/workflow/pages/pages.go:166
    note: An out-of-date bundle keeps its last valid pages under a banner with the time, the finding count and a link to its findings.
  - decision: decisions/unserved-operations-rfr2
    location: packages/tooling/cli/agent-cli-go/internal/workflow/pages/check.go:49
    note: A verdict without a hash method shows the freshness not checkable, never stale and never proven.
  - decision: decisions/typed-roadmap-765n
    location: packages/tooling/cli/agent-cli-go/internal/workflow/pages/family.go:60
    note: The family page takes the order of its changes from the roadmap and the state of each change from its own bundle.
  - decision: decisions/typed-facts-rule-loqf
    location: packages/tooling/cli/agent-cli-go/internal/workflow/pages/documents.go:170
    note: The heading outline of a body only navigates inside that document; facts come from the frontmatter.
checks:
  - command: npx moon run agent-cli-go:ci-check --force
    result: passed, 63 tasks
  - command: npx moon run agent-cli-go:ci-integration --force
    result: passed
  - command: PLAYWRIGHT_BROWSERS_PATH=<the browser path of nix/browser.nix> npx moon run agent-cli-go:ci-e2e
    result: passed, 4 of 4 tests
  - command: npx moon run :ci-check --affected (the pre-commit check)
    result: passed
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
  - criterion: c3
    result: met
  - criterion: c4
    result: met
  - criterion: c5
    result: not-checked
---

# Summary

A person reads the status, the history and every document of a bundle or a family in the browser. The drawn dependency graph and its text list belong to work/dependency-graphs-e5dp; the work and family pages hold the place for them and show the dependencies as text in their tables. Criterion c5 is the review by team platform and waits for it. Choices that no decision covered: a link of a scheme other than http, https or mailto keeps only its text; the pages package owns the stylesheet, which the server serves at `/_/style.css`; keyboard navigation is native, with a skip link and visible focus, and needs no script; the live script gained a pause control, as WCAG 2.2.2 asks of content that updates by itself; the URL of a document is its concept ID and a type page is its directory; only svg and png diagrams show as images and other files are offered as downloads; body headings move down one level; the last change of a document stands in for the age in state, because the Snapshot records no time of a state change; and playwright-core is held at exactly 1.64.1, the version of the browser in the locked nixpkgs, with the reason in `.ncurc.cjs`.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                                           | State       |
| --------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------- |
| `c1`      | `test/integration/pages_test.go` crawls every page of plans/workflow-view, a fixture bundle and the fixture family with status 200, and a broken copy shows only the findings page | met         |
| `c2`      | 25 golden files, a hostile body, the link and image checks of every document page, and the policy header of every crawled page                                                     | met         |
| `c3`      | `test/specs/e2e/accessibility.test.ts`: axe-core with no violation in light and dark                                                                                               | met         |
| `c4`      | `TestEachItemPageShowsItsTreeCheckWithTheTimeAndOffersANewCheck` and `tree-checks.golden`                                                                                          | met         |
| `c5`      | the review by team platform has not happened                                                                                                                                       | not-checked |
