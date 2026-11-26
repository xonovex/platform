---
type: Workflow Verdict
schema: workflow/verdict/1
title: Verdict for the dependency graphs
description: Every dependency edge of the work items and of the fixture roadmap is drawn once with titled nodes and status words, and each graph has an equivalent text list; both criteria pass.
generated: {by: validating-work-item/7.0.0, at: 2026-11-26T22:14:47Z}
work: work/dependency-graphs-e5dp
worktree_hash: 865d5bf8ff0211fa54e751ed5d2627effeb7267c
worktree_hash_method: git
source: independent
results:
  - criterion: c1
    result: pass
    evidence: "go test -count=1 ./internal/workflow/pages/... passes the graph tests of packages/tooling/cli/agent-cli-go/internal/workflow/pages/dependencies_test.go; the served /work/ page of plans/workflow-view draws 13 nodes and 16 edges, equal to the 16 depends_on edges of the work files, with every title and status word matching, and the shop golden draws its one roadmap edge."
  - criterion: c2
    result: pass
    evidence: "The dependencies template of packages/tooling/cli/agent-cli-go/internal/workflow/pages/assets/partials.tmpl:41-71 emits the drawing and the list together; the golden list files and the work, family, invalid-member and out-of-date-roads goldens hold both; the served /work/ page lists 13 items naming 16 dependencies."
change_hash: 226995fa96852a73aee53a81b5ae31719a3c0429
change_hash_method: git
---

# Result

Both criteria pass at this tree on Linux.

# Criteria

## c1

- Command: the graph tests, and a script that compares the `depends_on` of `plans/workflow-view/work/*.md` with the nodes and edges of the served SVG.
- Observed: no edge missing and no edge extra; one path and one arrowhead for each edge; a repeated edge is drawn once; a family without a valid roadmap draws no graph.
- Limits: the look of the drawing was not checked by the validator; the status words of the fixture family were compared with the table of the same renderer.

## c2

- Command: the golden tests and the served work page.
- Observed: the list sits under the drawing on the same page, one entry for each node, naming every edge.
- Limits: a structural check; the wording for a screen reader was not judged.

# Could not check

- The look of the drawing.
