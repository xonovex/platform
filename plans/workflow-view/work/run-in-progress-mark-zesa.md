---
type: Workflow Work Item
schema: workflow/work-item/1
title: A run in progress from the changes the server saw
description: The Snapshot marks a run in progress only after a bundle file changed between two reads of the server, so a fresh checkout shows no mark.
generated: {by: defining-work-items/7.0.0, at: 2026-11-27T11:35:51Z}
verified: {by: human:deorder, at: 2026-11-27T11:35:51Z}
status: stable
kind: work-item
team: platform
repository: xonovex-platform
readiness: ready
depends_on:
  - work/cli-snapshot-oj2g
  - work/workflow-serve-t6to
decisions:
  - decisions/run-in-progress-signal-3inw
  - decisions/follow-up-scope-lkvj
criteria:
  - id: c1
    text: "The first read of a bundle marks no run in progress, whatever its file times and its log."
    verification: "A unit test of the Snapshot that folds one read with files newer than the latest log entry, and one with no log entry, into an empty Snapshot."
  - id: c2
    text: "When a file other than a log entry, index.md or log.md changes between two reads after the latest log entry, the Snapshot marks a run in progress on that bundle only, keeps the mark on the reads that follow, and clears it when a newer log entry appears; a change of only a log entry, index.md or log.md marks none."
    verification: "Unit tests of the Snapshot over sequences of reads of a bundle and of a family with fake file times."
  - id: c3
    text: "`agent-cli workflow serve` on a fresh copy of a bundle shows no run-in-progress mark, shows it after a document of the bundle is written, and drops it after a newer log entry is written."
    verification: "An integration test of the server on a temporary copy of a fixture bundle, run as a slow gate in the Nix shell."
skills_to_consult:
  - applying-hexagonal-architecture
  - authoring-tests
---

# Objective

A reader of the viewer can trust the mark of a run in progress: it appears when something writes to the bundle while the viewer is open, and never because the files were checked out after their log.
