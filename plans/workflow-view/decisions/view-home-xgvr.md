---
type: Workflow Decision
schema: workflow/decision/1
title: Two agent-cli commands with four outputs
description: agent-cli workflow status stays a one-shot command and workflow view is the live view, both rendering one Snapshot.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T21:25:18Z}
verified: {by: human:deorder, at: 2026-11-25T21:25:18Z}
state: settled
status: deprecated
superseded_by: decisions/web-viewer-only-uffo
depends_on:
  - decisions/derivation-placement-wigl
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
answers:
  - research: research/whole-bundle-view-4hki
    question: view-home
---

# Decision

When a person or a script reads a bundle through agent-cli, `agent-cli workflow status` shall render the whole bundle once as text or with `--json` and keep its exit code, and `agent-cli workflow view` shall render it as a live interactive view, or as one line per change with `--plain` or when stdout is not a terminal; all four outputs shall render the same Snapshot.

# Reason

agent-cli already reads the schemas from the digest-checked plugin store, the research asks for a plain sequential mode and machine output next to the interactive one, and a separate live command keeps `status` a stable scripting command.[^research]

# Options considered

| Option                                                             | Gains                                                                                 | Costs                                                    |
| ------------------------------------------------------------------ | ------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| A. Two agent-cli commands, four outputs from one Snapshot (chosen) | `status` stays scriptable; the live view has its own keys and flags; one reading path | Two commands to document                                 |
| B. One command with `status --watch`                               | One command                                                                           | Flags valid in one mode only; a blurred exit code        |
| C. A separate binary                                               | A smaller agent-cli                                                                   | A new release line; the plugin-store reading duplicated  |
| D. A local web page                                                | Richer layout                                                                         | Outside the terminal workflow and the researched screens |

# Holds either way

- The view reads only and writes nothing to the bundle.

[^research]: Whole-bundle view facts, sections agent-cli-host and status-presentation
