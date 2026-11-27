---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the viewer pages
description: Every concept has a page, bodies render no raw HTML, the pages pass axe-core in light and dark, each item page shows its tree check, and the close-out cites the platform review; all five criteria pass at the delivered commit 949c0b01.
generated: {by: validating-work-item/7.0.0, at: 2026-11-27T11:21:29Z}
work: work/viewer-pages-uakt
worktree_hash: b95cea2ddc109eb0ab3cfdffd55cd18417166610
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "nix develop --offline --command npx moon run agent-cli-go:ci-check agent-cli-go:ci-integration agent-cli-go:ci-e2e --force in a detached worktree at 949c0b01 completes 67 tasks; TestEveryDocumentOfEveryBundleHasALinkedPageWithThePolicyOfAPage crawls plans/workflow-view, order-refunds and the shop family with status 200 on every page, and TestABundleThatWasNeverValidHasOnlyItsFindingsPage gets the findings page."
  - criterion: c2
    result: pass
    evidence: "go test -count=1 -v ./internal/workflow/pages/... ./internal/workflow/serve/... at 949c0b01 gives 67 passes and no failure, among them TestNoBodyRendersRawHTMLOrAScriptAndEveryLinkToAnotherSiteSendsNoReferrer, TestADiagramIsAnImageOfTheBundleOrTheHintToFetchIt and the Content-Security-Policy assertions of serve/handler_test.go."
  - criterion: c3
    result: pass
    evidence: "agent-cli-go:ci-e2e at 949c0b01 passes 4 of 4 tests of test/specs/e2e/accessibility.test.ts: axe-core with the WCAG 2.2 AA tags in the Chromium of the Nix shell finds no violation on the overview, every list page and one page of each type, in light and dark."
  - criterion: c4
    result: pass
    evidence: "TestEachItemPageShowsItsTreeCheckWithTheTimeAndOffersANewCheck passes at 949c0b01, and tree-checks.golden holds matches, differs, delivered in a commit, not provable, not checkable, worktree elsewhere and not checked, each with its time and the link that starts a new check."
  - criterion: c5
    result: pass
    evidence: "plans/workflow-view/close-out.md at c2819e9e cites the review in the evidence of s10 and in its table: human:deorder of team platform reviewed the keyboard paths, the focus order, the link text and both color themes on 2026-11-26 with the result pass; log/2026-11-27-validating-work-package-2dpe records the operator's statement."
change_hash: 82fb28bf788d9b6446e3b8ce348cca15ce86a9ac
change_hash_method: git
---

# Result

All five criteria pass at the delivered commit 949c0b01 on Linux. This verdict replaces the verdict of 2026-11-26, which held c5 blocked until the close-out cited the review.

# Criteria

## c1

- Command: the page crawl and the never-valid bundle test in ci-integration.
- Observed: every page reached answers 200 with the policy of a page, and a broken bundle shows only its findings page.
- Limits: at 949c0b01 the crawl covers plans/workflow-view and the two fixtures; the crawl of every bundle and family of the repository came with commit 370173f7 and passes at dd3b7d2a over 78 valid bundles, as the close-out records.

## c2

- Command: the unit tests of the pages and the server.
- Observed: no raw HTML, script or inline style in any body, every outward link without a referrer, images only from the bundle, and the restrictive policy on every response.
- Limits: the golden files were not read by hand beyond the tree-check file.

## c3

- Command: the accessibility gate in the Nix shell.
- Observed: no violation in either color scheme.
- Limits: Linux only; the later commit 2c5a729a added the delivery, close-out, findings and refusal pages to the gate.

## c4

- Command: the tree-check page test with fake results.
- Observed: every state with its time and the link.
- Limits: the golden file matches exact text.

## c5

- Command: a read of the close-out and its log entry.
- Observed: the reviewer, the date, the result and the four areas the criterion lists.
- Limits: the review rests on the operator's statement in the session; the verification asks only for the citation.

# Could not check

- macOS and Windows.
- The manual review itself.
