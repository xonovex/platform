---
type: Workflow Decision
schema: workflow/decision/1
title: Inert file responses
description: The server serves only regular files inside a bundle's diagrams directory, with headers that keep any script inert, and explains a missing Git LFS file.
generated: {by: settling-questions/7.0.0, at: 2026-11-26T00:30:08Z}
verified: {by: human:deorder, at: 2026-11-26T00:30:08Z}
state: settled
depends_on:
  - decisions/instance-session-rrra
  - decisions/representation-rnat
sources:
  - id: critique
    resource: /critiques/viewer-plan-round-two-terg.md
    title: Viewer plan, round two
  - id: gitattributes
    resource: xonovex-platform@d9fe8af9:.gitattributes
    title: Git attributes
answers: []
---

# Decision

When the server answers a request for a file of a bundle, it shall serve only a regular file inside the bundle's `diagrams/` directory without following a link, with `Content-Security-Policy: default-src 'none'; sandbox`, `X-Content-Type-Options: nosniff` and `Content-Disposition: attachment` on the response, and a page shall show "diagram not fetched; run git lfs pull" in place of a file that holds a Git LFS pointer; a test shall open an SVG that holds a script directly and show that the script does not run.

# Reason

An image tag never runs an SVG's scripts, but a direct request returns the SVG as a document in the viewer's origin, where the page-level policy does not apply; headers make every file inert without parsing it, and SVG files are stored with Git LFS, so a checkout without their content holds pointer text.[^gitattributes][^critique]

# Options considered

| Option                                 | Gains                                                                                   | Costs                                      |
| -------------------------------------- | --------------------------------------------------------------------------------------- | ------------------------------------------ |
| A. Harden every file response (chosen) | No bundle file runs a script in the viewer's origin; a missing LFS file explains itself | A direct visit downloads the file          |
| B. Sanitize or convert the SVG         | A direct visit shows the image                                                          | A sanitizer or renderer with its own risks |
| C. Do not serve diagram files          | Nothing to secure                                                                       | Diagrams cannot be seen in the viewer      |

[^critique]: Viewer plan, round two, finding 31

[^gitattributes]: Git attributes, line 11
