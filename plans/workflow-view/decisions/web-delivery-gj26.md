---
type: Workflow Decision
schema: workflow/decision/1
title: A live local server
description: agent-cli workflow serve serves the viewer live on the loopback interface, guarded by a one-time token and a Host check.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T21:34:56Z}
verified: {by: human:deorder, at: 2026-11-25T21:34:56Z}
state: settled
status: deprecated
superseded_by: decisions/guarded-local-server-5lls
depends_on:
  - decisions/web-viewer-only-uffo
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
  - id: oshost
    resource: xonovex-platform@d9fe8af9:packages/library/shared-launch-go/pkg/oshost/oshost.go
    title: Operating-system host
answers:
  - research: research/whole-bundle-view-4hki
    question: view-home
---

# Decision

When a person runs `agent-cli workflow serve <bundle or family>`, the CLI shall listen on 127.0.0.1 on a random port, print a URL that carries a one-time token, answer only GET requests whose token and `Host` header match, and push an update to an open page when a file of the bundle changes; it shall export no static copy.

# Reason

The goal is to see the status and what is happening, which only a live page shows, and a page on the loopback interface publishes nothing. The host already offers `Listen`, so the server needs no new access to the machine.[^oshost] A local endpoint is reachable by every local program and, through DNS rebinding, by other sites in the same browser, so the token and the `Host` check are part of the decision.[^research]

# Options considered

| Option                        | Gains                                              | Costs                                                   |
| ----------------------------- | -------------------------------------------------- | ------------------------------------------------------- |
| A. Live local server (chosen) | Shows changes as they happen; nothing is published | A running process; a local endpoint to guard            |
| B. Static export              | No process or port; shareable                      | No live updates; a shared export can leak plan contents |
| C. Both from one renderer     | Live use and a shareable file                      | Two delivery paths and the export's publishing risk     |

# Holds either way

- The viewer reads only and writes nothing to the bundle.

[^oshost]: Operating-system host, line 123

[^research]: Whole-bundle view facts, section status-presentation
