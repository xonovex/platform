# Roadmap template

Copy the block to `plans/<family>/roadmap.md` when the first change starts in a family, replace every angle-bracket placeholder and delete any comment lines.

```markdown
---
type: Workflow Roadmap
schema: workflow/roadmap/1
title: <Family title>
description: <One sentence stating what the family delivers>
generated: {by: <skill>/<version>, at: <timestamp>}
changes:
  - bundle: <change>
    depends_on: []
  - bundle: <later-change>
    depends_on:
      - <change>
---

# Order

<One or two sentences on why the changes come in this order.>
```

## Fill in

- `changes` lists every bundle of the family, in the order the family delivers them. `bundle` is the directory name of the bundle, in lowercase kebab case. `depends_on` lists the bundles that must be done first, by the same names, and is `[]` when there are none.
- A change that starts in the family adds one entry at the end of `changes`, and `generated.at` moves to the time of that edit. An entry is never renamed: a bundle is never moved.
- The roadmap holds the order and the dependencies only. The state of a change comes from its own bundle, so write no status in the roadmap.
- Every `<timestamp>` comes from the system clock: run `date -u +%Y-%m-%dT%H:%M:%SZ` and use its output; never invent, round or copy a time from another file. `<version>` in `generated.by` is the `version` field of the `plugin.json` of the plugin that ships the skill.
- The roadmap is not part of any bundle, so it has no log entry and no index entry of its own.
