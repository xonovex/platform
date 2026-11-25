# The script

`scripts/plan-diagram.py` draws every picture of this skill.

## Contents

- Source, model and presentation
- The commands
- Reading the text presentation
- The generated files
- Faults

## Source, model and presentation

The script has three parts that do not know each other. A source gives a view, and a presentation draws a view, so every source works with every presentation.

| Part | Choices |
| --- | --- |
| Source | `decision <file>`, `work <bundle-dir>`, `checks <bundle-dir>`, `model <file>` |
| Model | One view: a diagram of a kind, or a choice. [views.md](views.md) gives both |
| Presentation | `--format text` for the reply, `--format plantuml` for an image, `--format model` for the view as JSON |

## The commands

```bash
uv run scripts/plan-diagram.py decision plans/<change>/decisions/<decision>.md
uv run scripts/plan-diagram.py decision plans/<change>/decisions/<decision>.md --pictures plans/<change>/diagrams/<topic>-option.json
uv run scripts/plan-diagram.py model plans/<change>/diagrams/<topic>-lead.json
uv run scripts/plan-diagram.py work plans/<change>
uv run scripts/plan-diagram.py checks plans/<change>
```

- Text is the default and goes to standard output. Put it into the reply in a fenced code block.
- `--format plantuml --output plans/<change>/diagrams/<name>.puml` writes the source of an image.
- `--check` with `--output` writes nothing and exits 1 when the file is missing or stale.
- `--chosen <option>` names the chosen option of a decision whose table does not mark it. Use it only for the option that the `# Decision` section states.
- `--label-width <n>` sets the widest line of a label in the text presentation, 24 by default.

## Reading the text presentation

- A graph: all arrows that leave one box share one line. Two lines cross and never join: a crossing shows as an upright line through a level line. A `+` is a turn or a branch of one line, and a `v` is where an arrow arrives.
- A sequence: each node has an upright line under it, and the arrows stand in their order from the top, each with its label above it. A dashed arrow is an answer.
- A choice: each option with its diagram, its gains and its costs, then one table of the scores that marks the chosen option.

The legend under the picture gives the meaning of an arrow and of each state in use. The text is not saved in the bundle, so a run that only shows text writes no file and no log entry.

## The generated files

The script writes each `.puml`; [models.md](models.md) gives the names. Render it as [rendering.md](rendering.md) says, and open the image as [checking.md](checking.md) says. After a decision, a work file, a verdict or a model changes, run the command again. Before a run that should change no picture, run each command with `--check`.

## Faults

The script exits 1 and names each fault. For a model: a state outside the kind, a node or an arrow that appears twice, an arrow to a node that is not in the model, a circle of arrows in a graph, a node without a layer, an arrow that points up. For a decision: no options table, a cell under a criterion that is no score, a picture or a chosen option that names no option. For the bundle sources, a fault lies in the bundle files: validate the bundle with the script of **recording-handoff**, which names them.
