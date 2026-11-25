# The dependency diagram script

`scripts/plan-diagram.py` draws the diagrams that [dependency-diagrams.md](dependency-diagrams.md) describes.

## Contents

- Source, model and presentation
- The text presentation
- The files and the render
- Faults

## Source, model and presentation

The script has three parts that do not know each other. A source gives a diagram model, and a presentation draws a model, so every source works with every presentation.

| Part | Choices |
| --- | --- |
| Source | `work <bundle-dir>` reads the work files of a change. `model <file>` reads a model file |
| Model | The nodes, the arrows and the layers of one diagram, with its kind |
| Presentation | `--format text` for a reply, `--format plantuml` for an image, `--format model` for the model as JSON |

```bash
uv run scripts/plan-diagram.py work plans/<change>
uv run scripts/plan-diagram.py model plans/<change>/diagrams/<change>-packages.json
uv run scripts/plan-diagram.py work plans/<change> --format plantuml --output plans/<change>/diagrams/<change>-work.puml
```

Text is the default presentation and goes to standard output. `--output <file>` writes a file. `--check` with `--output` writes nothing and exits 1 when the file is missing or stale.

## The text presentation

Boxes and arrows in plain characters, for a reply or a terminal. Put it in a fenced code block.

- All arrows that leave one box share one line.
- Two lines cross and never join. A crossing shows as an upright line through a level line.
- A `+` is a turn or a branch of one line, and a `v` is where an arrow arrives.
- The legend under the picture gives the meaning of an arrow and of each state in use.

`--label-width <n>` sets the widest line of a label, 24 by default. Use a smaller value when the picture is too wide for the reader's screen. The text is not saved in the bundle: `diagrams/` holds no markdown file. A run that only shows text changes nothing in the bundle, so it writes no log entry.

## The files and the render

| File | Written by | Holds |
| --- | --- | --- |
| `<change>-work.puml` | The script | The work dependency diagram |
| `<change>-packages.json` | You | The model of the package dependency diagram |
| `<change>-packages.puml` | The script | The package dependency diagram |

A `.puml` that the script wrote is never edited: change the work files or the model, and run the script again. Its first lines name its source and the render command. Render it with the other sources, as [rendering.md](rendering.md) says, and open the image as [checking.md](checking.md) says. Before a run that changes no diagram, use `--check` to see that each generated source is current.

## Faults

The script exits 1 and names each fault: a state outside the kind, a node or an arrow that appears twice, an arrow to a node that is not in the model, a circle of arrows, a node without a layer, an arrow that points up. For the work source, a circle is a fault of the work files: validate the bundle with the script of **recording-handoff**, which names the files.
