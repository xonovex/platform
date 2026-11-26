---
type: Workflow Implementation Notes
schema: workflow/implementation-notes/1
title: Notes for the key migration
description: Added the keys of the restated key set to all 77 bundles of this repository in two key-only commits, with every bundle reporting its earlier findings.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T01:14:13Z}
work: work/key-migration-672g
worktree: ../xonovex-platform-feature-key-migration-672g
branch: xonovex-platform/feature/key-migration-672g
tasks:
  - id: fixture-migration
    concern: evaluation fixtures and the saved-searches example
    summary: Added the keys to 184 documents of 76 bundles and one Update log entry to each bundle, in commit 8cebfcbe.
  - id: bundle-migration
    concern: the workflow-view bundle
    summary: Added the keys to 53 documents of plans/workflow-view and one Update log entry, in commit 574ad0db.
decision_notes:
  - decision: decisions/key-migrations-76c4
    location: plans/workflow-view/log/2026-11-26-recording-handoff-ti3v.md:65
    note: Each bundle records the migration in one Update log entry of recording-handoff that names the decision, and the two commits keep the fixtures and this bundle revertible apart.
  - decision: decisions/migrate-before-baseline-k3ms
    location: packages/runtime/plugin/plugin-workflow/skills/revising-plan/evals/files/nothing-waiting-stops/plans/retry-policy/critiques/retry-policy-review-m4k7.md:16
    note: The schemas stay unchanged, so a first-pass finding of a critique with no second pass gets no review key rather than an invented one.
checks:
  - command: uv run plan-bundle.py validate <bundle> --format json, for each of the 77 bundles before and after, compared with diff -r
    result: identical, 37 bundles with no finding and 40 fixtures with their earlier missing-index findings
  - command: git diff --numstat 1587dd3f..574ad0db
    result: 388 files changed, 2849 lines added, 0 removed
  - command: npx prettier --check on the 388 changed files
    result: passed after Prettier rewrote the quotes of the two workflow-view critiques
  - command: npx moon run plugin-workflow:ci-check
    result: passed, 135 tasks
self_check:
  - criterion: c1
    result: met
  - criterion: c2
    result: met
  - criterion: c3
    result: met
  - criterion: c4
    result: not-checked
---

# Summary

All 77 bundles of this repository, the 75 evaluation fixtures, the saved-searches example and `plans/workflow-view`, hold the keys of decision key-set-restated-np4y under the unchanged schemas. The two commits are on `main` by fast-forward, because criterion c3 makes the commits part of the work item and the project's instructions let the agent commit its own finished work; nothing is pushed.

# Values

- Plan `success_criteria`: the bullets of `# Success criteria`, ids `s1` onward, footnote markers removed.
- Decision `answers`: empty unless the decision settles a question of a research file in its bundle; a superseding decision answers the question of the decision it replaces, and a decision that only answers a critique finding has none.
- Log entry `dispositions`: on revising-plan entries only, from the Item, Disposition and Rationale table; a critique finding is item `f<n>` and a research correction `p<n>`, the disposition is the kebab-case of the table word, and `touched` is the subset of the entry's `touched` that the rationale names. The two saved-searches entries had no such table and were filled by hand.
- Critique `findings`: ids `f<n>` from the numbered entries, `pass` from the section, `review` from the first word of the second-pass line; the two retry-policy critiques have no second pass, so their first-pass finding has no `review`.
- Research `page_corrections`: the bullets of `# Corrections`, ids `p<n>`, empty when there is no section.
- Close-out: `source: self-check` from `# Independence`, `success_criterion` by plan order, `gate` and `owner` on the two open criteria, no blockers or register, one seed.
- Verdict `worktree_hash_method: git`; notes `self_check` from the self-check table, empty when the body has none; inline comment `decision` from the decision the body cites.

# Self-check against the criteria

| Criterion | Evidence                                                                                                                                                                       | State       |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------- |
| `c1`      | `git diff --numstat 1587dd3f..574ad0db` adds 2849 lines and removes none; the added lines are frontmatter lines of existing documents, new log entries and regenerated indexes | met         |
| `c2`      | `diff -r` of the validator's JSON output for all 77 bundles before and after is empty                                                                                          | met         |
| `c3`      | Commits 8cebfcbe and 574ad0db hold one migration each, and every migrated bundle has one `recording-handoff` Update log entry titled "Key migration for the typed bundle keys" | met         |
| `c4`      | The values were derived from the bodies by the rules above; the comparison by a reviewer of team platform has not run                                                          | not checked |

# Follow-ups for other work items

- work/typed-bundle-keys-tx6x: the two retry-policy critiques hold a first-pass finding with no second pass, so a schema that requires `review` on every first-pass finding makes them fail; the schema either allows a missing `review` when the critique has no second pass, or the fixture needs a second pass.
- work/typed-bundle-keys-tx6x: the ids `s<n>`, `f<n>` and `p<n>`, the disposition words and `worktree_hash_method: git` are the vocabulary the schemas must accept.
