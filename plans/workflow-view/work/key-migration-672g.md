---
type: Workflow Work Item
schema: workflow/work-item/1
title: Key migration of the bundles in this repository
description: Every bundle in this repository gains the new keys under the unchanged schemas, in revertible key-only commits.
generated: {by: defining-work-items/7.0.0, at: 2026-11-26T01:03:34Z}
verified: {by: human:deorder, at: 2026-11-26T01:03:34Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
decisions:
  - decisions/key-set-restated-np4y
  - decisions/key-migrations-76c4
  - decisions/migrate-before-baseline-k3ms
  - decisions/marketplace-preview-whla
criteria:
  - id: c1
    text: "Every bundle in this repository holds the keys of decision key-set-restated-np4y that apply to it, with no body and no existing key changed."
    verification: "git diff of each migration commit shows only added frontmatter lines."
  - id: c2
    text: "Every bundle reports exactly the findings it reported before the migration under the unchanged schemas."
    verification: "Run plan-bundle.py validate --format json on every bundle before and after the migration and compare the outputs."
  - id: c3
    text: "Each migration is its own commit, and each migrated bundle has one Update log entry that names it."
    verification: "Read git log of the migration commits and the log directory of each migrated bundle."
  - id: c4
    text: "Each migrated value matches its body, so success criteria equal the plan bullets, answers name the research question each decision settles, and findings and page corrections equal their numbered body entries."
    verification: "A reviewer of team platform compares each added key with its body section."
---

# Objective

The bundles in this repository hold the new keys before any schema or skill changes, so the evaluation baselines run on the same inputs as the later comparison.
