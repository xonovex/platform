# Views, kinds and model files

A view is what the script draws: a diagram or a choice. This file gives the kinds of a diagram and the keys of each file that you write.

## Contents

- The kinds of a diagram
- A diagram file
- A choice
- A pictures file

## The kinds of a diagram

A kind gives the form of the picture, the meaning of an arrow and the states of a node.

| Kind | Form | An arrow from A to B means | States |
| --- | --- | --- | --- |
| `calls` | sequence | A calls B; an answer is dashed | `settled`, `open`, `future`, `current` |
| `package-dependencies` | graph | A uses B | `new`, `changed`, `unchanged`, `removed` |
| `work-dependencies` | graph | A is complete before B starts | `ready`, `waiting` |
| `work-checks` | graph | A is complete before B starts | `passed`, `failed`, `blocked`, `unchecked` |

A graph stands in rows from top to bottom, its arrows form no circle and no arrow points up. A sequence puts the nodes side by side and the arrows in their order, so an arrow can repeat, turn back or stay on its own node.

A state shows as text in the node, `[settled]`, and as a color in an image, because a grayscale print or a color-blind reader loses the color. The legend under each picture gives the meaning of an arrow and of each state in use.

## A diagram file

A JSON object. An unknown key is refused.

| Key | Required | Value |
| --- | --- | --- |
| `kind` | yes | One of the four kinds |
| `title` | yes | One line that says what the picture shows |
| `layers` | no | Graph only: the names of the layers from the top to the bottom. With layers, every node names one |
| `nodes` | yes | A list of nodes, at least one. A sequence shows them from left to right in this order |
| `edges` | no | A list of `{ "from": <id>, "to": <id> }`. A sequence shows them from the top in this order |

A node has an `id` (letters, digits and `. _ / -`) and can have a `label` (the `id` when absent), a `layer`, a `state` of its kind and a `note`. In a sequence an edge can have a `label`, the call in the active voice, and `"answer": true`. Each text is one line.

## A choice

The `decision` source builds a choice from a decision file: its title, its state and the table under `# Options considered`.

- The first column names the option. A name that ends with `(chosen)` is the chosen option.
- The columns `Gains` and `Costs` give those texts.
- Every other column is a criterion, and its cells are scores from 0 to 100.

A choice can also be written as a model file with `"kind": "choice"`, a `title`, a `state` (`settled`, `open`, `paused` or `partly-settled`), `criteria` and `options`; an option has a `name` and can have `chosen`, `gains`, `costs`, `scores` and a `diagram`. Write one only for a comparison that no decision file holds yet, and say so in the reply.

## A pictures file

The diagram of each option of one decision, for `--pictures`: a JSON object with one key, `options`, that maps an option to a diagram file object without a `title`. Name the option by the letter that starts its name, such as `A`, or by its whole name. All diagrams have one kind.
