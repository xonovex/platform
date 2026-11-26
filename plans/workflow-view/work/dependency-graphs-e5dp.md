---
type: Workflow Work Item
schema: workflow/work-item/1
title: Dependency graphs
description: The work page and the family page draw their dependencies as inline SVG laid out in Go, each with an equivalent text list.
generated: {by: defining-work-items/7.0.0, at: 2026-11-26T01:03:34Z}
verified: {by: human:deorder, at: 2026-11-26T01:03:34Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/viewer-pages-uakt
decisions:
  - decisions/web-pages-epb2
  - decisions/typed-roadmap-765n
  - decisions/accessibility-chromium-giwe
criteria:
  - id: c1
    text: "Every dependency edge of the work items and of a family's roadmap appears once in the drawn graph, with each node labelled by its title and status."
    verification: "Golden SVG tests over fixture bundles and the fixture family."
  - id: c2
    text: "Every graph has an equivalent text list of its nodes and edges on the same page."
    verification: "Golden HTML tests."
skills_to_consult:
  - assuring-accessibility
---

# Objective

A person sees which work and which changes wait on which, at a glance and without the picture.
