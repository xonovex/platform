---
type: Workflow Decision
schema: workflow/decision/1
title: Server-rendered HTML from Go
description: Pages are pure Go render functions from the Snapshot to HTML, with embedded CSS, a small script and a dependency graph laid out in Go.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T21:36:50Z}
verified: {by: human:deorder, at: 2026-11-25T21:36:50Z}
state: settled
depends_on:
  - decisions/web-delivery-gj26
  - decisions/derivation-placement-wigl
answers:
  - research: research/whole-bundle-view-4hki
    question: representation
---

# Decision

When the server answers a page request, it shall render the page with a pure Go function from the Snapshot to HTML through `html/template`, serve CSS and one small script without a framework from `go:embed`, use the script only for live refresh and keyboard navigation, and draw the dependency graph as inline SVG from a layout computed in Go.

# Reason

Rendering stays a pure function of the Snapshot, tested as golden HTML like the rest of the core, with no second toolchain and no JSON contract between two languages; the pages work without JavaScript apart from live refresh, which keeps the script surface of the local endpoint small. A bundle holds at most a few dozen items, so a layered graph layout written in Go needs no library.

# Options considered

| Option                                                 | Gains                                                                                | Costs                                                          |
| ------------------------------------------------------ | ------------------------------------------------------------------------------------ | -------------------------------------------------------------- |
| A. Server-rendered HTML from Go (chosen)               | One language; golden HTML tests; pages work without JavaScript; small script surface | Less client-side interaction; a graph layout to write          |
| B. A TypeScript single-page app embedded in the binary | Rich interaction and graph libraries                                                 | Two languages and builds; a JSON contract; JavaScript required |
| C. Go HTML plus htmx                                   | Partial updates without a single-page app                                            | A third-party script to pin; two rendering styles              |

# Holds either way

- The pages render only the Snapshot and read nothing else.
