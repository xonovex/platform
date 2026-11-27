---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the run-in-progress mark
description: The first read never marks a run, a change after the latest log entry marks only its bundle until a log entry at or after the newest change, and the server shows and drops the mark on a fresh copy; all three criteria pass at tree 65a73e4a45f4, delivered as commit 97d9abca.
generated: {by: validating-work-item/7.0.0, at: 2026-11-27T11:49:36Z}
work: work/run-in-progress-mark-zesa
worktree_hash: 65a73e4a45f4aabb93dd14417fb0bf711edaad62
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "go test -count=1 -v ./internal/workflow/snapshot/ in the worktree: TestTheFirstReadOfABundleMarksNoRunWhateverItsFileTimes folds a read with files an hour newer than the latest log entry and a read with no log entry into an empty Snapshot, and neither marks a run; removing the check of a previous read on a scratch copy makes it fail."
  - criterion: c2
    result: pass
    evidence: "Nine fold tests and TestSnapshotMarksARunInProgressWhenAFileChangesBetweenReads pass, over a change after the log entry, log, index.md and log.md changes, a removed file, the keep, the clear by a newer and by a same-second log entry, overlapping changes, a failing read and one member of a family; 10 of 11 mutations on a scratch copy fail a test, and the eleventh is equivalent."
  - criterion: c3
    result: pass
    evidence: "nix develop --offline --command npx moon run agent-cli-go:ci-integration --force exits 0, and go test -tags=integration -count=3 -run TestTheViewerMarksARunInProgress ./test/integration/ passes 3 of 3: a fresh copy of invoice-feed shows no mark, a written plan.md shows it, and a newer log entry drops it."
change_hash: e7af0eb9f334caa4217b53add2c7666c2dd14288
change_hash_method: git
---

# Result

All three criteria pass at tree 65a73e4a45f4 on Linux, and ci-check (63 tasks) and ci-integration (2 tasks) pass in the Nix shell. A first run on tree d8667012f0dd also passed every criterion and found a defect outside them: a log entry dated between two changes cleared the mark. The fix keeps the newest change, and this run checked it.

# Criteria

## c1

- Command: the unit tests of the Snapshot.
- Observed: no mark on a first read, whatever the file times.
- Limits: none found.

## c2

- Command: the unit tests of the Snapshot and of the reader with a fake host, and mutations on a scratch copy under /tmp.
- Observed: every case of the decision, including overlapping changes, which now keep the mark until a log entry at or after the newest change.
- Limits: most cases give the same result under the old rule; the first-read and removal cases tell the two rules apart.

## c3

- Command: the server integration test, three times.
- Observed: the mark shows after a write and goes after a newer log entry, and a fresh copy shows none.
- Limits: the test reads only the overview page, writes a log entry dated a minute ahead, and relies on a system clock after the fixture's latest log entry, 2026-11-26.

# Could not check

- A real run under the file watcher with changes at the same time.
- The mark after a restart of the server, which the decision accepts.
