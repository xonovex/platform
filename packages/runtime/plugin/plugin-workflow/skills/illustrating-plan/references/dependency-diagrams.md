# Dependency diagrams

Two diagrams show a structure of the change and not a flow: the order of its work, and the packages it touches. `scripts/plan-diagram.py` draws both, and [dependency-diagram-script.md](dependency-diagram-script.md) gives its commands. Never draw one by hand.

## Contents

- The two kinds
- The work dependency diagram
- The package dependency diagram
- The model file

## The two kinds

| Kind | A box is | An arrow from A down to B means | States |
| --- | --- | --- | --- |
| `work-dependencies` | A work item | A is complete before B starts | `ready`, `waiting` |
| `package-dependencies` | A package or a component | A uses B | `new`, `changed`, `unchanged`, `removed` |

Both are drawn from top to bottom, and an arrow never points up.

## The work dependency diagram

The source is the bundle. Each work item that is not deprecated is a box with its title and its readiness, and each `depends_on` is an arrow from the work that comes first. A work package is drawn only when an arrow touches it. The title is the title of the plan.

Draw it when the reader asks what can start, what follows what, or how the work fits together. A change with one work item needs no picture.

## The package dependency diagram

The source is a model file that you write, from [../assets/templates/package-dependencies.json](../assets/templates/package-dependencies.json), as `diagrams/<change>-packages.json`.

- Take the packages from the plan and the settled decisions: the ones the change adds, changes or removes, and the neighbours a reader needs to see how they connect. Keep it to about twelve boxes.
- Take each arrow from a manifest or an import in the repository, not from memory. An arrow that the change adds comes from a settled decision.
- Name a box as the repository names the package. A `note` is a few words under the name.
- Give the layers from the top, the users, to the bottom, the used. The script refuses an arrow that points to a higher layer. When the code has such an arrow, the model is right and the design has a fault: report it and do not change the model to hide it.
- Show the settled state only. A package that only an open decision would add is not in the picture.

## The model file

A JSON object. An unknown key is refused.

| Key | Required | Value |
| --- | --- | --- |
| `kind` | yes | `work-dependencies` or `package-dependencies` |
| `title` | yes | One line that says what the picture shows |
| `layers` | no | The names of the layers, from the top to the bottom. With layers, every node names one |
| `nodes` | yes | A list of nodes, at least one |
| `edges` | no | A list of `{ "from": <id>, "to": <id> }`, from the upper node to the lower one |

A node has an `id` (letters, digits and `. _ / -`) and can have a `label` (the `id` when absent), a `layer`, a `state` of its kind and a `note`. Each is one line of text.
