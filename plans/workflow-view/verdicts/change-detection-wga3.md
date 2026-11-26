---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the change detection port
description: The watching adapter reports new subdirectories and renames within two seconds on Linux, polling takes over when watching fails, and Windows selects polling once a second; every criterion passes, with the slow gate run on Linux only.
generated: {by: validating-work-item/7.0.0, at: 2026-11-26T20:11:10Z}
work: work/change-detection-wga3
worktree_hash: 8eaa81431d65bcb1f24085b73dd0a2e96a0e99c6
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "npx moon run agent-cli-go:ci-integration --force on Linux passes TestAFileWrittenInANewSubdirectoryIsReported, TestAFileReplacedByARenameIsReported and the twenty-bundle family test, each reported after about 100 milliseconds against a bound of two seconds."
  - criterion: c2
    result: pass
    evidence: "TestAtTheWatchLimitPollingTakesOverAndReportsTheNextChange and TestAtTheDescriptorLimitForANewDirectoryPollingTakesOver in packages/tooling/cli/agent-cli-go/internal/workflow/change/change_test.go pass with ENOSPC and EMFILE from a failing watcher, and the twenty-bundle slow-gate test passes on Linux."
  - criterion: c3
    result: pass
    evidence: "TestWindowsOnlyPolls and TestWindowsPollsOnceASecondAndOpensNoWatcher in internal/workflow/change/change_test.go pass; polling.Interval is time.Second and a real-disk run measured 1.0 second."
change_hash: b1978e9e524c1a986ef1765f93229b7b496bdb84
change_hash_method: git
---

# Result

All three criteria pass at this tree. The operator accepted the Linux run of the slow gate in place of the run on macOS, so the macOS parts of c1 and c2 are limits, not blocked results.

# Criteria

## c1

- Command: `npx moon run agent-cli-go:ci-integration --force` and `go test -count=1 -tags integration -v` of `internal/workflow/change` and `change/osnotify`.
- Observed: a directory, a file in it and a rename are each reported after about 100 milliseconds; the family test reports without a fallback.
- Limits: inotify only; nothing ran on macOS; one run each.

## c2

- Command: `go test -count=1 -v ./internal/workflow/change/` and the descriptor-limit slow-gate test.
- Observed: injected ENOSPC at start and EMFILE on a new directory make polling take over with one warning and report the next change; on Linux the lowered descriptor limit does not stop watching, as inotify uses one descriptor.
- Limits: the limits are injected errors; no real kernel limit was reached on any platform.

## c3

- Command: `go test -count=1 -run 'Windows' -v ./internal/workflow/change`, and `GOOS=windows go vet`.
- Observed: the Windows selection is the polling detector alone, every timer is one second, and no watcher opens.
- Limits: nothing calls ForPlatform with the platform of the host yet; the server wiring belongs to work/workflow-serve-t6to. Nothing ran on Windows.

# Could not check

- The slow gate on macOS and behaviour on a real Windows host.
- A real watch or descriptor limit, and a network or FUSE file system.
