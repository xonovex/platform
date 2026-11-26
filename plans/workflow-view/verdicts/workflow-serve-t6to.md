---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the workflow server
description: The server listens on the loopback address only, admits only the browser of each instance, delivers a change within two seconds on Linux, sends no referrer and answers a tree check on a GET, and serves diagrams inert; every criterion passes, with macOS not run as the operator accepted.
generated: {by: validating-work-item/7.0.0, at: 2026-11-26T21:42:23Z}
work: work/workflow-serve-t6to
worktree_hash: 85346380a52459dbe47872d1239eca31ab0017ec
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "go test -count=1 -tags=integration -v -run Serve ./test/integration/ in packages/tooling/cli/agent-cli-go passes TestWorkflowServeListensOnlyOnTheLoopbackAddressAndPrintsAOneTimeToken; a manual run printed one URL on 127.0.0.1 and ss -ltnp showed one listening socket there."
  - criterion: c2
    result: pass
    evidence: "TestWorkflowServeAdmitsOnlyTheBrowserOfEachInstance in packages/tooling/cli/agent-cli-go/test/integration/serve_test.go:194 against two instances, and curl probes: the cookie is HttpOnly and SameSite=Strict, another Host and a cross-site or same-site request get 403, every method but GET gets 405."
  - criterion: c3
    result: pass
    evidence: "TestAChangeInAFamilyOfTwentyBundlesReachesAnOpenPageWithinTwoSeconds in packages/tooling/cli/agent-cli-go/test/integration/serve_test.go:265 passes on Linux with the event 130 milliseconds after the change; the operator accepted the Linux run in place of the macOS run."
  - criterion: c4
    result: pass
    evidence: "TestEveryResponseOfTheViewerSendsNoReferrerAndAGetAnswersATreeCheck in packages/tooling/cli/agent-cli-go/test/integration/serve_test.go:332 passes; curl showed Referrer-Policy no-referrer on 303, 403, 200, 404 and 405 responses, and GET /_/check on plans/workflow-view answered 303."
  - criterion: c5
    result: pass
    evidence: "TestOnlyARegularFileInTheDiagramsDirectoryIsServedAndItIsServedInert and TestAScriptInADiagramThatIsOpenedDirectlyDoesNotRun in packages/tooling/cli/agent-cli-go/test/integration/serve_test.go:377-480 pass; a manual chrome-headless-shell run of a direct SVG with a script did not run it."
change_hash: 729d6d81cd8c1048f09443f100dc4d93e7c81753
change_hash_method: git
---

# Result

All five criteria pass at this tree on Linux. The macOS part of the slow gate of c3 did not run; the operator accepted the Linux run in its place ("Accept Linux only").

# Criteria

## c1

- Command: the integration test, and `agent-cli workflow serve` with `ss -ltnp`.
- Observed: one URL with a token of at least 40 characters on 127.0.0.1; ::1 and every other interface refuse the port; a second redemption of the token gets 403.
- Limits: the socket table check runs on Linux only.

## c2

- Command: the two-instance integration test and curl probes against one instance.
- Observed: two distinct cookies named after the port; the cookie or the secret of the other instance, another Host, cross-site and same-site requests get 403; POST, PUT, DELETE, PATCH, HEAD and OPTIONS get 405.
- Limits: a request without Sec-Fetch-Site is admitted; two instances by hand were not run.

## c3

- Command: the integration test on a family of 20 bundles with an event-stream client.
- Observed: the event came 130 milliseconds after an edit of a member's plan.
- Limits: Linux only; one run, not under load; an HTTP client and not a browser page.

## c4

- Command: the integration test and curl probes of the headers.
- Observed: no-referrer on all ten response kinds; a GET of the bundle and of the item check answers 303 to a local path, an unknown item 404, a POST 405.
- Limits: the correctness of the check result itself belongs to the tree-check port.

## c5

- Command: the integration tests, curl on a copy of a bundle, and chrome-headless-shell with --dump-dom.
- Observed: a regular direct child of diagrams has the sandbox policy, nosniff and an attachment header; a link, a nested file, a directory, an encoded parent path and a linked diagrams directory get 404; a control server without the headers runs the script and the viewer does not.
- Limits: Chromium only; the test does not separate the effect of each header; an image or object embedding in a page is not tested here.

# Could not check

- The macOS run of the slow gate of c3, accepted by the operator.
- Firefox and WebKit.
