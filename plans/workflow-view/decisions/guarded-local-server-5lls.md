---
type: Workflow Decision
schema: workflow/decision/1
title: A live local server with a session cookie
description: agent-cli workflow serve serves the viewer live on the loopback interface, exchanges its one-time token for a session cookie and leaks no referrer.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T23:25:48Z}
verified: {by: human:deorder, at: 2026-11-25T23:25:48Z}
state: settled
status: deprecated
superseded_by: decisions/instance-session-rrra
depends_on:
  - decisions/web-viewer-only-uffo
  - decisions/isolated-tree-check-jwsu
supersedes:
  - decisions/web-delivery-gj26
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
answers:
  - research: research/whole-bundle-view-4hki
    question: view-home
---

# Decision

When a person runs `agent-cli workflow serve <bundle or family>`, the CLI shall listen on 127.0.0.1 on a random port and print a URL with a one-time token; the first request that carries the token shall set an `HttpOnly`, `SameSite=Strict` session cookie and redirect to the same page without the token; every later request shall need that cookie and a matching `Host` header and shall be a GET, a tree check included; every response shall set `Referrer-Policy: no-referrer` and every link to another site shall carry `rel="noreferrer"`; and the server shall push an update to an open page when a file of the bundle changes, and export no static copy.

# Reason

A token required in every URL stays in the browser's history and in shared links and leaks through the `Referer` header of every external link in a body written by an agent, which a Content Security Policy does not stop; a strict session cookie is never sent by another site, and since decision isolated-tree-check-jwsu a tree check changes nothing, so it stays a safe GET.[^critique] The loopback address, the random port, the `Host` check and the live updates are kept from the superseded decision.

# Options considered

| Option                                                     | Gains                                                                                                     | Costs                                                        |
| ---------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------ |
| A. Exchange the token for a cookie, keep GET only (chosen) | The token leaves the address bar after one request; no referrer leak; cross-site requests carry no cookie | A cookie and a redirect in the server                        |
| B. The token in every URL with no referrer                 | Smallest change                                                                                           | The token stays in history and in shared links               |
| C. A with the tree check as a POST                         | The strictest reading of side-effect rules                                                                | A second method and token for a request that changes nothing |

# Holds either way

- The viewer reads only and writes nothing to the bundle.

[^critique]: Viewer plan, round one, finding 11
