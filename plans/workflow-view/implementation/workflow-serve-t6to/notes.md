---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the workflow server
description: agent-cli workflow serve shows a live view of a bundle or family on the loopback address to the browser of its one-time token, with server-sent events, a tree-check request and inert diagram files, in commit a6a0db64.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T22:54:03Z}
work: work/workflow-serve-t6to
worktree: ../xonovex-platform-feature-workflow-serve-t6to
branch: xonovex-platform/feature/workflow-serve-t6to
tasks:
  - id: session
    concern: instance session
    summary: Added the session of one server instance, a one-time token redeemed for an HttpOnly, SameSite=Strict cookie named after the port, and the handler that refuses another Host, a Sec-Fetch-Site other than same-origin or none, a request without the cookie and every method but GET.
  - id: live
    concern: live view and tree check
    summary: Added the live state that reads the Snapshot again on each change the detector reports and pushes one server-sent event for each version a page does not show, and the GET request that runs the tree check and redirects to a local path.
  - id: files
    concern: inert files
    summary: Added the diagram responses, regular direct children of a diagrams directory only, checked with Lstat, each with the sandbox policy, nosniff and an attachment header.
  - id: wiring
    concern: command and shell
    summary: Added the command workflow serve, wired the detector with the platform of the host and the git tree-check adapter in the composition root, a minimal overview page as the seam for the viewer pages, and Playwright's headless Chromium to the Linux development shell for the browser test.
  - id: titled-refusal
    concern: refusal document
    summary: Gave a refused request a minimal HTML document with a title and a language and nothing beyond the status text, in commit d3091330.
decision_notes:
  - decision: decisions/instance-session-rrra
    location: packages/tooling/cli/agent-cli-go/internal/workflow/serve/session.go:59
    note: The cookie name holds the port, so two instances on one host keep separate cookies and neither admits the browser of the other.
  - decision: decisions/inert-files-jefx
    location: packages/tooling/cli/agent-cli-go/internal/workflow/serve/files.go:19
    note: A sandbox without allow-scripts gives a directly opened SVG an opaque origin where no script runs, and the attachment header keeps it out of the viewer's origin.
  - decision: decisions/web-viewer-only-uffo
    location: packages/tooling/cli/agent-cli-go/internal/workflow/serve/serve.go:29
    note: The server listens on the IPv4 loopback address only and prints the URL alone on stdout, so the person opens it in the browser.
  - decision: decisions/isolated-tree-check-jwsu
    location: packages/tooling/cli/agent-cli-go/internal/workflow/serve/handler.go:160
    note: A check runs only on a GET from the admitted browser and answers with a redirect to a local path, so a check is a read and never a form.
checks:
  - command: npx moon run agent-cli-go:ci-check --force
    result: passed, 63 tasks
  - command: PLAYWRIGHT_BROWSERS_PATH=<the browser path of nix/browser.nix> npx moon run agent-cli-go:ci-integration --force
    result: passed, 2 tasks, the event 123 milliseconds after the change on Linux
  - command: npx moon run :ci-check --affected (the pre-commit check, which covers every project because the flake changed)
    result: passed
  - command: removal of each of 20 security rules in turn
    result: a unit test failed for each removal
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
    result: met
---

# Summary

A person opens a live view of a bundle or a family in the browser without publishing anything; the pages themselves belong to work/viewer-pages-uakt. The slow gate ran on Linux only, as the operator accepted the Linux run in place of the run on macOS ("Accept Linux only"). Choices that no decision covered: the routes of the server are under `/_/` and every other path is a page; every response sets Cache-Control no-store and nosniff, and pages set a policy that loads scripts, styles and images from the server only; a refusal is 403, or 405 with `Allow: GET` for a method, with only the status text; the page and the event stream share a version counter; only the media types svg, png, puml and dot are served; and the development shell holds the headless-shell Chromium of Playwright, about 450 megabytes, on Linux only.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                              | State |
| --------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----- |
| `c1`      | `TestWorkflowServeListensOnlyOnTheLoopbackAddressAndPrintsAOneTimeToken` dials 127.0.0.1, is refused on ::1 and every other interface, and finds one listening socket | met   |
| `c2`      | `TestWorkflowServeAdmitsOnlyTheBrowserOfEachInstance` against two instances                                                                                           | met   |
| `c3`      | `TestAChangeInAFamilyOfTwentyBundlesReachesAnOpenPageWithinTwoSeconds` on Linux; macOS accepted as not run                                                            | met   |
| `c4`      | `TestEveryResponseOfTheViewerSendsNoReferrerAndAGetAnswersATreeCheck`                                                                                                 | met   |
| `c5`      | `TestOnlyARegularFileInTheDiagramsDirectoryIsServedAndItIsServedInert` and `TestAScriptInADiagramThatIsOpenedDirectlyDoesNotRun` in headless Chromium                 | met   |
