---
type: Workflow Decision
schema: workflow/decision/1
title: Typed facts only
description: The view counts, sorts, filters and links only typed frontmatter keys and shows body sections verbatim.
generated: {by: settling-questions/7.0.0, at: 2026-11-25T21:05:12Z}
verified: {by: human:deorder, at: 2026-11-25T21:05:12Z}
state: settled
status: deprecated
superseded_by: decisions/typed-facts-rule-loqf
sources:
  - id: research
    resource: /research/whole-bundle-view-4hki.md
    title: Whole-bundle view facts
answers:
  - research: research/whole-bundle-view-4hki
    question: typed-facts
---

# Decision

When the view counts, sorts, filters or links a fact of a bundle, it shall read that fact only from a frontmatter key that a schema validates, and it shall show body sections only verbatim, for reading, without parsing their content.

# Reason

Critique findings, dispositions and plan success criteria exist today only as body text that no schema enforces, so a count parsed from that text goes wrong silently when a writer departs from the template; the library already returns typed values only after validation.[^research] Bundles written before the new keys show those facts as not recorded until their files are written again.

# Options considered

| Option                                              | Gains                                                                                                           | Costs                                                                                        |
| --------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| A. Typed keys only; body sections verbatim (chosen) | Every number has a schema behind it; the validator catches a drifting writer; one validated path in the library | The skills need new keys; older bundles show those facts as not recorded                     |
| B. Parse the template body                          | Works on existing bundles with no schema change                                                                 | Counts go wrong silently when a writer departs from the template; a second, unvalidated path |
| C. Typed keys with body parsing as a fallback       | New bundles exact, old bundles still counted                                                                    | Two paths for every fact; a compatibility shim the repository's rules forbid                 |

# Holds either way

- The view reads only and writes nothing to the bundle.
- Body sections stay available to the reader in full.

[^research]: Whole-bundle view facts, sections workflow-skills and workflow-library
