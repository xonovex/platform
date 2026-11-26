---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the viewer pages
description: Every concept has a page, bodies render no raw HTML, the pages pass axe-core in light and dark, and each item page shows its tree check; c1 to c4 pass and c5 is blocked until team platform reviews the pages.
generated: {by: validating-work-item/7.0.0, at: 2026-11-26T21:58:11Z}
work: work/viewer-pages-uakt
worktree_hash: 4b021fb65443a12ddfc78191f0287ed6fa68e1f6
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "go test -tags integration -count=1 -run 'TestEveryDocument|TestABundleThat' ./test/integration/ in packages/tooling/cli/agent-cli-go passes for workflow-view, order-refunds and shop; a crawl of plans/workflow-view reached all 126 concept files with no status other than 200."
  - criterion: c2
    result: pass
    evidence: "TestNoBodyRendersRawHTMLOrAScriptAndEveryLinkToAnotherSiteSendsNoReferrer and hostile-decision.golden in packages/tooling/cli/agent-cli-go/internal/workflow/pages; a planted hostile body rendered raw HTML as omitted comments, a javascript link as text and an external link with rel noreferrer; all 136 pages carried one restrictive Content-Security-Policy."
  - criterion: c3
    result: pass
    evidence: "npx moon run agent-cli-go:ci-e2e --force: 4 of 4 tests, axe-core with the WCAG 2.2 AA tags finds no violation on the overview, every type page and a page of each type, in light and dark."
  - criterion: c4
    result: pass
    evidence: "TestEachItemPageShowsItsTreeCheckWithTheTimeAndOffersANewCheck with tree-checks.golden shows every state with the time of the check and the check link."
  - criterion: c5
    result: blocked
    evidence: "rg -il 'focus order|keyboard path|color theme' plans finds no review record, and no close-out exists."
change_hash: 82fb28bf788d9b6446e3b8ce348cca15ce86a9ac
change_hash_method: git
---

# Result

c1 to c4 pass at this tree on Linux. c5 is blocked: team platform has not reviewed the keyboard paths, the focus order, the link text and both color themes, and no close-out cites a review.

# Criteria

## c1

- Command: the two page integration tests, and a crawl of `agent-cli workflow serve plans/workflow-view` with curl.
- Observed: every concept file of the repository's one bundle and of the fixtures has a page with status 200; a broken copy shows only its findings page and its other pages answer 404.
- Limits: `plans/` holds one bundle and no family in this tree, so the family is the fixture family; a never-valid family member is covered only by a golden file.

## c2

- Command: the golden and unit tests, and a served copy of a fixture with a hostile body, a script in an SVG and a Git LFS pointer.
- Observed: raw HTML is omitted, an unsafe link keeps only its text, an external link carries rel noreferrer, an SVG shows as an image, a pointer shows the git lfs pull hint, and every page carries one restrictive policy.
- Limits: a non-image file in `diagrams/` is offered as an inert download, as decisions/inert-files-jefx says, which is neither an image nor a hint; a 404 page carries no page policy.

## c3

- Command: `npx moon run agent-cli-go:ci-e2e --force` with the browsers of the development shell.
- Observed: no violation on 19 pages of a bundle and 3 pages of a family, in both color schemes, and the color-contrast rule ran on each page.
- Limits: fixtures only; the out-of-date and findings pages are not checked with axe-core; axe-core sees only a part of WCAG.

## c4

- Command: the tree-check unit test and its golden file, and the item page of the served repository bundle.
- Observed: matches, differs, delivered in a commit, not provable, not checkable, worktree elsewhere and not checked, each with the time, and a link that starts a check.
- Limits: fake results; a real check through the page was not run here.

## c5

- Command: a search of `plans/` for a review record and for a close-out.
- Observed: none exists.
- Limits: the review is a person's check and the close-out of the package cites it.

# Could not check

- The review of c5, which needs team platform.
- macOS and Windows; the accessibility gate runs on Linux by design.
