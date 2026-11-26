---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the key migration
description: Three criteria passed and one is blocked on the review by team platform, which the validator's full comparison found no mismatch for.
generated: {by: validating-work-item/7.0.0, at: 2026-11-26T01:22:10Z}
work: work/key-migration-672g
worktree_hash: a585e1b33dff8872567602f213ce6a1870549cd4
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "git diff --numstat 1587dd3f 574ad0db: 388 files, 2849 lines added, 0 removed; every hunk is inside the frontmatter of an existing document, a new log entry, or a one-line addition to a generated log.md or log/index.md, and every document of a named type holds its key."
  - criterion: c2
    result: pass
    evidence: "plan-bundle.py validate --format json on all 77 bundles in git archive 1587dd3f and in the worktree: 0 of 77 outputs differ, 228 findings before and after, same exit codes."
  - criterion: c3
    result: pass
    evidence: "git log 1587dd3f..574ad0db: commit 8cebfcbe holds only the fixtures and the example, 574ad0db only plans/workflow-view; each of the 77 bundles gained one recording-handoff Update entry titled for the migration, with touched equal to its changed documents."
  - criterion: c4
    result: blocked
    evidence: "The validator compared every success_criteria, findings, page_corrections, dispositions, self_check, close-out and inline comment value with its body and resolved all 36 answers entries, with no mismatch; the review by team platform that the criterion names has not taken place."
change_hash: 9f95312dec85e1005cb7b8db2f79551040f93c5a
change_hash_method: git
---

# Result

Three of four criteria pass; c4 is blocked until a reviewer of team platform confirms the comparison.

# Criteria

## c1

- Command: `git diff --numstat 1587dd3f 574ad0db`, a hunk classifier and a key-level comparison of the frontmatter before and after.
- Observed: 0 lines removed; 241 frontmatter hunks in 311 modified files, 77 new log entries, 74 one-line additions to generated files; no body change, no key removed, changed or duplicated.
- Limits: the two retry-policy critiques have a first-pass finding with no `review`, because their bodies have no second pass; the decision's wording expects `review` on every first-pass finding, which work/typed-bundle-keys-tx6x must resolve in the schema. The Go library was not run.

## c2

- Command: `uv run -q plan-bundle.py validate <bundle> --format json` for all 77 bundles in both trees.
- Observed: identical output for every bundle, 37 with no finding and 40 fixtures with their earlier findings.
- Limits: the Python validator only, under the unchanged schemas.

## c3

- Command: `git log --oneline 1587dd3f..574ad0db`, `git show --name-only` of each commit, the added files of each `log/` directory.
- Observed: two commits, one migration each; one Update log entry in each of the 77 bundles.
- Limits: "names it" is read as naming the migration: the entry names the migration and its decisions, and 74 entries do not name the bundle directory. A revert of either commit alone was not tried.

## c4

- Command: the validator's comparison scripts over every migrated list and its body section.
- Observed: 59 plans, 5 critiques, 12 research files, 6 revising-plan entries, the close-out, 9 notes and 2 comments match; all 36 `answers` entries resolve to a question of a research file in their bundle, and three open decisions carry the question they record, as decision answers-key-t2vh allows.
- Limits: blocked until a reviewer of team platform confirms the comparison; the semantic fit of each `answers` pairing is judgement.

# Could not check

- The Go library and agent-cli with the new keys, and the schemas, which are unchanged in this change.
- Whether either migration commit reverts cleanly alone.
