---
type: Workflow Decision
schema: workflow/decision/1
title: A live local server with an instance session
description: agent-cli workflow serve serves the viewer on the loopback interface, binds its session cookie to the instance, and refuses requests from any page but its own.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T00:26:00Z}
verified: {by: human:deorder, at: 2026-11-26T00:26:00Z}
state: settled
depends_on:
  - decisions/web-viewer-only-uffo
  - decisions/isolated-tree-check-jwsu
supersedes:
  - decisions/guarded-local-server-5lls
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-two-terg.md
    title: Viewer plan, round two
answers:
  - research: research/whole-bundle-view-4hki
    question: view-home
---

# Decision

When a person runs `agent-cli workflow serve <bundle or family>`, the CLI shall listen on 127.0.0.1 on a random port and print a URL with a one-time token; the first request that carries the token shall set an `HttpOnly`, `SameSite=Strict` session cookie whose name holds the port and whose value is a random secret held only in the instance's memory, and redirect to the same page without the token; every later request shall need that cookie, a matching `Host` header and a `Sec-Fetch-Site` of `same-origin` or `none` when the browser sends one, and shall be a GET, a tree check included; every response shall set `Referrer-Policy: no-referrer`, every link to another site shall carry `rel="noreferrer"`, and the server shall push an update to an open page when a file of the bundle changes and export no static copy; the server defends against other sites and other pages in the browser, not against local programs of the same user.

# Reason

Browsers scope cookies by host and not by port and count another port of 127.0.0.1 as the same site, so the superseded decision let a page on another local port use the session and let two instances overwrite each other's cookie;[^critique] a per-instance cookie and the fetch metadata close both gaps, and a local program of the same user can already read the printed URL, so stating the threat model keeps the guarantee honest.

# Options considered

| Option                                                                    | Gains                                                                        | Costs                                                                 |
| ------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| A. Instance cookie and fetch metadata with a stated threat model (chosen) | Other local ports and sites cannot use the session; instances do not collide | A browser without fetch metadata gets only the cookie and Host checks |
| B. A random `*.localhost` host per instance                               | Host-level cookie isolation                                                  | Resolution of `*.localhost` unverified on some systems                |
| C. Keep the superseded decision                                           | No change                                                                    | Other local pages can use the session; instances collide              |

# Holds either way

- The viewer reads only and writes nothing to the bundle.

[^critique]: Viewer plan, round two, finding 26
