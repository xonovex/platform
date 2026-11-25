# Writing the models

The files you write, and what each one holds. The keys are in [views.md](views.md), and what a label names is in [labels.md](labels.md).

## Contents

- Files and names
- The settled flow
- The diagrams of the options
- The packages
- Layout
- The system model

## Files and names

Every file is `diagrams/<topic>-<kind>.<ext>`, with no markdown file next to it.

| Kind | You write | The script writes | Holds |
| --- | --- | --- | --- |
| `lead` | `<topic>-lead.json` | `<topic>-lead.puml` | The settled flow and nothing else |
| `option` | `<topic>-option.json` | `<topic>-option.puml` | The options of one decision; the file you write holds the diagram of each option |
| `packages` | `<change>-packages.json` | `<change>-packages.puml` | The packages the change touches |
| `work` |  | `<change>-work.puml` | The order of the work items |
| `checks` |  | `<change>-checks.puml` | The work items with the result of their criteria |
| `model`, `view` | `<topic>-model.dsl` | `<topic>-view.puml`, by the export | A Structurizr model and a view of it |

`<topic>` is a lowercase kebab-case word or two naming the flow or the decision, taken from the decision's slug where one decision owns the picture. Never a display number. The image has the base name of its `.puml`. A file is not renamed after it exists, because the plan links to it; a decision that changes meaning gets a new topic and the old files are removed (see [hand-off.md](hand-off.md)).

A `.puml` that the script wrote is never edited. Its first line names the source it came from.

## The settled flow

From [../assets/templates/lead-flow.json](../assets/templates/lead-flow.json), kind `calls`. The title states the flow in the future state. The nodes are the components that exist or are decided, and every call between them is settled. An open decision leaves no trace in it: no placeholder node, no "maybe" call.

If a settled decision depends on an open one, draw only the part that does not, and let the pictures of that decision carry the rest.

## The diagrams of the options

From [../assets/templates/option-pictures.json](../assets/templates/option-pictures.json): one diagram for each option of the decision, named as in its `# Options considered` table.

- Keep the nodes the same in every option, so the difference is the arrows.
- Give the settled surroundings the state `settled` and the nodes that the options move the state `open`.
- Use `calls` when the options change who calls whom, and `package-dependencies` when they change which package uses which.
- Put no gain, cost, score or pick into the file: the script reads them from the decision.

## The packages

From [../assets/templates/package-dependencies.json](../assets/templates/package-dependencies.json), as `<change>-packages.json`.

- Take the packages from the plan and the settled decisions: the ones the change adds, changes or removes, and the neighbours a reader needs to see how they connect. Keep it to about twelve boxes.
- Take each arrow from a manifest or an import in the repository, not from memory. An arrow that the change adds comes from a settled decision.
- Give the layers from the top, the users, to the bottom, the used. When the code has an arrow that points up, the model is right and the design has a fault: report it and do not change the model to hide it.
- Show the settled state only.

## Layout

- Keep labels short. Prefer at most six nodes in a sequence; more means two decisions share one picture, so split it.
- In the text presentation, `--label-width` sets the widest line of a label. Use a smaller value when the picture is too wide for the reader's screen.
- The renderer limits the width and the height of an image to 4096 pixels, and a wider image is cropped.

## The system model

Use [../assets/templates/system-model.dsl](../assets/templates/system-model.dsl) when several views share elements. Tag every element and relationship with its state (`Settled`, `Open`, `Future`, `Current`) and give each view only the elements its question needs: `include` what belongs, and `exclude "element.tag==Open"` on a view that shows the settled state. Give each view a key of the form `<topic>-view`. Export with the format `plantuml` (the same as `plantuml/structurizr`), list the output directory, and move an exported file whose name differs from its key to `<topic>-view.puml`. Render and check it as the other sources.
