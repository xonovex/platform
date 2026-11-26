---
type: Workflow Log Entry
schema: workflow/log-entry/1
title: Implement the typed bundle keys
description: Typed and required the bundle keys, enforced the new rules in both checkers, ran the comparison of the ten changed skills and corrected a note of the evaluation baselines.
generated: {by: implementing-work-item/7.0.0, at: 2026-11-26T15:56:59Z}
skill: implementing-work-item
action: Creation
authorization: "The operator accepted work/skill-eval-baselines-g2wf as done with c2 failed ('Accept with c2 failed'), and approved the comparison runs of the ten changed skills ('Approve, cap $28'); the comparison spent 22.26 US dollars. The project's instructions allow committing the agent's own finished work."
touched:
  - implementation/skill-eval-baselines-g2wf/notes
  - implementation/typed-bundle-keys-tx6x/notes
---

Implemented work/typed-bundle-keys-tx6x in commit 1a009692 on main; criterion c6 is not met, because eight comparisons show a drop beyond the tolerance. The decision note of the evaluation baselines on the inputs digest now says that the digest covered the skill text only from commit ab7beb82 on.
