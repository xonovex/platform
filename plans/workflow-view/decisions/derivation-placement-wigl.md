---
type: Workflow Decision
schema: workflow/decision/1
title: Facts in the library, view rules in the CLI
description: The library derives the facts the skills define; the agent-cli core holds the rules of what the view considers urgent.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T21:21:49Z}
verified: {by: human:deorder, at: 2026-11-25T21:21:49Z}
state: settled
depends_on:
  - decisions/typed-facts-23x3
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
answers:
  - research: research/whole-bundle-view-4hki
    question: derivation-placement
---

# Decision

When a derivation encodes a rule of the workflow skills, it shall live in `shared-workflow-go` as a pure function of values (the proof state in `pkg/progress` as separate source, outcome and freshness fields, and the new packages `next`, `trace`, `provenance`, `activity` and `body`); when a derivation decides what the view treats as urgent or how it groups entries (`phase`, `attention` and the folding of the log), it shall live in the agent-cli core.

# Reason

A later consumer of the library must reach the same answer as the skills on whether an item is proven and what its next step is, while phase and attention only combine the other derivations and change with the screen design.[^research] The library stays a read-only interface, and the current time and tree hashes enter its functions as values.

# Options considered

| Option                                                  | Gains                                                       | Costs                                                                                |
| ------------------------------------------------------- | ----------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| A. Facts in the library, view rules in the CLI (chosen) | The skills' rules live once; the library stays an interface | Two places to read when the view changes; a second view rebuilds phase and attention |
| B. Everything in the library                            | Every consumer shows the same urgency                       | View policy in a read-only interface library                                         |
| C. Everything in the CLI                                | The smallest library change                                 | A later consumer derives proof again and can diverge                                 |

# Holds either way

- No derivation emits a finding into `Bundle.Findings`, so the parity rule with `plan-bundle.py validate` holds.
- Every edge between packages is declared in the import table of `internal/arch`.

[^research]: Whole-bundle view facts, sections workflow-library and design-review
