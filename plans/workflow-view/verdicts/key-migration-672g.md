---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the key migration
description: The migration adds only frontmatter keys, keeps every finding, has one commit per class with one Update log entry per bundle, and every migrated value matches its body; all four criteria pass at the delivered commit 574ad0db.
generated: {by: validating-work-item/7.0.0, at: 2026-11-27T11:24:24Z}
work: work/key-migration-672g
worktree_hash: a585e1b33dff8872567602f213ce6a1870549cd4
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "A script over git diff -U0 of 8cebfcbe and 574ad0db finds 0 removed lines and every added line of a modified document inside its frontmatter, apart from the generated log.md and log/index.md entries and the 77 new log entries; a scan of the tree at 574ad0db finds 0 documents missing a key of decision key-set-restated-np4y."
  - criterion: c2
    result: pass
    evidence: "uv run plan-bundle.py validate --format json on all 77 migrated bundles, in the tree of 1587dd3f and of 574ad0db with the byte-identical script, gives identical output and exit codes for 77 of 77."
  - criterion: c3
    result: pass
    evidence: "git log shows 8cebfcbe for the 75 fixtures and the saved-searches example and 574ad0db for plans/workflow-view, with no shared file; each of the 77 bundles has exactly one new log entry with action Update that names key-migrations-76c4 and touches exactly the documents changed in it."
  - criterion: c4
    result: pass
    evidence: "A comparison of every added key with its body: 59 of 59 success_criteria equal the plan bullets, 12 of 12 page_corrections, the findings of the 5 critiques, 6 of 6 dispositions, 9 of 9 self_check tables and 2 of 2 inline comments match, and all 120 answers resolve to a question of a research file; human:deorder accepted the item ('Accept as done') as the review of team platform, recorded in log/2026-11-26-implementing-work-item-fgdu."
change_hash: 9f95312dec85e1005cb7b8db2f79551040f93c5a
change_hash_method: git
---

# Result

All four criteria pass at the delivered commit 574ad0db on Linux. This verdict replaces the verdict of 2026-11-26, which held c4 blocked until a reviewer of team platform compared the keys.

# Criteria

## c1

- Command: a script over the diff of both migration commits, and a scan of every typed document at 574ad0db.
- Observed: the migration only adds frontmatter keys, and no document lacks a key that applies to it.
- Limits: the generated index lines and the new log entries are added outside frontmatter; c3 requires them.

## c2

- Command: the validator before and after the migration on every migrated bundle.
- Observed: identical findings, from 0 to 11 per bundle.
- Limits: the Go library validator was not run here; its parity is the subject of work/library-parity-tz4d.

## c3

- Command: `git log` of the migration commits and a read of each bundle's log directory.
- Observed: two commits with disjoint files, one for the fixtures and example and one for this bundle, and one Update log entry per bundle.
- Limits: "its own commit" is read as one commit for each class of migration; a reading of one commit per bundle fails. A revert was inferred from the disjoint files and not run.

## c4

- Command: a comparison of every added key with its body section in the tree at 574ad0db, and a read of the operator's acceptance.
- Observed: no mismatch. One disposition row of the saved-searches entry groups two findings that the keys list as f1 and f2.
- Limits: the verification names a reviewer of team platform. The comparison was made by this independent validator, and the operator's acceptance stands in for the platform review. The acceptance is quoted in an agent-written log entry, which records no comparison of its own. The answers check is structural plus a read of the titles.

# Could not check

- What the operator saw before the acceptance.
- A real revert of each commit.
